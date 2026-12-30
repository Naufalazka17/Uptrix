package notification

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines persistence operations for notification channels.
type Repository interface {
	CreateChannel(ctx context.Context, workspaceID uuid.UUID, chType, name string, cfg json.RawMessage) (Channel, error)
	ListActiveByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]Channel, error)
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]Channel, error)
	DeleteChannel(ctx context.Context, workspaceID, channelID uuid.UUID) error
}

// PostgresRepository implements Repository using pgxpool.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a PostgreSQL-backed notification repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateChannel(ctx context.Context, workspaceID uuid.UUID, chType, name string, cfg json.RawMessage) (Channel, error) {
	const query = `
		INSERT INTO notification_channels (workspace_id, type, name, config)
		VALUES ($1, $2, $3, $4)
		RETURNING id, workspace_id, type, name, config, is_active, created_at, updated_at
	`
	var ch Channel
	err := r.pool.QueryRow(ctx, query, workspaceID, chType, name, cfg).Scan(
		&ch.ID, &ch.WorkspaceID, &ch.Type, &ch.Name, &ch.Config, &ch.IsActive, &ch.CreatedAt, &ch.UpdatedAt,
	)
	if err != nil {
		return Channel{}, fmt.Errorf("create notification channel: %w", err)
	}
	return ch, nil
}

func (r *PostgresRepository) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]Channel, error) {
	const query = `
		SELECT id, workspace_id, type, name, config, is_active, created_at, updated_at
		FROM notification_channels
		WHERE workspace_id = $1
		ORDER BY created_at DESC
	`
	return r.queryChannels(ctx, query, workspaceID)
}

func (r *PostgresRepository) ListActiveByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]Channel, error) {
	const query = `
		SELECT id, workspace_id, type, name, config, is_active, created_at, updated_at
		FROM notification_channels
		WHERE workspace_id = $1 AND is_active = TRUE
	`
	return r.queryChannels(ctx, query, workspaceID)
}

func (r *PostgresRepository) DeleteChannel(ctx context.Context, workspaceID, channelID uuid.UUID) error {
	const query = `DELETE FROM notification_channels WHERE id = $1 AND workspace_id = $2`
	tag, err := r.pool.Exec(ctx, query, channelID, workspaceID)
	if err != nil {
		return fmt.Errorf("delete notification channel: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrChannelNotFound
	}
	return nil
}

func (r *PostgresRepository) queryChannels(ctx context.Context, query string, args ...any) ([]Channel, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query notification channels: %w", err)
	}
	defer rows.Close()

	channels := make([]Channel, 0)
	for rows.Next() {
		var ch Channel
		if err := rows.Scan(&ch.ID, &ch.WorkspaceID, &ch.Type, &ch.Name, &ch.Config, &ch.IsActive, &ch.CreatedAt, &ch.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan notification channel: %w", err)
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}
