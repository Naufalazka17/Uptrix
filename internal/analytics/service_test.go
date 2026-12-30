package analytics_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/analytics"
)

type stubAnalyticsRepo struct{}

func (stubAnalyticsRepo) GetMonitorSummary(_ context.Context, _, monitorID uuid.UUID, since time.Time) (analytics.MonitorSummary, error) {
	return analytics.MonitorSummary{
		MonitorID:         monitorID,
		TotalChecks:       100,
		UpChecks:          99,
		DownChecks:        1,
		UptimePercentage:  99.0,
		AvgResponseTimeMS: 120.5,
		MinResponseTimeMS: 45,
		MaxResponseTimeMS: 410,
		Since:             since,
	}, nil
}

func TestGetMonitorSummary_Windows(t *testing.T) {
	svc := analytics.NewService(stubAnalyticsRepo{})
	wsID := uuid.New()
	monID := uuid.New()

	res, err := svc.GetMonitorSummary(context.Background(), wsID, monID, "7d")
	require.NoError(t, err)
	assert.Equal(t, "7d", res.Window)
	assert.Equal(t, 99.0, res.UptimePercentage)

	resDefault, err := svc.GetMonitorSummary(context.Background(), wsID, monID, "invalid")
	require.NoError(t, err)
	assert.Equal(t, "24h", resDefault.Window)
}
