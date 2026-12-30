# Uptrix — Comprehensive Engineering & Security Audit Report

**Date:** 2026-12-31  
**Scope:** Full repository audit across Build Consistency, Docker, Code Quality, Security, Monitoring Engine, Testing, Frontend, and Documentation.

---

## 1. Executive Summary

The Uptrix codebase (`github.com/uptrix/uptrix`) has been audited and hardened without rewriting core modules. All Go packages compile cleanly, `go vet ./...` reports zero issues, all 12 tested Go packages pass uncached with `-race`, and the React/TypeScript frontend (`web/`) compiles cleanly with `tsc && vite build`.

---

## 2. Issues Discovered & Severity

| ID | Category | Issue | Severity | Status |
| --- | --- | --- | --- | --- |
| A-1 | Build Consistency | `go.mod` declared `go 1.25` while `Dockerfile` used `golang:1.23-alpine` and `README.md` stated `Go 1.23+`. | **High** | Fixed |
| A-2 | Build Consistency | `Dockerfile` did not copy `go.sum` during `go mod download`. | **Medium** | Fixed |
| B-1 | Docker Compose | `api` service set container `APP_PORT: ${APP_PORT:-8080}` while mapping `${APP_PORT:-8080}:8080` and healthchecking `localhost:8080`. | **High** | Fixed |
| C-1 | Code Quality | `SMTP_*` and `CORS_ALLOWED_ORIGIN` were read directly via `os.Getenv` outside `internal/config`. | **Medium** | Fixed |
| C-2 | Code Quality | Duplicated JSON error helper in `internal/middleware` and duplicated UUID path parameter parsing in handlers. | **Medium** | Fixed |
| D-1 | Security (SSRF / Redirects / DNS Rebinding) | `healthcheck.Checker` used a default `http.Client` that followed redirects without validation and did not validate resolved IPs at dial time. | **Critical** | Fixed |
| D-2 | Security (DoS) | HTTP handlers decoded JSON bodies without `http.MaxBytesReader`. | **Medium** | Fixed |
| E-1 | Monitoring Engine | `incidents` lacked a partial unique index to prevent concurrent workers from opening duplicate incidents for the same monitor. | **Medium** | Fixed |
| E-2 | Monitoring Engine | `healthcheck.Worker` lacked unit tests for check persistence and incident state transitions. | **Medium** | Fixed |
| F-1 | Frontend Build | `web/src/vite-env.d.ts` was missing (`import.meta.env` failed `tsc`) and `App.tsx` had a `Record<string, string>` union type error. | **High** | Fixed |
| G-1 | Documentation | `README.md` contained contradictions between Phase 0 header/diagram/endpoints and Phases 0–4 completion status. | **High** | Fixed |

---

## 3. Fixes Implemented & Files Changed

- **Build & Docker:**
  - `Dockerfile`: Updated builder image to `golang:1.25-alpine` and copied `go.mod go.sum` prior to `go mod download`.
  - `docker-compose.yml`: Pinned container internal `APP_PORT: "8080"` on `api` so external `${APP_PORT:-8080}:8080` port overrides remain consistent with the `:8080/health` check.
- **Configuration & Code Quality:**
  - `internal/config/config.go`: Added `CORSAllowedOrigin`, `AllowLocalMonitors`, and `SMTPConfig` (with `LogValue()` redacting `SMTP.Password`).
  - `internal/middleware/cors.go`: Parameterized `CORS(allowedOrigin string)`.
  - `internal/middleware/middleware.go` & `internal/middleware/auth.go`: Added `MaxBodyBytes(1 << 20)` (1 MiB cap) and consolidated `writeJSONError`.
  - `internal/platform/httpserver/response.go` & `internal/monitor/handler.go`: Added shared `httpserver.ParseUUIDParam`.
  - `internal/platform/httpserver/router.go`, `internal/app/app.go`, `internal/notification/sender.go`, `cmd/worker/main.go`: Wired centralized `CORSAllowedOrigin`, `SMTPConfig`, and `AllowLocalMonitors`.
- **Security (SSRF, Redirects & DNS Rebinding):**
  - `internal/healthcheck/checker.go`: Added `safeDialContext` to resolve DNS and reject loopback, private, link-local, multicast, and unspecified IPs, dialing the validated IP directly to mitigate DNS rebinding; added `CheckRedirect` validation (max 5 redirects, scheme/host checks) and bounded response body draining (`io.LimitReader(resp.Body, 4096)`).
- **Monitoring Engine & Tests:**
  - `db/migrations/000004_create_incidents_and_notifications.up.sql` & `internal/incident/repository.go`: Added partial unique index `idx_incidents_one_open_per_monitor` and graceful `23505` conflict handling.
  - `internal/healthcheck/checker_test.go`, `internal/healthcheck/worker_test.go`, `internal/middleware/middleware_test.go`: Added SSRF blocking tests, worker incident transition tests, and CORS/MaxBodyBytes tests.
- **Frontend & Documentation:**
  - `web/src/vite-env.d.ts` & `web/src/App.tsx`: Fixed TypeScript compilation errors.
  - `README.md`: Aligned Go 1.25+, architecture diagram, project tree, endpoints table, and Phases 0–4 implementation status.

---

## 4. Verification Results

Executed uncached verification commands (`exit code 0`):

1. **Frontend Build (`npm --prefix web run build`):**
   - `tsc && vite build`: passed (`32 modules transformed`, built in `6.15s`).
2. **Formatting & Static Analysis (`gofmt -s -w . && go vet ./...`):**
   - Passed with zero warnings.
3. **Go Tests (`go test -count=1 -race ./...`):**
   - `internal/analytics`: `ok` (`1.047s`)
   - `internal/auth`: `ok` (`6.438s`)
   - `internal/config`: `ok` (`1.037s`)
   - `internal/healthcheck`: `ok` (`1.044s`)
   - `internal/incident`: `ok` (`1.046s`)
   - `internal/middleware`: `ok` (`1.030s`)
   - `internal/monitor`: `ok` (`1.035s`)
   - `internal/notification`: `ok` (`1.035s`)
   - `internal/platform/database`: `ok` (`1.058s`, live integration test skipped without `RUN_INTEGRATION_TESTS=true`)
   - `internal/platform/httpserver`: `ok` (`1.030s`)
   - `internal/platform/redis`: `ok` (`1.105s`, live integration test skipped without `RUN_INTEGRATION_TESTS=true`)
   - `internal/workspace`: `ok` (`1.027s`)
4. **Go Build (`go build ./...`):**
   - Passed across all packages (`cmd/api`, `cmd/scheduler`, `cmd/worker`, `internal/...`).

---

## 5. Remaining Limitations & Recommended Next Steps

1. **Docker & Live DB/Redis Integration:** `docker` is not installed in this environment, so `docker build`, `docker compose up`, and `RUN_INTEGRATION_TESTS=true go test -v ./...` must be run in an environment with Docker/PostgreSQL/Redis running.
2. **Auth Rate Limiting:** Per-IP rate limiting on `/api/v1/auth/login` and `/api/v1/auth/register` is not yet implemented and is recommended before production exposure.
3. **Remaining Handler Refactor:** `workspace`, `incident`, `analytics`, and `notification` handlers can optionally be updated to reuse `httpserver.ParseUUIDParam` for consistency with `monitor/handler.go`.
