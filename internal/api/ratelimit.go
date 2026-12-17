package api

import (
	"math"
	"net"
	"net/http"
	"strconv"

	"github.com/gautamN06/consentd/internal/ratelimit"
)

// wraps a handler and rejects clients that send too many requests.
// Clients are told apart by IP address. /healthz is never limited.
func RateLimit(l *ratelimit.SlidingWindow, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		ok, wait := l.Allow(clientIP(r))
		if !ok {
			secs := int(math.Ceil(wait.Seconds()))
			if secs < 1 {
				secs = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(secs))
			writeError(w, http.StatusTooManyRequests, "rate limit exceeded, try again later")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP uses the address of the direct connection. deliberately do not
// trust headers like X-Forwarded-For, because any client can fake them.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
