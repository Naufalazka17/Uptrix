package incident

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines persistence operations for incidents.
type Repository interface {
	FindOpenByMonitor(ctx context.Context, monitorID uuid.UUID) (Incident, error)
	Create(ctx context.Context, monitorID, workspaceID uuid.UUID, title, cause string) (Incident, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID, status string) ([]Incident, error)
	GetByID(ctx context.Context, workspaceID, incidentID uuid.UUID) (Incident, error)
	UpdateStatus(ctx context.Context, workspaceID, incidentID uuid.UUID, status string) (Incident, error)
}

// PostgresRepository implements Repository using pgxpool.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a PostgreSQL-backed incident repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) FindOpenByMonitor(ctx context.Context, monitorID uuid.UUID) (Incident, error) {
	const query = `
		SELECT id, monitor_id, workspace_id, status, title, cause, started_at, acknowledged_at, resolved_at, created_at, updated_at
		FROM incidents
		WHERE monitor_id = $1 AND status IN ('open', 'acknowledged')
		ORDER BY started_at DESC
		LIMIT 1
	`
	var inc Incident
	err := r.pool.QueryRow(ctx, query, monitorID).Scan(
		&inc.ID, &inc.MonitorID, &inc.WorkspaceID, &inc.Status, &inc.Title, &inc.Cause,
		&inc.StartedAt, &inc.AcknowledgedAt, &inc.ResolvedAt, &inc.CreatedAt, &inc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Incident{}, ErrIncidentNotFound
		}
		return Incident{}, fmt.Errorf("find open incident: %w", err)
	}
	return inc, nil
}

func (r *PostgresRepository) Create(ctx context.Context, monitorID, workspaceID uuid.UUID, title, cause string) (Incident, error) {
	const query = `
		INSERT INTO incidents (monitor_id, workspace_id, status, title, cause)
		VALUES ($1, $2, 'open', $3, $4)
		RETURNING id, monitor_id, workspace_id, status, title, cause, started_at, acknowledged_at, resolved_at, created_at, updated_at
	`
	var inc Incident
	err := r.pool.QueryRow(ctx, query, monitorID, workspaceID, title, cause).Scan(
		&inc.ID, &inc.MonitorID, &inc.WorkspaceID, &inc.Status, &inc.Title, &inc.Cause,
		&inc.StartedAt, &inc.AcknowledgedAt, &inc.ResolvedAt, &inc.CreatedAt, &inc.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return r.FindOpenByMonitor(ctx, monitorID)
		}
		return Incident{}, fmt.Errorf("create incident: %w", err)
	}
	return inc, nil
}

func (r *PostgresRepository) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID, status string) ([]Incident, error) {
	query := `
		SELECT id, monitor_id, workspace_id, status, title, cause, started_at, acknowledged_at, resolved_at, created_at, updated_at
		FROM incidents
		WHERE workspace_id = $1
	`
	args := []any{workspaceID}
	if status != "" {
		query += ` AND status = $2`
		args = append(args, status)
	}
	query += ` ORDER BY started_at DESC LIMIT 100`

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list incidents: %w", err)
	}
	defer rows.Close()

	incidents := make([]Incident, 0)
	for rows.Next() {
		var inc Incident
		if err := rows.Scan(
			&inc.ID, &inc.MonitorID, &inc.WorkspaceID, &inc.Status, &inc.Title, &inc.Cause,
			&inc.StartedAt, &inc.AcknowledgedAt, &inc.ResolvedAt, &inc.CreatedAt, &inc.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan incident: %w", err)
		}
		incidents = append(incidents, inc)
	}
	return incidents, rows.Err()
}

func (r *PostgresRepository) GetByID(ctx context.Context, workspaceID, incidentID uuid.UUID) (Incident, error) {
	const query = `
		SELECT id, monitor_id, workspace_id, status, title, cause, started_at, acknowledged_at, resolved_at, created_at, updated_at
		FROM incidents
		WHERE id = $1 AND workspace_id = $2
	`
	var inc Incident
	err := r.pool.QueryRow(ctx, query, incidentID, workspaceID).Scan(
		&inc.ID, &inc.MonitorID, &inc.WorkspaceID, &inc.Status, &inc.Title, &inc.Cause,
		&inc.StartedAt, &inc.AcknowledgedAt, &inc.ResolvedAt, &inc.CreatedAt, &inc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Incident{}, ErrIncidentNotFound
		}
		return Incident{}, fmt.Errorf("get incident: %w", err)
	}
	return inc, nil
}

func (r *PostgresRepository) UpdateStatus(ctx context.Context, workspaceID, incidentID uuid.UUID, status string) (Incident, error) {
	var query string
	switch status {
	case StatusAcknowledged:
		query = `
			UPDATE incidents
			SET status = 'acknowledged', acknowledged_at = COALESCE(acknowledged_at, NOW()), updated_at = NOW()
			WHERE id = $1 AND workspace_id = $2
			RETURNING id, monitor_id, workspace_id, status, title, cause, started_at, acknowledged_at, resolved_at, created_at, updated_at
		`
	case StatusResolved:
		query = `
			UPDATE incidents
			SET status = 'resolved', resolved_at = COALESCE(resolved_at, NOW()), updated_at = NOW()
			WHERE id = $1 AND workspace_id = $2
			RETURNING id, monitor_id, workspace_id, status, title, cause, started_at, acknowledged_at, resolved_at, created_at, updated_at
		`
	default:
		return Incident{}, ErrInvalidState
	}

	var inc Incident
	err := r.pool.QueryRow(ctx, query, incidentID, workspaceID).Scan(
		&inc.ID, &inc.MonitorID, &inc.WorkspaceID, &inc.Status, &inc.Title, &inc.Cause,
		&inc.StartedAt, &inc.AcknowledgedAt, &inc.ResolvedAt, &inc.CreatedAt, &inc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Incident{}, ErrIncidentNotFound
		}
		return Incident{}, fmt.Errorf("update incident status: %w", err)
	}
	return inc, nil
}
