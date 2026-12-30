package monitor_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/monitor"
)

type memMonitorRepo struct {
	items map[uuid.UUID]monitor.Monitor
}

func newMemMonitorRepo() *memMonitorRepo {
	return &memMonitorRepo{items: make(map[uuid.UUID]monitor.Monitor)}
}

func (m *memMonitorRepo) Create(_ context.Context, workspaceID uuid.UUID, input monitor.CreateInput) (monitor.Monitor, error) {
	item := monitor.Monitor{
		ID:              uuid.New(),
		WorkspaceID:     workspaceID,
		Name:            input.Name,
		URL:             input.URL,
		Method:          input.Method,
		IntervalSeconds: input.IntervalSeconds,
		TimeoutMS:       input.TimeoutMS,
		ExpectedStatus:  input.ExpectedStatus,
		IsActive:        true,
		LastStatus:      monitor.StatusUnknown,
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}
	m.items[item.ID] = item
	return item, nil
}

func (m *memMonitorRepo) ListByWorkspace(_ context.Context, workspaceID uuid.UUID) ([]monitor.Monitor, error) {
	var out []monitor.Monitor
	for _, item := range m.items {
		if item.WorkspaceID == workspaceID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (m *memMonitorRepo) GetByID(_ context.Context, workspaceID, monitorID uuid.UUID) (monitor.Monitor, error) {
	item, ok := m.items[monitorID]
	if !ok || item.WorkspaceID != workspaceID {
		return monitor.Monitor{}, monitor.ErrMonitorNotFound
	}
	return item, nil
}

func (m *memMonitorRepo) Update(_ context.Context, item monitor.Monitor) (monitor.Monitor, error) {
	m.items[item.ID] = item
	return item, nil
}

func (m *memMonitorRepo) Delete(_ context.Context, workspaceID, monitorID uuid.UUID) error {
	item, ok := m.items[monitorID]
	if !ok || item.WorkspaceID != workspaceID {
		return monitor.ErrMonitorNotFound
	}
	delete(m.items, monitorID)
	return nil
}

func (m *memMonitorRepo) ListDueMonitors(_ context.Context) ([]monitor.Monitor, error) {
	return nil, nil
}

func (m *memMonitorRepo) RecordCheckResult(_ context.Context, _ uuid.UUID, _ string, _, _ int, _ string, _ time.Time) error {
	return nil
}

func (m *memMonitorRepo) ListChecks(_ context.Context, _, _ uuid.UUID, _ int) ([]monitor.HealthCheck, error) {
	return nil, nil
}

func TestCreateMonitor_DefaultsAndValidation(t *testing.T) {
	svc := monitor.NewService(newMemMonitorRepo())
	wsID := uuid.New()

	created, err := svc.Create(context.Background(), wsID, monitor.CreateInput{
		Name: "API Health",
		URL:  "https://api.example.com/health",
	})
	require.NoError(t, err)
	assert.Equal(t, "GET", created.Method)
	assert.Equal(t, 60, created.IntervalSeconds)
	assert.Equal(t, 5000, created.TimeoutMS)
	assert.Equal(t, 200, created.ExpectedStatus)
	assert.True(t, created.IsActive)

	_, err = svc.Create(context.Background(), wsID, monitor.CreateInput{
		Name: "Bad URL",
		URL:  "ftp://example.com",
	})
	require.ErrorIs(t, err, monitor.ErrValidation)
}
