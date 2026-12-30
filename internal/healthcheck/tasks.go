package healthcheck

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

const TypeMonitorCheck = "monitor:healthcheck"

// MonitorCheckPayload carries the parameters needed to execute a single health check.
type MonitorCheckPayload struct {
	MonitorID      uuid.UUID `json:"monitor_id"`
	WorkspaceID    uuid.UUID `json:"workspace_id"`
	MonitorName    string    `json:"monitor_name"`
	URL            string    `json:"url"`
	Method         string    `json:"method"`
	TimeoutMS      int       `json:"timeout_ms"`
	ExpectedStatus int       `json:"expected_status"`
}

// NewMonitorCheckTask creates an Asynq task for checking a monitor.
func NewMonitorCheckTask(payload MonitorCheckPayload) (*asynq.Task, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal monitor check payload: %w", err)
	}
	return asynq.NewTask(TypeMonitorCheck, b), nil
}
