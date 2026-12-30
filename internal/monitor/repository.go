package monitor

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines persistence operations for monitors and health checks.
type Repository interface {
	Create(ctx context.Context, workspaceID uuid.UUID, input CreateInput) (Monitor, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]Monitor, error)
	GetByID(ctx context.Context, workspaceID, monitorID uuid.UUID) (Monitor, error)
	Update(ctx context.Context, m Monitor) (Monitor, error)
	Delete(ctx context.Context, workspaceID, monitorID uuid.UUID) error
	ListDueMonitors(ctx context.Context) ([]Monitor, error)
	RecordCheckResult(ctx context.Context, monitorID uuid.UUID, status string, statusCode, responseTimeMS int, errMsg string, checkedAt time.Time) error
	ListChecks(ctx context.Context, workspaceID, monitorID uuid.UUID, limit int) ([]HealthCheck, error)
}

// PostgresRepository implements Repository using pgxpool.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a PostgreSQL-backed monitor repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, workspaceID uuid.UUID, input CreateInput) (Monitor, error) {
	const query = `
		INSERT INTO monitors (workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status, is_active, last_status, last_checked_at, created_at, updated_at
	`
	var m Monitor
	err := r.pool.QueryRow(ctx, query,
		workspaceID, input.Name, input.URL, input.Method,
		input.IntervalSeconds, input.TimeoutMS, input.ExpectedStatus,
	).Scan(
		&m.ID, &m.WorkspaceID, &m.Name, &m.URL, &m.Method,
		&m.IntervalSeconds, &m.TimeoutMS, &m.ExpectedStatus,
		&m.IsActive, &m.LastStatus, &m.LastCheckedAt, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		return Monitor{}, fmt.Errorf("create monitor: %w", err)
	}
	return m, nil
}

func (r *PostgresRepository) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]Monitor, error) {
	const query = `
		SELECT id, workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status, is_active, last_status, last_checked_at, created_at, updated_at
		FROM monitors
		WHERE workspace_id = $1
		ORDER BY created_at DESC
	`
	return r.queryMonitors(ctx, query, workspaceID)
}

func (r *PostgresRepository) GetByID(ctx context.Context, workspaceID, monitorID uuid.UUID) (Monitor, error) {
	const query = `
		SELECT id, workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status, is_active, last_status, last_checked_at, created_at, updated_at
		FROM monitors
		WHERE id = $1 AND workspace_id = $2
	`
	var m Monitor
	err := r.pool.QueryRow(ctx, query, monitorID, workspaceID).Scan(
		&m.ID, &m.WorkspaceID, &m.Name, &m.URL, &m.Method,
		&m.IntervalSeconds, &m.TimeoutMS, &m.ExpectedStatus,
		&m.IsActive, &m.LastStatus, &m.LastCheckedAt, &m.CreatedAt, &m.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Monitor{}, ErrMonitorNotFound
		}
		return Monitor{}, fmt.Errorf("get monitor: %w", err)
	}
	return m, nil
}

func (r *PostgresRepository) Update(ctx context.Context, m Monitor) (Monitor, error) {
	const query = `
		UPDATE monitors
		SET name = $3, url = $4, method = $5, interval_seconds = $6, timeout_ms = $7, expected_status = $8, is_active = $9, updated_at = NOW()
		WHERE id = $1 AND workspace_id = $2
		RETURNING id, workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status, is_active, last_status, last_checked_at, created_at, updated_at
	`
	var updated Monitor
	err := r.pool.QueryRow(ctx, query,
		m.ID, m.WorkspaceID, m.Name, m.URL, m.Method,
		m.IntervalSeconds, m.TimeoutMS, m.ExpectedStatus, m.IsActive,
	).Scan(
		&updated.ID, &updated.WorkspaceID, &updated.Name, &updated.URL, &updated.Method,
		&updated.IntervalSeconds, &updated.TimeoutMS, &updated.ExpectedStatus,
		&updated.IsActive, &updated.LastStatus, &updated.LastCheckedAt, &updated.CreatedAt, &updated.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Monitor{}, ErrMonitorNotFound
		}
		return Monitor{}, fmt.Errorf("update monitor: %w", err)
	}
	return updated, nil
}

func (r *PostgresRepository) Delete(ctx context.Context, workspaceID, monitorID uuid.UUID) error {
	const query = `DELETE FROM monitors WHERE id = $1 AND workspace_id = $2`
	tag, err := r.pool.Exec(ctx, query, monitorID, workspaceID)
	if err != nil {
		return fmt.Errorf("delete monitor: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrMonitorNotFound
	}
	return nil
}

func (r *PostgresRepository) ListDueMonitors(ctx context.Context) ([]Monitor, error) {
	const query = `
		SELECT id, workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status, is_active, last_status, last_checked_at, created_at, updated_at
		FROM monitors
		WHERE is_active = TRUE
		  AND (last_checked_at IS NULL OR last_checked_at + (interval_seconds * INTERVAL '1 second') <= NOW())
	`
	return r.queryMonitors(ctx, query)
}

func (r *PostgresRepository) RecordCheckResult(
	ctx context.Context,
	monitorID uuid.UUID,
	status string,
	statusCode, responseTimeMS int,
	errMsg string,
	checkedAt time.Time,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	const insertCheck = `
		INSERT INTO health_checks (monitor_id, status, status_code, response_time_ms, error_message, checked_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if _, err := tx.Exec(ctx, insertCheck, monitorID, status, statusCode, responseTimeMS, errMsg, checkedAt); err != nil {
		return fmt.Errorf("insert health check: %w", err)
	}

	const updateMonitor = `
		UPDATE monitors
		SET last_status = $2, last_checked_at = $3, updated_at = NOW()
		WHERE id = $1
	`
	if _, err := tx.Exec(ctx, updateMonitor, monitorID, status, checkedAt); err != nil {
		return fmt.Errorf("update monitor status: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit health check tx: %w", err)
	}
	return nil
}

func (r *PostgresRepository) ListChecks(ctx context.Context, workspaceID, monitorID uuid.UUID, limit int) ([]HealthCheck, error) {
	const query = `
		SELECT hc.id, hc.monitor_id, hc.status, hc.status_code, hc.response_time_ms, hc.error_message, hc.checked_at
		FROM health_checks hc
		INNER JOIN monitors m ON m.id = hc.monitor_id
		WHERE m.workspace_id = $1 AND hc.monitor_id = $2
		ORDER BY hc.checked_at DESC
		LIMIT $3
	`
	rows, err := r.pool.Query(ctx, query, workspaceID, monitorID, limit)
	if err != nil {
		return nil, fmt.Errorf("list health checks: %w", err)
	}
	defer rows.Close()

	checks := make([]HealthCheck, 0)
	for rows.Next() {
		var c HealthCheck
		if err := rows.Scan(&c.ID, &c.MonitorID, &c.Status, &c.StatusCode, &c.ResponseTimeMS, &c.ErrorMessage, &c.CheckedAt); err != nil {
			return nil, fmt.Errorf("scan health check: %w", err)
		}
		checks = append(checks, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate health checks: %w", err)
	}
	return checks, nil
}

func (r *PostgresRepository) queryMonitors(ctx context.Context, query string, args ...any) ([]Monitor, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query monitors: %w", err)
	}
	defer rows.Close()

	monitors := make([]Monitor, 0)
	for rows.Next() {
		var m Monitor
		if err := rows.Scan(
			&m.ID, &m.WorkspaceID, &m.Name, &m.URL, &m.Method,
			&m.IntervalSeconds, &m.TimeoutMS, &m.ExpectedStatus,
			&m.IsActive, &m.LastStatus, &m.LastCheckedAt, &m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan monitor: %w", err)
		}
		monitors = append(monitors, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate monitors: %w", err)
	}
	return monitors, nil
}
