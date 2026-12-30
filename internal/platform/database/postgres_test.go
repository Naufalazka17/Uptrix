package database_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/config"
	"github.com/uptrix/uptrix/internal/platform/database"
)

func TestHealthCheck_NilClient(t *testing.T) {
	var client *database.Client
	err := client.HealthCheck(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")
}

func TestNew_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	cfg := config.DatabaseConfig{
		Host:            "127.0.0.1",
		Port:            "59999",
		User:            "uptrix",
		Password:        "change_me",
		Name:            "uptrix",
		SSLMode:         "disable",
		MaxConns:        5,
		MinConns:        1,
		MaxConnLifetime: time.Minute,
		MaxConnIdleTime: time.Minute,
	}

	_, err := database.New(ctx, cfg)
	require.Error(t, err)
}

func TestNew_Integration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION_TESTS") != "true" {
		t.Skip("skipping postgres integration test; set RUN_INTEGRATION_TESTS=true to run")
	}

	cfg, err := config.Load()
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := database.New(ctx, cfg.Database)
	require.NoError(t, err)
	defer client.Close()

	require.NoError(t, client.HealthCheck(ctx))
}
