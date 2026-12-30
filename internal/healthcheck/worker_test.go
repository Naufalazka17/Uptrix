package healthcheck_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/healthcheck"
	"github.com/uptrix/uptrix/internal/incident"
	"github.com/uptrix/uptrix/internal/monitor"
	"github.com/uptrix/uptrix/internal/notification"
)

type stubMonitorRepo struct {
	recorded []string
}

func (s *stubMonitorRepo) Create(_ context.Context, _ uuid.UUID, _ monitor.CreateInput) (monitor.Monitor, error) {
	return monitor.Monitor{}, nil
}
func (s *stubMonitorRepo) ListByWorkspace(_ context.Context, _ uuid.UUID) ([]monitor.Monitor, error) {
	return nil, nil
}
func (s *stubMonitorRepo) GetByID(_ context.Context, _, _ uuid.UUID) (monitor.Monitor, error) {
	return monitor.Monitor{}, nil
}
func (s *stubMonitorRepo) Update(_ context.Context, m monitor.Monitor) (monitor.Monitor, error) {
	return m, nil
}
func (s *stubMonitorRepo) Delete(_ context.Context, _, _ uuid.UUID) error { return nil }
func (s *stubMonitorRepo) ListDueMonitors(_ context.Context) ([]monitor.Monitor, error) {
	return nil, nil
}
func (s *stubMonitorRepo) RecordCheckResult(_ context.Context, _ uuid.UUID, status string, _, _ int, _ string, _ time.Time) error {
	s.recorded = append(s.recorded, status)
	return nil
}
func (s *stubMonitorRepo) ListChecks(_ context.Context, _, _ uuid.UUID, _ int) ([]monitor.HealthCheck, error) {
	return nil, nil
}

type stubIncidentMgr struct {
	isOpen bool
}

func (s *stubIncidentMgr) HandleMonitorDown(_ context.Context, monID, wsID uuid.UUID, title, cause string) (incident.Incident, bool, error) {
	if s.isOpen {
		return incident.Incident{MonitorID: monID, WorkspaceID: wsID, Status: incident.StatusOpen}, false, nil
	}
	s.isOpen = true
	return incident.Incident{MonitorID: monID, WorkspaceID: wsID, Status: incident.StatusOpen, Title: title, Cause: cause}, true, nil
}

func (s *stubIncidentMgr) HandleMonitorUp(_ context.Context, monID, wsID uuid.UUID) (incident.Incident, bool, error) {
	if !s.isOpen {
		return incident.Incident{}, false, nil
	}
	s.isOpen = false
	return incident.Incident{MonitorID: monID, WorkspaceID: wsID, Status: incident.StatusResolved}, true, nil
}

type stubAlertDispatcher struct {
	events []string
}

func (s *stubAlertDispatcher) DispatchAlert(_ context.Context, alert notification.AlertMessage) {
	s.events = append(s.events, alert.Event)
}

func TestWorker_HandleMonitorCheck_IncidentTransitions(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if fail.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	repo := &stubMonitorRepo{}
	incMgr := &stubIncidentMgr{}
	alerts := &stubAlertDispatcher{}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	worker := healthcheck.NewWorker(healthcheck.NewCheckerWithOptions(true), repo, incMgr, alerts, log)

	task, err := healthcheck.NewMonitorCheckTask(healthcheck.MonitorCheckPayload{
		MonitorID:      uuid.New(),
		WorkspaceID:    uuid.New(),
		MonitorName:    "Test API",
		URL:            srv.URL,
		Method:         http.MethodGet,
		TimeoutMS:      2000,
		ExpectedStatus: http.StatusOK,
	})
	require.NoError(t, err)

	// First failure opens incident and dispatches alert.
	require.NoError(t, worker.HandleMonitorCheck(context.Background(), task))
	// Second consecutive failure records check but does not re-alert.
	require.NoError(t, worker.HandleMonitorCheck(context.Background(), task))
	// Recovery resolves incident and dispatches resolved alert.
	fail.Store(false)
	require.NoError(t, worker.HandleMonitorCheck(context.Background(), task))

	assert.Equal(t, []string{"down", "down", "up"}, repo.recorded)
	assert.Equal(t, []string{"incident_opened", "incident_resolved"}, alerts.events)
}
