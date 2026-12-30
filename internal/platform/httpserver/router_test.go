package httpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/config"
	"github.com/uptrix/uptrix/internal/platform/httpserver"
)

type mockChecker struct {
	err error
}

func (m mockChecker) HealthCheck(_ context.Context) error {
	return m.err
}

func newTestRouter(deps httpserver.Dependencies) http.Handler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.AppConfig{
		Env:     "test",
		Name:    "uptrix",
		Port:    "8080",
		Version: "v1",
	}
	return httpserver.NewRouter(cfg, log, deps)
}

func TestHealthEndpoint(t *testing.T) {
	router := newTestRouter(httpserver.Dependencies{})

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body struct {
		Success bool              `json:"success"`
		Message string            `json:"message"`
		Data    map[string]string `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.True(t, body.Success)
	assert.Equal(t, "ok", body.Data["status"])
	assert.Equal(t, "uptrix", body.Data["service"])
}

func TestReadyEndpoint_AllHealthy(t *testing.T) {
	router := newTestRouter(httpserver.Dependencies{
		Postgres: mockChecker{},
		Redis:    mockChecker{},
	})

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body struct {
		Success bool `json:"success"`
		Data    struct {
			Ready        bool              `json:"ready"`
			Dependencies map[string]string `json:"dependencies"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.True(t, body.Success)
	assert.True(t, body.Data.Ready)
	assert.Equal(t, "up", body.Data.Dependencies["postgres"])
	assert.Equal(t, "up", body.Data.Dependencies["redis"])
}

func TestReadyEndpoint_DependencyDown(t *testing.T) {
	router := newTestRouter(httpserver.Dependencies{
		Postgres: mockChecker{},
		Redis:    mockChecker{err: errors.New("connection refused")},
	})

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)

	var body struct {
		Success bool `json:"success"`
		Data    struct {
			Ready        bool              `json:"ready"`
			Dependencies map[string]string `json:"dependencies"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.False(t, body.Success)
	assert.False(t, body.Data.Ready)
	assert.Equal(t, "up", body.Data.Dependencies["postgres"])
	assert.Equal(t, "down", body.Data.Dependencies["redis"])
}

func TestVersionEndpoint(t *testing.T) {
	router := newTestRouter(httpserver.Dependencies{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body struct {
		Success bool              `json:"success"`
		Message string            `json:"message"`
		Data    map[string]string `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.True(t, body.Success)
	assert.Equal(t, "Uptrix API is running", body.Message)
	assert.Equal(t, "v1", body.Data["version"])
}
