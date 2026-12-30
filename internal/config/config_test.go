package config_test

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/config"
)

func setBaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "test")
	t.Setenv("APP_NAME", "uptrix")
	t.Setenv("APP_PORT", "8080")
	t.Setenv("DATABASE_HOST", "localhost")
	t.Setenv("DATABASE_PORT", "5432")
	t.Setenv("DATABASE_USER", "uptrix")
	t.Setenv("DATABASE_PASSWORD", "super_secret_pw")
	t.Setenv("DATABASE_NAME", "uptrix")
	t.Setenv("DATABASE_SSLMODE", "disable")
	t.Setenv("REDIS_HOST", "localhost")
	t.Setenv("REDIS_PORT", "6379")
	t.Setenv("REDIS_DB", "0")
}

func TestLoad_Success(t *testing.T) {
	setBaseEnv(t)

	cfg, err := config.Load()
	require.NoError(t, err)

	assert.Equal(t, "test", cfg.App.Env)
	assert.Equal(t, "uptrix", cfg.App.Name)
	assert.Equal(t, "8080", cfg.App.Port)
	assert.Equal(t, "v1", cfg.App.Version)
	assert.Equal(t, 10*time.Second, cfg.HTTP.ReadTimeout)
	assert.Equal(t, "localhost:6379", cfg.Redis.Addr())
	assert.Contains(t, cfg.Database.DSN(), "postgres://uptrix:super_secret_pw@localhost:5432/uptrix?sslmode=disable")
}

func TestLoad_MissingRequiredEnv(t *testing.T) {
	t.Setenv("DATABASE_HOST", "")
	t.Setenv("DATABASE_USER", "")
	t.Setenv("DATABASE_PASSWORD", "")
	t.Setenv("DATABASE_NAME", "")
	t.Setenv("REDIS_HOST", "")

	_, err := config.Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "DATABASE_HOST")
	assert.Contains(t, err.Error(), "DATABASE_USER")
	assert.Contains(t, err.Error(), "DATABASE_PASSWORD")
	assert.Contains(t, err.Error(), "DATABASE_NAME")
	assert.Contains(t, err.Error(), "REDIS_HOST")
}

func TestLoad_InvalidPortAndEnv(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("APP_PORT", "99999")
	t.Setenv("APP_ENV", "unknown")

	_, err := config.Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "APP_PORT")
	assert.Contains(t, err.Error(), "APP_ENV")
}

func TestLogValue_RedactsSecrets(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("REDIS_PASSWORD", "redis_secret")

	cfg, err := config.Load()
	require.NoError(t, err)

	var buf strings.Builder
	log := slog.New(slog.NewTextHandler(&buf, nil))
	log.Info("config loaded", slog.Any("db", cfg.Database), slog.Any("redis", cfg.Redis))

	out := buf.String()
	assert.NotContains(t, out, "super_secret_pw")
	assert.NotContains(t, out, "redis_secret")
	assert.Contains(t, out, "[REDACTED]")
}
