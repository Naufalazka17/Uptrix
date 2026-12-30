package analytics

import (
	"time"

	"github.com/google/uuid"
)

// MonitorSummary holds uptime and response-time statistics for a monitor over a time window.
type MonitorSummary struct {
	MonitorID         uuid.UUID `json:"monitor_id"`
	Window            string    `json:"window"`
	TotalChecks       int64     `json:"total_checks"`
	UpChecks          int64     `json:"up_checks"`
	DownChecks        int64     `json:"down_checks"`
	UptimePercentage  float64   `json:"uptime_percentage"`
	AvgResponseTimeMS float64   `json:"avg_response_time_ms"`
	MinResponseTimeMS int       `json:"min_response_time_ms"`
	MaxResponseTimeMS int       `json:"max_response_time_ms"`
	Since             time.Time `json:"since"`
}
