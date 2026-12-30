package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"github.com/uptrix/uptrix/internal/middleware"
)

type stubVerifier struct {
	userID uuid.UUID
	err    error
}

func (s stubVerifier) VerifyToken(_ string) (uuid.UUID, error) {
	return s.userID, s.err
}

type stubRoleChecker struct {
	role string
	err  error
}

func (s stubRoleChecker) GetMemberRole(_ context.Context, _, _ uuid.UUID) (string, error) {
	return s.role, s.err
}

func TestAuthenticate(t *testing.T) {
	uid := uuid.New()
	h := middleware.Authenticate(stubVerifier{userID: uid})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok := middleware.UserIDFromContext(r.Context())
		assert.True(t, ok)
		assert.Equal(t, uid, got)
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	reqNoAuth := httptest.NewRequest(http.MethodGet, "/", nil)
	recNoAuth := httptest.NewRecorder()
	h.ServeHTTP(recNoAuth, reqNoAuth)
	assert.Equal(t, http.StatusUnauthorized, recNoAuth.Code)
}

func TestRequireWorkspaceRole(t *testing.T) {
	uid := uuid.New()
	wsID := uuid.New()

	r := chi.NewRouter()
	r.Use(middleware.Authenticate(stubVerifier{userID: uid}))
	r.With(middleware.RequireWorkspaceRole(stubRoleChecker{role: "viewer"}, "owner", "admin")).
		Get("/workspaces/{workspaceID}", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

	req := httptest.NewRequest(http.MethodGet, "/workspaces/"+wsID.String(), nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusForbidden, rec.Code)

	r2 := chi.NewRouter()
	r2.Use(middleware.Authenticate(stubVerifier{userID: uid}))
	r2.With(middleware.RequireWorkspaceRole(stubRoleChecker{err: errors.New("not a member")}, "owner")).
		Get("/workspaces/{workspaceID}", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})

	rec2 := httptest.NewRecorder()
	r2.ServeHTTP(rec2, req)
	assert.Equal(t, http.StatusForbidden, rec2.Code)
}
