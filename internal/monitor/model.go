package monitor

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	StatusUnknown = "unknown"
	StatusUp      = "up"
	StatusDown    = "down"
)

var (
	ErrMonitorNotFound = errors.New("monitor not found")
	ErrValidation      = errors.New("validation failed")
)

// Monitor represents an API endpoint or website tracked by Uptrix.
type Monitor struct {
	ID              uuid.UUID  `json:"id"`
	WorkspaceID     uuid.UUID  `json:"workspace_id"`
	Name            string     `json:"name"`
	URL             string     `json:"url"`
	Method          string     `json:"method"`
	IntervalSeconds int        `json:"interval_seconds"`
	TimeoutMS       int        `json:"timeout_ms"`
	ExpectedStatus  int        `json:"expected_status"`
	IsActive        bool       `json:"is_active"`
	LastStatus      string     `json:"last_status"`
	LastCheckedAt   *time.Time `json:"last_checked_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// HealthCheck represents a single recorded health-check execution.
type HealthCheck struct {
	ID             uuid.UUID `json:"id"`
	MonitorID      uuid.UUID `json:"monitor_id"`
	Status         string    `json:"status"`
	StatusCode     int       `json:"status_code"`
	ResponseTimeMS int       `json:"response_time_ms"`
	ErrorMessage   string    `json:"error_message,omitempty"`
	CheckedAt      time.Time `json:"checked_at"`
}

// CreateInput holds fields to create a monitor.
type CreateInput struct {
	Name            string `json:"name"`
	URL             string `json:"url"`
	Method          string `json:"method"`
	IntervalSeconds int    `json:"interval_seconds"`
	TimeoutMS       int    `json:"timeout_ms"`
	ExpectedStatus  int    `json:"expected_status"`
}

// UpdateInput holds mutable monitor fields.
type UpdateInput struct {
	Name            *string `json:"name"`
	URL             *string `json:"url"`
	Method          *string `json:"method"`
	IntervalSeconds *int    `json:"interval_seconds"`
	TimeoutMS       *int    `json:"timeout_ms"`
	ExpectedStatus  *int    `json:"expected_status"`
	IsActive        *bool   `json:"is_active"`
}
