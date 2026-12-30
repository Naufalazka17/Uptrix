package incident_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/incident"
)

type memIncidentRepo struct {
	items map[uuid.UUID]incident.Incident
}

func newMemIncidentRepo() *memIncidentRepo {
	return &memIncidentRepo{items: make(map[uuid.UUID]incident.Incident)}
}

func (m *memIncidentRepo) FindOpenByMonitor(_ context.Context, monitorID uuid.UUID) (incident.Incident, error) {
	for _, inc := range m.items {
		if inc.MonitorID == monitorID && inc.Status != incident.StatusResolved {
			return inc, nil
		}
	}
	return incident.Incident{}, incident.ErrIncidentNotFound
}

func (m *memIncidentRepo) Create(_ context.Context, monitorID, workspaceID uuid.UUID, title, cause string) (incident.Incident, error) {
	inc := incident.Incident{
		ID:          uuid.New(),
		MonitorID:   monitorID,
		WorkspaceID: workspaceID,
		Status:      incident.StatusOpen,
		Title:       title,
		Cause:       cause,
		StartedAt:   time.Now().UTC(),
	}
	m.items[inc.ID] = inc
	return inc, nil
}

func (m *memIncidentRepo) ListByWorkspace(_ context.Context, workspaceID uuid.UUID, _ string) ([]incident.Incident, error) {
	var out []incident.Incident
	for _, inc := range m.items {
		if inc.WorkspaceID == workspaceID {
			out = append(out, inc)
		}
	}
	return out, nil
}

func (m *memIncidentRepo) GetByID(_ context.Context, workspaceID, incidentID uuid.UUID) (incident.Incident, error) {
	inc, ok := m.items[incidentID]
	if !ok || inc.WorkspaceID != workspaceID {
		return incident.Incident{}, incident.ErrIncidentNotFound
	}
	return inc, nil
}

func (m *memIncidentRepo) UpdateStatus(_ context.Context, workspaceID, incidentID uuid.UUID, status string) (incident.Incident, error) {
	inc, ok := m.items[incidentID]
	if !ok || inc.WorkspaceID != workspaceID {
		return incident.Incident{}, incident.ErrIncidentNotFound
	}
	inc.Status = status
	m.items[incidentID] = inc
	return inc, nil
}

func TestIncidentLifecycle(t *testing.T) {
	svc := incident.NewService(newMemIncidentRepo())
	monID := uuid.New()
	wsID := uuid.New()

	inc, opened, err := svc.HandleMonitorDown(context.Background(), monID, wsID, "API down", "503")
	require.NoError(t, err)
	assert.True(t, opened)
	assert.Equal(t, incident.StatusOpen, inc.Status)

	_, openedAgain, err := svc.HandleMonitorDown(context.Background(), monID, wsID, "API down", "503")
	require.NoError(t, err)
	assert.False(t, openedAgain)

	resolved, wasResolved, err := svc.HandleMonitorUp(context.Background(), monID, wsID)
	require.NoError(t, err)
	assert.True(t, wasResolved)
	assert.Equal(t, incident.StatusResolved, resolved.Status)
}
