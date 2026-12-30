# Uptrix

**Monitor. Measure. Improve.**

Uptrix is an API Monitoring & Analytics Platform (SaaS) built with Go, PostgreSQL, Redis, and React. It allows users to register API endpoints and websites, monitor their availability, measure response times, analyze uptime, manage incidents, and receive notifications when problems occur.

> **Current Status:** Phases 0–4 implemented (Core API, Auth & Workspaces, Monitor Engine & Workers, Incidents/Analytics/Notifications, and React Dashboard).

---

## Product Goals

- Reliable, concurrent HTTP/API uptime monitoring with SSRF & DNS rebinding protection
- Low-latency response time tracking and uptime analytics (`24h`, `7d`, `30d`)
- Incident lifecycle management and alerting (Email SMTP, Telegram Bot)
- Multi-tenant workspace isolation with role-based access control (`owner`, `admin`, `member`, `viewer`)

## Technology Stack

- **Backend:** Go 1.25+, Chi v5, `log/slog`, `pgx/v5`, `go-redis/v9`, Asynq
- **Database & Migrations:** PostgreSQL 16, `golang-migrate`, `sqlc` (configured in `sqlc.yaml`)
- **Frontend:** React 18, TypeScript, Vite, Tailwind CSS (`web/`)
- **Testing:** Go `testing` (`-race`), `testify`, `httptest`
- **Infrastructure:** Docker, Docker Compose
- **API Docs:** OpenAPI 3.0 (`api/openapi.yaml`)

## Architecture Overview

```mermaid
flowchart LR
    Client["Web Dashboard (React/Vite)"] --> API["Uptrix API (Chi + slog)"]
    API --> PG["PostgreSQL 16 (pgxpool)"]
    API --> Redis["Redis 7 (go-redis)"]
    Scheduler["Uptrix Scheduler (Asynq)"] --> PG
    Scheduler --> Redis
    Worker["Uptrix Worker (Asynq)"] --> Redis
    Worker --> PG
    Worker --> Alerts["Email / Telegram Alerts"]
```

### Project Structure

```text
uptrix/
├── api/
│   └── openapi.yaml              # OpenAPI 3.0 specification
├── cmd/
│   ├── api/main.go               # HTTP API entrypoint
│   ├── scheduler/main.go         # Asynq due-monitor scheduler
│   └── worker/main.go            # Asynq health-check & incident worker
├── db/
│   ├── migrations/               # SQL migrations (golang-migrate)
│   └── queries/                  # sqlc query definitions
├── internal/
│   ├── analytics/                # Uptime & latency aggregation
│   ├── app/                      # Application wiring & graceful shutdown
│   ├── auth/                     # Registration, login, JWT lifecycle
│   ├── config/                   # Centralized env configuration & validation
│   ├── healthcheck/              # HTTP checker (SSRF-hardened) & Asynq worker
│   ├── incident/                 # Incident lifecycle & state transitions
│   ├── middleware/               # CORS, security headers, auth, RBAC, recovery
│   ├── monitor/                  # Monitor CRUD & check history
│   ├── notification/             # Email & Telegram notification channels
│   ├── platform/                 # Database, Redis, logger, HTTP server
│   └── workspace/                # Multi-tenant workspaces & memberships
├── web/                          # React + TypeScript + Vite + Tailwind UI
├── .dockerignore
├── .env.example
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
├── Makefile
└── sqlc.yaml
```

## Prerequisites

- Go 1.25+
- Docker & Docker Compose
- `migrate` CLI (`golang-migrate`) for running database migrations locally
- Node.js 20+ (for the `web/` frontend)

## Environment Setup

Copy `.env.example` to `.env` and adjust values as needed:

```bash
cp .env.example .env
```

Never commit `.env` or real credentials to version control.

## Running with Docker Compose

Start PostgreSQL, Redis, API, Scheduler, and Worker:

```bash
make docker-up
```

View logs or stop services:

```bash
make docker-logs
make docker-down
```

## Running Locally

1. Start PostgreSQL and Redis:

   ```bash
   docker compose up -d postgres redis
   ```

2. Run database migrations:

   ```bash
   make migrate-up
   ```

3. Start the API, scheduler, and worker (in separate terminals):

   ```bash
   make dev
   go run ./cmd/scheduler
   go run ./cmd/worker
   ```

4. Start the frontend (`web/`):

   ```bash
   cd web
   npm install
   npm run dev
   ```

   The Vite dev server runs on `http://localhost:5173` and proxies `/api` requests to `http://localhost:8080`.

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

See [api/openapi.yaml](api/openapi.yaml) for the full specification.

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/health` | Application liveness check |
| `GET` | `/ready` | Dependency readiness check (PostgreSQL & Redis) |
| `GET` | `/api/v1` | API version information |
| `POST` | `/api/v1/auth/register` | Register a new user |
| `POST` | `/api/v1/auth/login` | Login and obtain a JWT |
| `GET` | `/api/v1/auth/me` | Get current authenticated user |
| `POST` | `/api/v1/workspaces` | Create a workspace |
| `GET` | `/api/v1/workspaces` | List user workspaces |
| `GET` | `/api/v1/workspaces/{workspaceID}` | Get workspace details |
| `POST` | `/api/v1/workspaces/{workspaceID}/members` | Add or update workspace member |
| `POST` | `/api/v1/workspaces/{workspaceID}/monitors` | Create a monitor |
| `GET` | `/api/v1/workspaces/{workspaceID}/monitors` | List monitors |
| `GET/PATCH/DELETE` | `/api/v1/workspaces/{workspaceID}/monitors/{monitorID}` | Manage a monitor |
| `GET` | `/api/v1/workspaces/{workspaceID}/monitors/{monitorID}/checks` | List recent health checks |
| `GET` | `/api/v1/workspaces/{workspaceID}/monitors/{monitorID}/analytics` | Get uptime & latency stats |
| `GET` | `/api/v1/workspaces/{workspaceID}/incidents` | List workspace incidents |
| `POST` | `/api/v1/workspaces/{workspaceID}/incidents/{incidentID}/acknowledge` | Acknowledge an incident |
| `POST` | `/api/v1/workspaces/{workspaceID}/incidents/{incidentID}/resolve` | Resolve an incident |
| `POST/GET` | `/api/v1/workspaces/{workspaceID}/notifications/channels` | Create or list notification channels |
| `DELETE` | `/api/v1/workspaces/{workspaceID}/notifications/channels/{channelID}` | Delete a notification channel |

## Implementation Status

- **Phase 0 (Implemented):** Configuration, structured logging, PostgreSQL & Redis clients, health/readiness endpoints, Docker environment.
- **Phase 1 (Implemented):** Users, workspaces, RBAC middleware, JWT authentication.
- **Phase 2 (Implemented):** Monitor CRUD, Asynq scheduler, concurrent SSRF-hardened health-check worker.
- **Phase 3 (Implemented):** Incident lifecycle management, uptime/latency analytics, Email & Telegram notifications.
- **Phase 4 (Implemented):** React + TypeScript + Vite + Tailwind CSS dashboard (`web/`).
