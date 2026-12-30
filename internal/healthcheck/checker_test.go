package healthcheck_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/uptrix/uptrix/internal/healthcheck"
	"github.com/uptrix/uptrix/internal/monitor"
)

func TestChecker_UpAndDown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	checker := healthcheck.NewCheckerWithOptions(true)

	upRes := checker.Check(context.Background(), srv.URL+"/ok", http.MethodGet, 2*time.Second, http.StatusOK)
	assert.Equal(t, monitor.StatusUp, upRes.Status)
	assert.Equal(t, http.StatusOK, upRes.StatusCode)
	assert.Empty(t, upRes.ErrorMessage)

	downRes := checker.Check(context.Background(), srv.URL+"/fail", http.MethodGet, 2*time.Second, http.StatusOK)
	assert.Equal(t, monitor.StatusDown, downRes.Status)
	assert.Equal(t, http.StatusServiceUnavailable, downRes.StatusCode)
	assert.Contains(t, downRes.ErrorMessage, "unexpected status code")
}

func TestChecker_BlocksSSRFTargets(t *testing.T) {
	checker := healthcheck.NewChecker()

	cases := []string{
		"http://127.0.0.1:8080/health",
		"http://localhost:8080/health",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1/internal",
		"file:///etc/passwd",
	}

	for _, target := range cases {
		res := checker.Check(context.Background(), target, http.MethodGet, time.Second, http.StatusOK)
		assert.Equal(t, monitor.StatusDown, res.Status, "expected %s to be blocked", target)
		assert.Contains(t, res.ErrorMessage, "blocked", "expected blocked error for %s", target)
	}
}
