package redis_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/uptrix/uptrix/internal/config"
	"github.com/uptrix/uptrix/internal/platform/redis"
)

func TestHealthCheck_NilClient(t *testing.T) {
	var client *redis.Client
	err := client.HealthCheck(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")
}

func TestNew_UnreachableRedis(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	cfg := config.RedisConfig{
		Host: "127.0.0.1",
		Port: "59998",
		DB:   0,
	}

	_, err := redis.New(ctx, cfg)
	require.Error(t, err)
}

func TestNew_Integration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION_TESTS") != "true" {
		t.Skip("skipping redis integration test; set RUN_INTEGRATION_TESTS=true to run")
	}

	cfg, err := config.Load()
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := redis.New(ctx, cfg.Redis)
	require.NoError(t, err)
	defer func() {
		_ = client.Close()
	}()

	require.NoError(t, client.HealthCheck(ctx))
}
