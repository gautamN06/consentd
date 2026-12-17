package api

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/gautamN06/consentd/internal/ratelimit"
)

func limitedServer(t *testing.T, limit int) http.Handler {
	t.Helper()
	l, err := ratelimit.New(limit, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	return RateLimit(l, newServer())
}

func request(h http.Handler, method, path, ip string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.RemoteAddr = ip + ":50000"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRateLimitReturns429WithRetryAfter(t *testing.T) {
	h := limitedServer(t, 2)
	for i := 0; i < 2; i++ {
		if rec := request(h, "GET", "/v1/decisions", "10.0.0.1"); rec.Code == http.StatusTooManyRequests {
			t.Fatalf("request %d should not be limited", i+1)
		}
	}
	rec := request(h, "GET", "/v1/decisions", "10.0.0.1")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", rec.Code)
	}
	secs, err := strconv.Atoi(rec.Header().Get("Retry-After"))
	if err != nil || secs < 1 {
		t.Fatalf("Retry-After = %q, want a positive number of seconds", rec.Header().Get("Retry-After"))
	}
}

func TestRateLimitIsPerClientAndSkipsHealth(t *testing.T) {
	h := limitedServer(t, 1)
	request(h, "GET", "/v1/decisions", "10.0.0.1")
	if rec := request(h, "GET", "/v1/decisions", "10.0.0.1"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("second request from same client: status = %d, want 429", rec.Code)
	}
	if rec := request(h, "GET", "/v1/decisions", "10.0.0.2"); rec.Code == http.StatusTooManyRequests {
		t.Fatal("a different client should not be limited")
	}
	for i := 0; i < 5; i++ {
		if rec := request(h, "GET", "/healthz", "10.0.0.1"); rec.Code != http.StatusOK {
			t.Fatalf("healthz status = %d, want 200 (never limited)", rec.Code)
		}
	}
}
