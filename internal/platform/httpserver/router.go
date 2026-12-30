package httpserver

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/uptrix/uptrix/internal/config"
	"github.com/uptrix/uptrix/internal/middleware"
)

// DependencyChecker verifies whether an external dependency is ready to serve traffic.
type DependencyChecker interface {
	HealthCheck(ctx context.Context) error
}

// AuthHandlers defines HTTP handlers for authentication endpoints.
type AuthHandlers interface {
	Register(w http.ResponseWriter, r *http.Request)
	Login(w http.ResponseWriter, r *http.Request)
	Me(w http.ResponseWriter, r *http.Request)
}

// WorkspaceHandlers defines HTTP handlers for workspace management endpoints.
type WorkspaceHandlers interface {
	Create(w http.ResponseWriter, r *http.Request)
	List(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	AddMember(w http.ResponseWriter, r *http.Request)
}

// Dependencies holds the external systems and handlers wired into the router.
type Dependencies struct {
	Postgres      DependencyChecker
	Redis         DependencyChecker
	TokenVerifier middleware.TokenVerifier
	RoleChecker   middleware.WorkspaceRoleChecker
	Auth          AuthHandlers
	Workspace     WorkspaceHandlers
}

// NewRouter constructs the Chi router with middleware and Phase 0 foundation endpoints.
func NewRouter(cfg config.AppConfig, log *slog.Logger, deps Dependencies) http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.Recoverer(log))
	r.Use(middleware.RequestLogger(log))

	r.Get("/health", healthHandler(cfg))
	r.Get("/ready", readyHandler(deps))

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/", versionHandler(cfg))

		if deps.Auth != nil {
			r.Route("/auth", func(r chi.Router) {
				r.Post("/register", deps.Auth.Register)
				r.Post("/login", deps.Auth.Login)
				if deps.TokenVerifier != nil {
					r.With(middleware.Authenticate(deps.TokenVerifier)).Get("/me", deps.Auth.Me)
				}
			})
		}

		if deps.Workspace != nil && deps.TokenVerifier != nil {
			r.Route("/workspaces", func(r chi.Router) {
				r.Use(middleware.Authenticate(deps.TokenVerifier))
				r.Post("/", deps.Workspace.Create)
				r.Get("/", deps.Workspace.List)

				if deps.RoleChecker != nil {
					r.Route("/{workspaceID}", func(r chi.Router) {
						r.With(middleware.RequireWorkspaceRole(deps.RoleChecker, "owner", "admin", "member", "viewer")).
							Get("/", deps.Workspace.Get)
						r.With(middleware.RequireWorkspaceRole(deps.RoleChecker, "owner", "admin")).
							Post("/members", deps.Workspace.AddMember)
					})
				}
			})
		}
	})

	return r
}

// NewServer creates a configured *http.Server with explicit timeouts.
func NewServer(cfg config.Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.App.Port),
		Handler:           handler,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
	}
}

func healthHandler(cfg config.AppConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, Response{
			Success: true,
			Message: "Uptrix API is healthy",
			Data: map[string]string{
				"status":  "ok",
				"service": cfg.Name,
				"env":     cfg.Env,
			},
		})
	}
}

func readyHandler(deps Dependencies) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		pgStatus := "up"
		if deps.Postgres == nil || deps.Postgres.HealthCheck(ctx) != nil {
			pgStatus = "down"
		}

		redisStatus := "up"
		if deps.Redis == nil || deps.Redis.HealthCheck(ctx) != nil {
			redisStatus = "down"
		}

		ready := pgStatus == "up" && redisStatus == "up"
		status := http.StatusOK
		msg := "All dependencies are ready"
		if !ready {
			status = http.StatusServiceUnavailable
			msg = "One or more dependencies are unavailable"
		}

		WriteJSON(w, status, Response{
			Success: ready,
			Message: msg,
			Data: map[string]any{
				"ready": ready,
				"dependencies": map[string]string{
					"postgres": pgStatus,
					"redis":    redisStatus,
				},
			},
		})
	}
}

func versionHandler(cfg config.AppConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, Response{
			Success: true,
			Message: "Uptrix API is running",
			Data: map[string]string{
				"version": cfg.Version,
			},
		})
	}
}
