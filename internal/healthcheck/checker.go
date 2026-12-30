package healthcheck

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/uptrix/uptrix/internal/monitor"
)

// Result holds the outcome of a single HTTP health check.
type Result struct {
	Status         string
	StatusCode     int
	ResponseTimeMS int
	ErrorMessage   string
	CheckedAt      time.Time
}

// Checker executes HTTP health checks against target endpoints.
type Checker struct {
	client *http.Client
}

// NewChecker creates a new HTTP health Checker.
func NewChecker() *Checker {
	return &Checker{
		client: &http.Client{},
	}
}

// Check performs an HTTP request against the target URL and measures latency.
func (c *Checker) Check(ctx context.Context, targetURL, method string, timeout time.Duration, expectedStatus int) Result {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, method, targetURL, nil)
	if err != nil {
		return Result{
			Status:       monitor.StatusDown,
			ErrorMessage: fmt.Sprintf("build request: %v", err),
			CheckedAt:    time.Now().UTC(),
		}
	}
	req.Header.Set("User-Agent", "Uptrix-Monitor/1.0")

	start := time.Now()
	resp, err := c.client.Do(req)
	elapsedMS := int(time.Since(start).Milliseconds())
	checkedAt := time.Now().UTC()

	if err != nil {
		return Result{
			Status:         monitor.StatusDown,
			ResponseTimeMS: elapsedMS,
			ErrorMessage:   err.Error(),
			CheckedAt:      checkedAt,
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != expectedStatus {
		return Result{
			Status:         monitor.StatusDown,
			StatusCode:     resp.StatusCode,
			ResponseTimeMS: elapsedMS,
			ErrorMessage:   fmt.Sprintf("unexpected status code: got %d, expected %d", resp.StatusCode, expectedStatus),
			CheckedAt:      checkedAt,
		}
	}

	return Result{
		Status:         monitor.StatusUp,
		StatusCode:     resp.StatusCode,
		ResponseTimeMS: elapsedMS,
		CheckedAt:      checkedAt,
	}
}
