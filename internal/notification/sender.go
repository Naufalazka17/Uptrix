package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Sender delivers alert payloads to a specific channel type.
type Sender interface {
	SendEmail(ctx context.Context, to, subject, body string) error
	SendTelegram(ctx context.Context, botToken, chatID, text string) error
}

// DefaultSender implements Sender using net/smtp and Telegram Bot HTTP API.
type DefaultSender struct {
	httpClient *http.Client
	smtpHost   string
	smtpPort   string
	smtpUser   string
	smtpPass   string
	smtpFrom   string
}

// NewDefaultSender initializes an alert sender from environment configuration.
func NewDefaultSender() *DefaultSender {
	return &DefaultSender{
		httpClient: &http.Client{Timeout: 5 * time.Second},
		smtpHost:   os.Getenv("SMTP_HOST"),
		smtpPort:   getOrDefault(os.Getenv("SMTP_PORT"), "587"),
		smtpUser:   os.Getenv("SMTP_USER"),
		smtpPass:   os.Getenv("SMTP_PASSWORD"),
		smtpFrom:   getOrDefault(os.Getenv("SMTP_FROM"), "alerts@uptrix.local"),
	}
}

func (s *DefaultSender) SendEmail(_ context.Context, to, subject, body string) error {
	if s.smtpHost == "" {
		return fmt.Errorf("smtp is not configured (SMTP_HOST empty)")
	}
	addr := s.smtpHost + ":" + s.smtpPort
	var auth smtp.Auth
	if s.smtpUser != "" {
		auth = smtp.PlainAuth("", s.smtpUser, s.smtpPass, s.smtpHost)
	}
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", s.smtpFrom, to, subject, body)
	return smtp.SendMail(addr, auth, s.smtpFrom, []string{to}, []byte(msg))
}

func (s *DefaultSender) SendTelegram(ctx context.Context, botToken, chatID, text string) error {
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	payload, err := json.Marshal(map[string]string{
		"chat_id": chatID,
		"text":    text,
	})
	if err != nil {
		return fmt.Errorf("marshal telegram payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build telegram request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send telegram message: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("telegram api returned status %d", resp.StatusCode)
	}
	return nil
}

// Service manages notification channels and alert dispatching.
type Service struct {
	repo   Repository
	sender Sender
	log    *slog.Logger
}

// NewService creates a new notification Service.
func NewService(repo Repository, sender Sender, log *slog.Logger) *Service {
	return &Service{repo: repo, sender: sender, log: log}
}

// CreateChannel validates and persists a notification channel.
func (s *Service) CreateChannel(ctx context.Context, workspaceID uuid.UUID, input CreateChannelInput) (Channel, error) {
	chType := strings.ToLower(strings.TrimSpace(input.Type))
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return Channel{}, fmt.Errorf("%w: channel name is required", ErrValidation)
	}

	switch chType {
	case TypeEmail:
		var cfg EmailConfig
		if err := json.Unmarshal(input.Config, &cfg); err != nil {
			return Channel{}, fmt.Errorf("%w: invalid email config", ErrValidation)
		}
		if _, err := mail.ParseAddress(strings.TrimSpace(cfg.To)); err != nil {
			return Channel{}, fmt.Errorf("%w: valid email recipient is required", ErrValidation)
		}
	case TypeTelegram:
		var cfg TelegramConfig
		if err := json.Unmarshal(input.Config, &cfg); err != nil {
			return Channel{}, fmt.Errorf("%w: invalid telegram config", ErrValidation)
		}
		if strings.TrimSpace(cfg.BotToken) == "" || strings.TrimSpace(cfg.ChatID) == "" {
			return Channel{}, fmt.Errorf("%w: bot_token and chat_id are required", ErrValidation)
		}
	default:
		return Channel{}, fmt.Errorf("%w: channel type must be email or telegram", ErrValidation)
	}

	return s.repo.CreateChannel(ctx, workspaceID, chType, name, input.Config)
}

// ListByWorkspace returns all notification channels for a workspace with sensitive tokens redacted.
func (s *Service) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]Channel, error) {
	channels, err := s.repo.ListByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	for i := range channels {
		if channels[i].Type == TypeTelegram {
			var cfg TelegramConfig
			if json.Unmarshal(channels[i].Config, &cfg) == nil {
				cfg.BotToken = "[REDACTED]"
				if masked, err := json.Marshal(cfg); err == nil {
					channels[i].Config = masked
				}
			}
		}
	}
	return channels, nil
}

// DeleteChannel removes a notification channel from a workspace.
func (s *Service) DeleteChannel(ctx context.Context, workspaceID, channelID uuid.UUID) error {
	return s.repo.DeleteChannel(ctx, workspaceID, channelID)
}

// DispatchAlert sends an alert to all active channels in the workspace.
func (s *Service) DispatchAlert(ctx context.Context, alert AlertMessage) {
	channels, err := s.repo.ListActiveByWorkspace(ctx, alert.WorkspaceID)
	if err != nil {
		s.log.ErrorContext(ctx, "failed to load notification channels", slog.String("error", err.Error()))
		return
	}

	subject, body := formatAlert(alert)
	for _, ch := range channels {
		var sendErr error
		switch ch.Type {
		case TypeEmail:
			var cfg EmailConfig
			if err := json.Unmarshal(ch.Config, &cfg); err == nil {
				sendErr = s.sender.SendEmail(ctx, cfg.To, subject, body)
			}
		case TypeTelegram:
			var cfg TelegramConfig
			if err := json.Unmarshal(ch.Config, &cfg); err == nil {
				sendErr = s.sender.SendTelegram(ctx, cfg.BotToken, cfg.ChatID, subject+"\n"+body)
			}
		}
		if sendErr != nil {
			s.log.WarnContext(ctx, "failed to dispatch notification",
				slog.String("channel_id", ch.ID.String()),
				slog.String("channel_type", ch.Type),
				slog.String("error", sendErr.Error()),
			)
		}
	}
}

func formatAlert(alert AlertMessage) (string, string) {
	if alert.Event == "incident_resolved" {
		subject := fmt.Sprintf("[RESOLVED] %s is back UP", alert.MonitorName)
		body := fmt.Sprintf("Monitor: %s (%s)\nStatus: UP", alert.MonitorName, alert.MonitorURL)
		return subject, body
	}
	subject := fmt.Sprintf("[ALERT] %s is DOWN", alert.MonitorName)
	body := fmt.Sprintf("Monitor: %s (%s)\nStatus: DOWN\nCause: %s", alert.MonitorName, alert.MonitorURL, alert.Cause)
	return subject, body
}

func getOrDefault(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
