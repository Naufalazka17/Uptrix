-- Initial Phase 0 migration: prepares PostgreSQL extensions without business tables.
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
