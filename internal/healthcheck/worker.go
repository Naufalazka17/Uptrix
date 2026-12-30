package healthcheck

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"

	"github.com/uptrix/uptrix/internal/incident"
	"github.com/uptrix/uptrix/internal/monitor"
	"github.com/uptrix/uptrix/internal/notification"
)

// IncidentManager handles incident state transitions on health check results.
type IncidentManager interface {
	HandleMonitorDown(ctx context.Context, monitorID, workspaceID uuid.UUID, title, cause string) (incident.Incident, bool, error)
	HandleMonitorUp(ctx context.Context, monitorID, workspaceID uuid.UUID) (incident.Incident, bool, error)
}

// AlertDispatcher sends notifications when incidents open or resolve.
type AlertDispatcher interface {
	DispatchAlert(ctx context.Context, alert notification.AlertMessage)
}

// Worker processes health-check tasks from the Asynq queue.
type Worker struct {
	checker   *Checker
	repo      monitor.Repository
	incidents IncidentManager
	alerts    AlertDispatcher
	log       *slog.Logger
}

// NewWorker creates a new healthcheck Worker.
func NewWorker(checker *Checker, repo monitor.Repository, incidents IncidentManager, alerts AlertDispatcher, log *slog.Logger) *Worker {
	return &Worker{
		checker:   checker,
		repo:      repo,
		incidents: incidents,
		alerts:    alerts,
		log:       log,
	}
}

// HandleMonitorCheck executes the HTTP health check, persists the result, and updates incidents/alerts.
func (w *Worker) HandleMonitorCheck(ctx context.Context, task *asynq.Task) error {
	var payload MonitorCheckPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal monitor check payload: %w", err)
	}

	timeout := time.Duration(payload.TimeoutMS) * time.Millisecond
	res := w.checker.Check(ctx, payload.URL, payload.Method, timeout, payload.ExpectedStatus)

	if err := w.repo.RecordCheckResult(
		ctx,
		payload.MonitorID,
		res.Status,
		res.StatusCode,
		res.ResponseTimeMS,
		res.ErrorMessage,
		res.CheckedAt,
	); err != nil {
		return fmt.Errorf("record check result: %w", err)
	}

	w.handleIncidentTransition(ctx, payload, res)

	w.log.InfoContext(ctx, "health check completed",
		slog.String("monitor_id", payload.MonitorID.String()),
		slog.String("status", res.Status),
		slog.Int("status_code", res.StatusCode),
		slog.Int("response_time_ms", res.ResponseTimeMS),
	)
	return nil
}

func (w *Worker) handleIncidentTransition(ctx context.Context, payload MonitorCheckPayload, res Result) {
	if w.incidents == nil {
		return
	}

	if res.Status == monitor.StatusDown {
		title := fmt.Sprintf("%s is down", payload.MonitorName)
		_, opened, err := w.incidents.HandleMonitorDown(ctx, payload.MonitorID, payload.WorkspaceID, title, res.ErrorMessage)
		if err != nil {
			w.log.ErrorContext(ctx, "failed to open incident", slog.String("error", err.Error()))
			return
		}
		if opened && w.alerts != nil {
			w.alerts.DispatchAlert(ctx, notification.AlertMessage{
				WorkspaceID: payload.WorkspaceID,
				MonitorID:   payload.MonitorID,
				MonitorName: payload.MonitorName,
				MonitorURL:  payload.URL,
				Event:       "incident_opened",
				Cause:       res.ErrorMessage,
			})
		}
		return
	}

	_, resolved, err := w.incidents.HandleMonitorUp(ctx, payload.MonitorID, payload.WorkspaceID)
	if err != nil {
		w.log.ErrorContext(ctx, "failed to resolve incident", slog.String("error", err.Error()))
		return
	}
	if resolved && w.alerts != nil {
		w.alerts.DispatchAlert(ctx, notification.AlertMessage{
			WorkspaceID: payload.WorkspaceID,
			MonitorID:   payload.MonitorID,
			MonitorName: payload.MonitorName,
			MonitorURL:  payload.URL,
			Event:       "incident_resolved",
		})
	}
}
