package workspace

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines persistence operations for workspaces and memberships.
type Repository interface {
	CreateWorkspace(ctx context.Context, name, slug string, ownerID uuid.UUID) (Workspace, error)
	ListWorkspacesByUser(ctx context.Context, userID uuid.UUID) ([]Workspace, error)
	GetWorkspaceByID(ctx context.Context, id uuid.UUID) (Workspace, error)
	AddMember(ctx context.Context, workspaceID, userID uuid.UUID, role string) error
	GetMemberRole(ctx context.Context, workspaceID, userID uuid.UUID) (string, error)
}

// PostgresRepository implements Repository using pgxpool.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a PostgreSQL-backed workspace repository.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateWorkspace(ctx context.Context, name, slug string, ownerID uuid.UUID) (Workspace, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Workspace{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	const insertWorkspace = `
		INSERT INTO workspaces (name, slug, owner_id)
		VALUES ($1, $2, $3)
		RETURNING id, name, slug, owner_id, created_at, updated_at
	`
	var w Workspace
	err = tx.QueryRow(ctx, insertWorkspace, name, slug, ownerID).Scan(
		&w.ID, &w.Name, &w.Slug, &w.OwnerID, &w.CreatedAt, &w.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Workspace{}, ErrSlugAlreadyExists
		}
		return Workspace{}, fmt.Errorf("insert workspace: %w", err)
	}

	const insertMember = `
		INSERT INTO workspace_members (workspace_id, user_id, role)
		VALUES ($1, $2, $3)
	`
	if _, err := tx.Exec(ctx, insertMember, w.ID, ownerID, RoleOwner); err != nil {
		return Workspace{}, fmt.Errorf("insert owner membership: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return Workspace{}, fmt.Errorf("commit workspace tx: %w", err)
	}

	w.Role = RoleOwner
	return w, nil
}

func (r *PostgresRepository) ListWorkspacesByUser(ctx context.Context, userID uuid.UUID) ([]Workspace, error) {
	const query = `
		SELECT w.id, w.name, w.slug, w.owner_id, wm.role, w.created_at, w.updated_at
		FROM workspaces w
		INNER JOIN workspace_members wm ON wm.workspace_id = w.id
		WHERE wm.user_id = $1
		ORDER BY w.created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("list workspaces: %w", err)
	}
	defer rows.Close()

	workspaces := make([]Workspace, 0)
	for rows.Next() {
		var w Workspace
		if err := rows.Scan(&w.ID, &w.Name, &w.Slug, &w.OwnerID, &w.Role, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan workspace: %w", err)
		}
		workspaces = append(workspaces, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workspaces: %w", err)
	}
	return workspaces, nil
}

func (r *PostgresRepository) GetWorkspaceByID(ctx context.Context, id uuid.UUID) (Workspace, error) {
	const query = `
		SELECT id, name, slug, owner_id, created_at, updated_at
		FROM workspaces
		WHERE id = $1
	`
	var w Workspace
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&w.ID, &w.Name, &w.Slug, &w.OwnerID, &w.CreatedAt, &w.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Workspace{}, ErrWorkspaceNotFound
		}
		return Workspace{}, fmt.Errorf("get workspace: %w", err)
	}
	return w, nil
}

func (r *PostgresRepository) AddMember(ctx context.Context, workspaceID, userID uuid.UUID, role string) error {
	const query = `
		INSERT INTO workspace_members (workspace_id, user_id, role)
		VALUES ($1, $2, $3)
		ON CONFLICT (workspace_id, user_id) DO UPDATE SET role = EXCLUDED.role
	`
	if _, err := r.pool.Exec(ctx, query, workspaceID, userID, role); err != nil {
		return fmt.Errorf("add workspace member: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetMemberRole(ctx context.Context, workspaceID, userID uuid.UUID) (string, error) {
	const query = `
		SELECT role
		FROM workspace_members
		WHERE workspace_id = $1 AND user_id = $2
	`
	var role string
	err := r.pool.QueryRow(ctx, query, workspaceID, userID).Scan(&role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrMemberNotFound
		}
		return "", fmt.Errorf("get member role: %w", err)
	}
	return role, nil
}
