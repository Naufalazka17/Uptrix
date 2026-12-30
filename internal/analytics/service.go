package analytics

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Service computes uptime and latency analytics.
type Service struct {
	repo Repository
}

// NewService creates a new analytics Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// GetMonitorSummary returns uptime and latency stats for window ("24h", "7d", or "30d").
func (s *Service) GetMonitorSummary(ctx context.Context, workspaceID, monitorID uuid.UUID, window string) (MonitorSummary, error) {
	dur, normalized := parseWindow(window)
	since := time.Now().UTC().Add(-dur)

	summary, err := s.repo.GetMonitorSummary(ctx, workspaceID, monitorID, since)
	if err != nil {
		return MonitorSummary{}, err
	}
	summary.Window = normalized
	return summary, nil
}

func parseWindow(window string) (time.Duration, string) {
	switch window {
	case "7d":
		return 7 * 24 * time.Hour, "7d"
	case "30d":
		return 30 * 24 * time.Hour, "30d"
	default:
		return 24 * time.Hour, "24h"
	}
}
