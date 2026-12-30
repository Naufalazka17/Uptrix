package monitor

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/google/uuid"
)

// Service handles monitor validation and CRUD orchestration.
type Service struct {
	repo Repository
}

// NewService creates a new monitor Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create validates and persists a new monitor in a workspace.
func (s *Service) Create(ctx context.Context, workspaceID uuid.UUID, input CreateInput) (Monitor, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.URL = strings.TrimSpace(input.URL)
	if input.Method == "" {
		input.Method = "GET"
	} else {
		input.Method = strings.ToUpper(strings.TrimSpace(input.Method))
	}
	if input.IntervalSeconds == 0 {
		input.IntervalSeconds = 60
	}
	if input.TimeoutMS == 0 {
		input.TimeoutMS = 5000
	}
	if input.ExpectedStatus == 0 {
		input.ExpectedStatus = 200
	}

	if err := validateMonitorFields(input.Name, input.URL, input.Method, input.IntervalSeconds, input.TimeoutMS, input.ExpectedStatus); err != nil {
		return Monitor{}, err
	}

	return s.repo.Create(ctx, workspaceID, input)
}

// ListByWorkspace returns all monitors belonging to a workspace.
func (s *Service) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]Monitor, error) {
	return s.repo.ListByWorkspace(ctx, workspaceID)
}

// GetByID returns a single monitor scoped to a workspace.
func (s *Service) GetByID(ctx context.Context, workspaceID, monitorID uuid.UUID) (Monitor, error) {
	return s.repo.GetByID(ctx, workspaceID, monitorID)
}

// Update modifies mutable monitor settings and persists them.
func (s *Service) Update(ctx context.Context, workspaceID, monitorID uuid.UUID, input UpdateInput) (Monitor, error) {
	existing, err := s.repo.GetByID(ctx, workspaceID, monitorID)
	if err != nil {
		return Monitor{}, err
	}

	if input.Name != nil {
		existing.Name = strings.TrimSpace(*input.Name)
	}
	if input.URL != nil {
		existing.URL = strings.TrimSpace(*input.URL)
	}
	if input.Method != nil {
		existing.Method = strings.ToUpper(strings.TrimSpace(*input.Method))
	}
	if input.IntervalSeconds != nil {
		existing.IntervalSeconds = *input.IntervalSeconds
	}
	if input.TimeoutMS != nil {
		existing.TimeoutMS = *input.TimeoutMS
	}
	if input.ExpectedStatus != nil {
		existing.ExpectedStatus = *input.ExpectedStatus
	}
	if input.IsActive != nil {
		existing.IsActive = *input.IsActive
	}

	if err := validateMonitorFields(existing.Name, existing.URL, existing.Method, existing.IntervalSeconds, existing.TimeoutMS, existing.ExpectedStatus); err != nil {
		return Monitor{}, err
	}

	return s.repo.Update(ctx, existing)
}

// Delete removes a monitor from a workspace.
func (s *Service) Delete(ctx context.Context, workspaceID, monitorID uuid.UUID) error {
	return s.repo.Delete(ctx, workspaceID, monitorID)
}

// ListChecks returns recent health-check history for a monitor.
func (s *Service) ListChecks(ctx context.Context, workspaceID, monitorID uuid.UUID, limit int) ([]HealthCheck, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.repo.ListChecks(ctx, workspaceID, monitorID, limit)
}

func validateMonitorFields(name, rawURL, method string, intervalSec, timeoutMS, expectedStatus int) error {
	if name == "" {
		return fmt.Errorf("%w: monitor name is required", ErrValidation)
	}
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("%w: url must be a valid http or https URL", ErrValidation)
	}
	if os.Getenv("ALLOW_LOCAL_MONITORS") != "true" {
		host := strings.ToLower(parsed.Hostname())
		if host == "localhost" {
			return fmt.Errorf("%w: localhost targets are not allowed", ErrValidation)
		}
		if ip := net.ParseIP(host); ip != nil && (ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsPrivate()) {
			return fmt.Errorf("%w: private or loopback IP targets are not allowed", ErrValidation)
		}
	}
	switch method {
	case "GET", "HEAD", "POST":
	default:
		return fmt.Errorf("%w: method must be GET, HEAD, or POST", ErrValidation)
	}
	if intervalSec < 10 {
		return fmt.Errorf("%w: interval_seconds must be at least 10", ErrValidation)
	}
	if timeoutMS < 500 || timeoutMS > 30000 {
		return fmt.Errorf("%w: timeout_ms must be between 500 and 30000", ErrValidation)
	}
	if expectedStatus < 100 || expectedStatus > 599 {
		return fmt.Errorf("%w: expected_status must be between 100 and 599", ErrValidation)
	}
	return nil
}
