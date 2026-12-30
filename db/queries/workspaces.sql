-- name: CreateWorkspace :one
INSERT INTO workspaces (name, slug, owner_id)
VALUES ($1, $2, $3)
RETURNING id, name, slug, owner_id, created_at, updated_at;

-- name: AddWorkspaceMember :exec
INSERT INTO workspace_members (workspace_id, user_id, role)
VALUES ($1, $2, $3);

-- name: ListWorkspacesByUser :many
SELECT w.id, w.name, w.slug, w.owner_id, wm.role, w.created_at, w.updated_at
FROM workspaces w
INNER JOIN workspace_members wm ON wm.workspace_id = w.id
WHERE wm.user_id = $1
ORDER BY w.created_at DESC;

-- name: GetWorkspaceByID :one
SELECT id, name, slug, owner_id, created_at, updated_at
FROM workspaces
WHERE id = $1;

-- name: GetWorkspaceMemberRole :one
SELECT role
FROM workspace_members
WHERE workspace_id = $1 AND user_id = $2;
