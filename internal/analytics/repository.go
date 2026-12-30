package analytics

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines analytics queries over health_checks.
type Repository interface {
	GetMonitorSummary(ctx context.Context, workspaceID, monitorID uuid.UUID, since time.Time) (MonitorSummary, error)
}

// PostgresRepository implements Repository using pgxpool.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a PostgreSQL-backed analytics repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) GetMonitorSummary(ctx context.Context, workspaceID, monitorID uuid.UUID, since time.Time) (MonitorSummary, error) {
	const query = `
		SELECT
			COUNT(*) AS total_checks,
			COUNT(*) FILTER (WHERE hc.status = 'up') AS up_checks,
			COUNT(*) FILTER (WHERE hc.status = 'down') AS down_checks,
			COALESCE(AVG(hc.response_time_ms), 0) AS avg_rt,
			COALESCE(MIN(hc.response_time_ms), 0) AS min_rt,
			COALESCE(MAX(hc.response_time_ms), 0) AS max_rt
		FROM health_checks hc
		INNER JOIN monitors m ON m.id = hc.monitor_id
		WHERE m.workspace_id = $1
		  AND hc.monitor_id = $2
		  AND hc.checked_at >= $3
	`
	summary := MonitorSummary{
		MonitorID: monitorID,
		Since:     since,
	}
	err := r.pool.QueryRow(ctx, query, workspaceID, monitorID, since).Scan(
		&summary.TotalChecks,
		&summary.UpChecks,
		&summary.DownChecks,
		&summary.AvgResponseTimeMS,
		&summary.MinResponseTimeMS,
		&summary.MaxResponseTimeMS,
	)
	if err != nil {
		return MonitorSummary{}, fmt.Errorf("query monitor summary: %w", err)
	}

	if summary.TotalChecks > 0 {
		summary.UptimePercentage = (float64(summary.UpChecks) / float64(summary.TotalChecks)) * 100.0
	}
	return summary, nil
}
