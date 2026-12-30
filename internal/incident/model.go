package incident

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	StatusOpen         = "open"
	StatusAcknowledged = "acknowledged"
	StatusResolved     = "resolved"
)

var (
	ErrIncidentNotFound = errors.New("incident not found")
	ErrInvalidState     = errors.New("invalid incident state transition")
)

// Incident represents a downtime event for a monitor.
type Incident struct {
	ID             uuid.UUID  `json:"id"`
	MonitorID      uuid.UUID  `json:"monitor_id"`
	WorkspaceID    uuid.UUID  `json:"workspace_id"`
	Status         string     `json:"status"`
	Title          string     `json:"title"`
	Cause          string     `json:"cause"`
	StartedAt      time.Time  `json:"started_at"`
	AcknowledgedAt *time.Time `json:"acknowledged_at,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
