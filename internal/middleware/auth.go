package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type contextKey string

const (
	userIDContextKey        contextKey = "auth_user_id"
	workspaceRoleContextKey contextKey = "workspace_role"
)

// TokenVerifier validates a bearer token and returns the authenticated user's UUID.
type TokenVerifier interface {
	VerifyToken(token string) (uuid.UUID, error)
}

// WorkspaceRoleChecker returns a user's role in the given workspace.
type WorkspaceRoleChecker interface {
	GetMemberRole(ctx context.Context, workspaceID, userID uuid.UUID) (string, error)
}

// UserIDFromContext extracts the authenticated user's UUID from request context.
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDContextKey).(uuid.UUID)
	return id, ok && id != uuid.Nil
}

// WorkspaceRoleFromContext extracts the user's workspace role from request context.
func WorkspaceRoleFromContext(ctx context.Context) (string, bool) {
	role, ok := ctx.Value(workspaceRoleContextKey).(string)
	return role, ok && role != ""
}

// Authenticate enforces Bearer JWT authentication and stores the user ID in context.
func Authenticate(verifier TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" || !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
				writeAuthError(w, http.StatusUnauthorized, "missing or invalid authorization header")
				return
			}

			token := strings.TrimSpace(authHeader[len("Bearer "):])
			if token == "" {
				writeAuthError(w, http.StatusUnauthorized, "missing bearer token")
				return
			}

			userID, err := verifier.VerifyToken(token)
			if err != nil {
				writeAuthError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), userIDContextKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireWorkspaceRole verifies that the authenticated user belongs to {workspaceID} with one of allowedRoles.
func RequireWorkspaceRole(checker WorkspaceRoleChecker, allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromContext(r.Context())
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			workspaceID, err := uuid.Parse(chi.URLParam(r, "workspaceID"))
			if err != nil {
				writeAuthError(w, http.StatusBadRequest, "invalid workspace ID")
				return
			}

			role, err := checker.GetMemberRole(r.Context(), workspaceID, userID)
			if err != nil {
				writeAuthError(w, http.StatusForbidden, "workspace access denied")
				return
			}

			if len(allowedRoles) > 0 && !slices.Contains(allowedRoles, role) {
				writeAuthError(w, http.StatusForbidden, "insufficient workspace permissions")
				return
			}

			ctx := context.WithValue(r.Context(), workspaceRoleContextKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeAuthError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": false,
		"message": msg,
	})
}
