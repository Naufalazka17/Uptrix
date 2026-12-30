-- name: CreateMonitor :one
INSERT INTO monitors (workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status, is_active, last_status, last_checked_at, created_at, updated_at;

-- name: ListMonitorsByWorkspace :many
SELECT id, workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status, is_active, last_status, last_checked_at, created_at, updated_at
FROM monitors
WHERE workspace_id = $1
ORDER BY created_at DESC;

-- name: GetMonitorByID :one
SELECT id, workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status, is_active, last_status, last_checked_at, created_at, updated_at
FROM monitors
WHERE id = $1 AND workspace_id = $2;

-- name: DeleteMonitor :execrows
DELETE FROM monitors
WHERE id = $1 AND workspace_id = $2;

-- name: ListDueMonitors :many
SELECT id, workspace_id, name, url, method, interval_seconds, timeout_ms, expected_status, is_active, last_status, last_checked_at, created_at, updated_at
FROM monitors
WHERE is_active = TRUE
  AND (last_checked_at IS NULL OR last_checked_at + (interval_seconds * INTERVAL '1 second') <= NOW());
