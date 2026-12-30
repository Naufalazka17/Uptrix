-- Rollback Phase 1: Users, Workspaces, and Workspace Memberships
DROP TABLE IF EXISTS workspace_members;
DROP TABLE IF EXISTS workspaces;
DROP TABLE IF EXISTS users;
