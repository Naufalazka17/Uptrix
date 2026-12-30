package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds the centralized application configuration loaded from environment variables.
type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Auth     AuthConfig
	SMTP     SMTPConfig
}

// SMTPConfig holds optional outbound email alert settings.
type SMTPConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	From     string
}

// LogValue redacts SMTP password when logged via slog.
func (s SMTPConfig) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", s.Host),
		slog.String("port", s.Port),
		slog.String("user", s.User),
		slog.String("password", "[REDACTED]"),
		slog.String("from", s.From),
	)
}

// AuthConfig holds JWT signing and token lifetime configuration.
type AuthConfig struct {
	JWTSecret string
	JWTTTL    time.Duration
}

// LogValue redacts the JWT signing secret when logged via slog.
func (a AuthConfig) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("jwt_secret", "[REDACTED]"),
		slog.Duration("jwt_ttl", a.JWTTTL),
	)
}

// AppConfig holds general application metadata and runtime settings.
type AppConfig struct {
	Env                string
	Name               string
	Port               string
	Version            string
	LogLevel           string
	CORSAllowedOrigin  string
	AllowLocalMonitors bool
}

// HTTPConfig holds HTTP server timeout settings.
type HTTPConfig struct {
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

// DatabaseConfig holds PostgreSQL connection and pool settings.
type DatabaseConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

// LogValue redacts sensitive database credentials when logged via slog.
func (d DatabaseConfig) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", d.Host),
		slog.String("port", d.Port),
		slog.String("user", d.User),
		slog.String("password", "[REDACTED]"),
		slog.String("name", d.Name),
		slog.String("sslmode", d.SSLMode),
		slog.Int("max_conns", int(d.MaxConns)),
		slog.Int("min_conns", int(d.MinConns)),
	)
}

// DSN builds a PostgreSQL connection string. Never log the returned value.
func (d DatabaseConfig) DSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   net.JoinHostPort(d.Host, d.Port),
		Path:   d.Name,
	}
	q := u.Query()
	q.Set("sslmode", d.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

// LogValue redacts sensitive Redis credentials when logged via slog.
func (r RedisConfig) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", r.Host),
		slog.String("port", r.Port),
		slog.String("password", "[REDACTED]"),
		slog.Int("db", r.DB),
	)
}

// Addr returns the host:port address for Redis.
func (r RedisConfig) Addr() string {
	return net.JoinHostPort(r.Host, r.Port)
}

// Load reads configuration from environment variables and validates required fields.
func Load() (Config, error) {
	var errs []error

	cfg := Config{
		App: AppConfig{
			Env:                getEnvOrDefault("APP_ENV", "development"),
			Name:               getEnvOrDefault("APP_NAME", "uptrix"),
			Port:               getEnvOrDefault("APP_PORT", "8080"),
			Version:            getEnvOrDefault("APP_VERSION", "v1"),
			LogLevel:           getEnvOrDefault("LOG_LEVEL", "info"),
			CORSAllowedOrigin:  getEnvOrDefault("CORS_ALLOWED_ORIGIN", "http://localhost:5173"),
			AllowLocalMonitors: strings.EqualFold(strings.TrimSpace(os.Getenv("ALLOW_LOCAL_MONITORS")), "true"),
		},
		HTTP: HTTPConfig{
			ReadTimeout:     parseDurationEnv("HTTP_READ_TIMEOUT", 10*time.Second, &errs),
			WriteTimeout:    parseDurationEnv("HTTP_WRITE_TIMEOUT", 10*time.Second, &errs),
			IdleTimeout:     parseDurationEnv("HTTP_IDLE_TIMEOUT", 60*time.Second, &errs),
			ShutdownTimeout: parseDurationEnv("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second, &errs),
		},
		Database: DatabaseConfig{
			Host:            requireEnv("DATABASE_HOST", &errs),
			Port:            getEnvOrDefault("DATABASE_PORT", "5432"),
			User:            requireEnv("DATABASE_USER", &errs),
			Password:        requireEnv("DATABASE_PASSWORD", &errs),
			Name:            requireEnv("DATABASE_NAME", &errs),
			SSLMode:         getEnvOrDefault("DATABASE_SSLMODE", "disable"),
			MaxConns:        parseInt32Env("DATABASE_MAX_CONNS", 25, &errs),
			MinConns:        parseInt32Env("DATABASE_MIN_CONNS", 5, &errs),
			MaxConnLifetime: parseDurationEnv("DATABASE_MAX_CONN_LIFETIME", time.Hour, &errs),
			MaxConnIdleTime: parseDurationEnv("DATABASE_MAX_CONN_IDLE_TIME", 30*time.Minute, &errs),
		},
		Redis: RedisConfig{
			Host:     requireEnv("REDIS_HOST", &errs),
			Port:     getEnvOrDefault("REDIS_PORT", "6379"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       parseIntEnv("REDIS_DB", 0, &errs),
		},
		Auth: AuthConfig{
			JWTSecret: getEnvOrDefault("JWT_SECRET", "dev-insecure-secret-change-me-in-production"),
			JWTTTL:    parseDurationEnv("JWT_TTL", 24*time.Hour, &errs),
		},
		SMTP: SMTPConfig{
			Host:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
			Port:     getEnvOrDefault("SMTP_PORT", "587"),
			User:     strings.TrimSpace(os.Getenv("SMTP_USER")),
			Password: os.Getenv("SMTP_PASSWORD"),
			From:     getEnvOrDefault("SMTP_FROM", "alerts@uptrix.local"),
		},
	}

	if cfg.App.Env == "production" && len(cfg.Auth.JWTSecret) < 32 {
		errs = append(errs, fmt.Errorf("JWT_SECRET must be at least 32 characters in production"))
	}

	validatePort("APP_PORT", cfg.App.Port, &errs)
	validatePort("DATABASE_PORT", cfg.Database.Port, &errs)
	validatePort("REDIS_PORT", cfg.Redis.Port, &errs)

	switch cfg.App.Env {
	case "development", "staging", "production", "test":
	default:
		errs = append(errs, fmt.Errorf("invalid APP_ENV %q: must be development, staging, production, or test", cfg.App.Env))
	}

	if cfg.Database.MinConns < 0 || cfg.Database.MaxConns <= 0 || cfg.Database.MinConns > cfg.Database.MaxConns {
		errs = append(errs, fmt.Errorf("invalid database pool bounds: min=%d max=%d", cfg.Database.MinConns, cfg.Database.MaxConns))
	}

	if cfg.Redis.DB < 0 {
		errs = append(errs, fmt.Errorf("invalid REDIS_DB %d: must be >= 0", cfg.Redis.DB))
	}

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}

	return cfg, nil
}

func getEnvOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func requireEnv(key string, errs *[]error) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		*errs = append(*errs, fmt.Errorf("missing required environment variable %s", key))
	}
	return val
}

func parseDurationEnv(key string, fallback time.Duration, errs *[]error) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		*errs = append(*errs, fmt.Errorf("invalid duration for %s (%q)", key, raw))
		return fallback
	}
	return d
}

func parseIntEnv(key string, fallback int, errs *[]error) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("invalid integer for %s (%q)", key, raw))
		return fallback
	}
	return v
}

func parseInt32Env(key string, fallback int32, errs *[]error) int32 {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("invalid int32 for %s (%q)", key, raw))
		return fallback
	}
	return int32(v)
}

func validatePort(key, port string, errs *[]error) {
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		*errs = append(*errs, fmt.Errorf("invalid port for %s (%q): must be between 1 and 65535", key, port))
	}
}
