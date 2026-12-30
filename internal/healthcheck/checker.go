package healthcheck

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/uptrix/uptrix/internal/monitor"
)

const maxRedirects = 5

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
	client     *http.Client
	allowLocal bool
}

// NewChecker creates a secure HTTP health Checker that blocks private/loopback IPs.
func NewChecker() *Checker {
	return NewCheckerWithOptions(false)
}

// NewCheckerWithOptions creates an HTTP health Checker with configurable local target access.
func NewCheckerWithOptions(allowLocal bool) *Checker {
	dialer := &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if allowLocal {
				return dialer.DialContext(ctx, network, addr)
			}
			return safeDialContext(ctx, dialer, network, addr)
		},
	}

	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errors.New("stopped after too many redirects")
			}
			return validateTargetURL(req.URL, allowLocal)
		},
	}

	return &Checker{
		client:     client,
		allowLocal: allowLocal,
	}
}

// Check performs an HTTP request against the target URL and measures latency.
func (c *Checker) Check(ctx context.Context, targetURL, method string, timeout time.Duration, expectedStatus int) Result {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	parsed, err := url.ParseRequestURI(targetURL)
	if err != nil {
		return Result{
			Status:       monitor.StatusDown,
			ErrorMessage: fmt.Sprintf("invalid url: %v", err),
			CheckedAt:    time.Now().UTC(),
		}
	}
	if err := validateTargetURL(parsed, c.allowLocal); err != nil {
		return Result{
			Status:       monitor.StatusDown,
			ErrorMessage: err.Error(),
			CheckedAt:    time.Now().UTC(),
		}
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
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()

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

func validateTargetURL(u *url.URL, allowLocal bool) error {
	if u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("blocked url: only http and https schemes are allowed")
	}
	if allowLocal {
		return nil
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" {
		return errors.New("blocked target host: localhost is not allowed")
	}
	if ip := net.ParseIP(host); ip != nil && isBlockedIP(ip) {
		return fmt.Errorf("blocked target ip %s: private or loopback address", ip.String())
	}
	return nil
}

// safeDialContext resolves DNS and dials the validated IP directly to mitigate DNS rebinding.
func safeDialContext(ctx context.Context, dialer *net.Dialer, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}

	if ip := net.ParseIP(host); ip != nil {
		if isBlockedIP(ip) {
			return nil, fmt.Errorf("blocked target ip %s: private or loopback address", ip.String())
		}
		return dialer.DialContext(ctx, network, addr)
	}

	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("dns lookup failed: %w", err)
	}
	if len(ips) == 0 {
		return nil, errors.New("dns lookup returned no addresses")
	}

	for _, resolved := range ips {
		if isBlockedIP(resolved.IP) {
			return nil, fmt.Errorf("blocked resolved ip %s for host %s", resolved.IP.String(), host)
		}
	}

	// Dial the first validated IP directly so DNS cannot rebind between lookup and connect.
	return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
}

func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified()
}
