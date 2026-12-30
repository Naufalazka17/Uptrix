package incident

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Service manages incident lifecycle transitions and queries.
type Service struct {
	repo Repository
}

// NewService creates a new incident Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// HandleMonitorDown opens a new incident if the monitor does not already have one open.
// The boolean return value is true when a new incident was created.
func (s *Service) HandleMonitorDown(ctx context.Context, monitorID, workspaceID uuid.UUID, title, cause string) (Incident, bool, error) {
	existing, err := s.repo.FindOpenByMonitor(ctx, monitorID)
	if err == nil {
		return existing, false, nil
	}
	if !errors.Is(err, ErrIncidentNotFound) {
		return Incident{}, false, err
	}

	created, err := s.repo.Create(ctx, monitorID, workspaceID, title, cause)
	if err != nil {
		return Incident{}, false, err
	}
	return created, true, nil
}

// HandleMonitorUp resolves any open or acknowledged incident for the monitor.
// The boolean return value is true when an open incident was resolved.
func (s *Service) HandleMonitorUp(ctx context.Context, monitorID, workspaceID uuid.UUID) (Incident, bool, error) {
	existing, err := s.repo.FindOpenByMonitor(ctx, monitorID)
	if err != nil {
		if errors.Is(err, ErrIncidentNotFound) {
			return Incident{}, false, nil
		}
		return Incident{}, false, err
	}

	resolved, err := s.repo.UpdateStatus(ctx, workspaceID, existing.ID, StatusResolved)
	if err != nil {
		return Incident{}, false, err
	}
	return resolved, true, nil
}

// ListByWorkspace returns incidents for a workspace, optionally filtered by status.
func (s *Service) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID, status string) ([]Incident, error) {
	return s.repo.ListByWorkspace(ctx, workspaceID, status)
}

// Acknowledge marks an incident as acknowledged.
func (s *Service) Acknowledge(ctx context.Context, workspaceID, incidentID uuid.UUID) (Incident, error) {
	inc, err := s.repo.GetByID(ctx, workspaceID, incidentID)
	if err != nil {
		return Incident{}, err
	}
	if inc.Status == StatusResolved {
		return Incident{}, ErrInvalidState
	}
	return s.repo.UpdateStatus(ctx, workspaceID, incidentID, StatusAcknowledged)
}

// Resolve marks an incident as resolved.
func (s *Service) Resolve(ctx context.Context, workspaceID, incidentID uuid.UUID) (Incident, error) {
	return s.repo.UpdateStatus(ctx, workspaceID, incidentID, StatusResolved)
}
