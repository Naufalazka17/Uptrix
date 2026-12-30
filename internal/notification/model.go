package notification

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	TypeEmail    = "email"
	TypeTelegram = "telegram"
)

var (
	ErrChannelNotFound = errors.New("notification channel not found")
	ErrValidation      = errors.New("validation failed")
)

// Channel represents a workspace alert destination (Email or Telegram).
type Channel struct {
	ID          uuid.UUID       `json:"id"`
	WorkspaceID uuid.UUID       `json:"workspace_id"`
	Type        string          `json:"type"`
	Name        string          `json:"name"`
	Config      json.RawMessage `json:"config"`
	IsActive    bool            `json:"is_active"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// EmailConfig holds email recipient settings.
type EmailConfig struct {
	To string `json:"to"`
}

// TelegramConfig holds Telegram Bot API settings.
type TelegramConfig struct {
	BotToken string `json:"bot_token"`
	ChatID   string `json:"chat_id"`
}

// CreateChannelInput holds fields to create a notification channel.
type CreateChannelInput struct {
	Type   string          `json:"type"`
	Name   string          `json:"name"`
	Config json.RawMessage `json:"config"`
}

// AlertMessage represents an incident alert dispatched to channels.
type AlertMessage struct {
	WorkspaceID uuid.UUID
	MonitorID   uuid.UUID
	MonitorName string
	MonitorURL  string
	Event       string // "incident_opened" or "incident_resolved"
	Cause       string
}
