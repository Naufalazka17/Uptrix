package notification_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/notification"
)

type memNotifRepo struct {
	channels []notification.Channel
}

func (m *memNotifRepo) CreateChannel(_ context.Context, workspaceID uuid.UUID, chType, name string, cfg json.RawMessage) (notification.Channel, error) {
	ch := notification.Channel{
		ID:          uuid.New(),
		WorkspaceID: workspaceID,
		Type:        chType,
		Name:        name,
		Config:      cfg,
		IsActive:    true,
	}
	m.channels = append(m.channels, ch)
	return ch, nil
}

func (m *memNotifRepo) ListByWorkspace(_ context.Context, _ uuid.UUID) ([]notification.Channel, error) {
	return append([]notification.Channel(nil), m.channels...), nil
}

func (m *memNotifRepo) ListActiveByWorkspace(_ context.Context, _ uuid.UUID) ([]notification.Channel, error) {
	return append([]notification.Channel(nil), m.channels...), nil
}

func (m *memNotifRepo) DeleteChannel(_ context.Context, _, _ uuid.UUID) error {
	return nil
}

type stubSender struct {
	emailsSent   int
	telegramSent int
}

func (s *stubSender) SendEmail(_ context.Context, _, _, _ string) error {
	s.emailsSent++
	return nil
}

func (s *stubSender) SendTelegram(_ context.Context, _, _, _ string) error {
	s.telegramSent++
	return nil
}

func TestDispatchAndRedaction(t *testing.T) {
	repo := &memNotifRepo{}
	sender := &stubSender{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := notification.NewService(repo, sender, log)
	wsID := uuid.New()

	_, err := svc.CreateChannel(context.Background(), wsID, notification.CreateChannelInput{
		Type:   "telegram",
		Name:   "Ops Telegram",
		Config: json.RawMessage(`{"bot_token":"secret-bot-token","chat_id":"12345"}`),
	})
	require.NoError(t, err)

	list, err := svc.ListByWorkspace(context.Background(), wsID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Contains(t, string(list[0].Config), "[REDACTED]")
	assert.NotContains(t, string(list[0].Config), "secret-bot-token")

	svc.DispatchAlert(context.Background(), notification.AlertMessage{
		WorkspaceID: wsID,
		MonitorID:   uuid.New(),
		MonitorName: "Checkout API",
		MonitorURL:  "https://api.example.com",
		Event:       "incident_opened",
		Cause:       "timeout",
	})
	assert.Equal(t, 1, sender.telegramSent)
}
