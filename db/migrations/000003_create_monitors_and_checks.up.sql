-- Phase 2: Monitors and Health Check Results
CREATE TABLE IF NOT EXISTS monitors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    method TEXT NOT NULL DEFAULT 'GET' CHECK (method IN ('GET', 'HEAD', 'POST')),
    interval_seconds INT NOT NULL DEFAULT 60 CHECK (interval_seconds >= 10),
    timeout_ms INT NOT NULL DEFAULT 5000 CHECK (timeout_ms >= 500 AND timeout_ms <= 30000),
    expected_status INT NOT NULL DEFAULT 200 CHECK (expected_status >= 100 AND expected_status <= 599),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_status TEXT NOT NULL DEFAULT 'unknown' CHECK (last_status IN ('unknown', 'up', 'down')),
    last_checked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS health_checks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    monitor_id UUID NOT NULL REFERENCES monitors(id) ON DELETE CASCADE,
    status TEXT NOT NULL CHECK (status IN ('up', 'down')),
    status_code INT NOT NULL DEFAULT 0,
    response_time_ms INT NOT NULL,
    error_message TEXT NOT NULL DEFAULT '',
    checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_monitors_workspace_id ON monitors(workspace_id);
CREATE INDEX IF NOT EXISTS idx_monitors_active_due ON monitors(is_active, last_checked_at);
CREATE INDEX IF NOT EXISTS idx_health_checks_monitor_checked_at ON health_checks(monitor_id, checked_at DESC);
