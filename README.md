# Uptrix

**Monitor. Measure. Improve.**

Uptrix is an API Monitoring & Analytics Platform (SaaS) built with Go, PostgreSQL, and Redis. It allows users to register API endpoints and websites, monitor their availability, measure response times, analyze historical performance, manage incidents, and receive notifications when problems occur.

> **Current Status:** Phase 0 — Project Initialization & Foundation.

---

## Product Goals

- Reliable, concurrent HTTP/API uptime monitoring
- Low-latency response time tracking and uptime analytics
- Incident lifecycle management and alerting (Email, Telegram)
- Multi-tenant workspace isolation with clean API boundaries

## Technology Stack

- **Backend:** Go 1.23, Chi v5, `log/slog`
- **Database:** PostgreSQL 16, `pgx/v5`, `golang-migrate` (with `sqlc` planned for Phase 1)
- **Cache & Queue:** Redis 7, `go-redis/v9` (with Asynq planned for scheduled jobs & workers)
- **Testing:** Go `testing`, `testify`
- **Infrastructure:** Docker, Docker Compose
- **API Docs:** OpenAPI 3.0 (`api/openapi.yaml`)

## Architecture Overview

```mermaid
flowchart LR
    Client["Client / Dashboard"] --> API["Uptrix API (Chi + slog)"]
    API --> PG["PostgreSQL 16 (pgxpool)"]
    API --> Redis["Redis 7 (go-redis)"]
    Scheduler["Scheduler (Phase 1+ Asynq)"] --> Redis
    Worker["Worker (Phase 1+ Asynq)"] --> Redis
    Worker --> PG
```

### Project Structure

```text
uptrix/
├── api/
│   └── openapi.yaml              # OpenAPI 3.0 specification
├── cmd/
│   ├── api/main.go               # HTTP API entrypoint
│   ├── scheduler/main.go         # Scheduler entrypoint (Phase 0 foundation)
│   └── worker/main.go            # Worker entrypoint (Phase 0 foundation)
├── db/
│   └── migrations/               # SQL migrations (golang-migrate)
├── internal/
│   ├── app/                      # Application wiring & graceful shutdown
│   ├── config/                   # Centralized env configuration & validation
│   ├── middleware/               # Security headers, logging, panic recovery
│   └── platform/
│       ├── database/             # PostgreSQL pool & health checks
│       ├── httpserver/           # Chi router, timeouts, JSON responses
│       ├── logger/               # Structured slog logger
│       └── redis/                # Redis client & health checks
├── .dockerignore
├── .env.example
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── Makefile
```

## Prerequisites

- Go 1.23+
- Docker & Docker Compose
- `migrate` CLI (`golang-migrate`) for running database migrations locally

## Environment Setup

Copy `.env.example` to `.env` and adjust values as needed:

```bash
cp .env.example .env
```

Never commit `.env` or real credentials to version control.

## Running with Docker Compose

Start PostgreSQL, Redis, and the Uptrix API:

```bash
make docker-up
```

View logs:

```bash
make docker-logs
```

Stop services:

```bash
make docker-down
```

## Running Locally

1. Start PostgreSQL and Redis (via Docker Compose or local services):

   ```bash
   docker compose up -d postgres redis
   ```

2. Download Go dependencies:

   ```bash
   go mod tidy
   ```

3. Run database migrations:

   ```bash
   make migrate-up
   ```

4. Start the API server:

   ```bash
   make dev
   ```

## Running Tests & Quality Checks

```bash
make fmt
make lint
make test
make test-coverage
make build
```

To run integration tests against live PostgreSQL and Redis instances:

```bash
RUN_INTEGRATION_TESTS=true go test -v ./...
```

## Available Endpoints

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health` | Application liveness check |
| `GET` | `/ready` | Dependency readiness check (PostgreSQL & Redis) |
| `GET` | `/api/v1` | API version information |

Example response (`GET /api/v1`):

```json
{
  "success": true,
  "message": "Uptrix API is running",
  "data": {
    "version": "v1"
  }
}
```

## Planned Development Phases

- **Phase 0 (Done):** Project initialization, configuration, logging, PostgreSQL & Redis clients, HTTP health/readiness endpoints, Docker environment, and baseline tests.
- **Phase 1 (Done):** Core schema migrations, `sqlc` setup, user authentication, and workspace management with RBAC.
- **Phase 2 (Done):** Monitor CRUD, Asynq scheduler & concurrent health-check workers.
- **Phase 3 (Done):** Incident management, uptime/latency analytics, and Email/Telegram notifications.
- **Phase 4 (Done):** React + TypeScript + Vite + Tailwind CSS dashboard in `web/`.

## Running the Frontend (`web/`)

```bash
cd web
npm install
npm run dev
```

The Vite dev server runs on `http://localhost:5173` and proxies `/api` requests to `http://localhost:8080`.
