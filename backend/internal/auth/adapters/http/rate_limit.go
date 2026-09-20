package http

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net"
	nethttp "net/http"
	"strings"
	"time"
)

type AttemptLimiter interface {
	Allow(context.Context, string, int, time.Duration) (bool, error)
}

func RateLimit(limiter AttemptLimiter, scope string, limit int, window time.Duration, next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(response nethttp.ResponseWriter, request *nethttp.Request) {
		identity := rateLimitIdentity(request)
		sum := sha256.Sum256([]byte(identity))
		allowed, err := limiter.Allow(request.Context(), "auth-rate:"+scope+":"+hex.EncodeToString(sum[:]), limit, window)
		if err != nil {
			writeError(response, nethttp.StatusServiceUnavailable, "AUTH_TEMPORARILY_UNAVAILABLE", "Inténtalo nuevamente en unos momentos")
			return
		}
		if !allowed {
			response.Header().Set("Retry-After", "60")
			writeError(response, nethttp.StatusTooManyRequests, "TOO_MANY_ATTEMPTS", "Demasiados intentos. Espera un momento")
			return
		}
		next.ServeHTTP(response, request)
	})
}

func rateLimitIdentity(request *nethttp.Request) string {
	if customerRef := strings.TrimSpace(CustomerRef(request.Context())); customerRef != "" {
		return "customer:" + customerRef
	}

	host, _, err := net.SplitHostPort(request.RemoteAddr)
	if err != nil || strings.TrimSpace(host) == "" {
		return "remote:unknown"
	}
	return "remote:" + strings.TrimSpace(host)
}
