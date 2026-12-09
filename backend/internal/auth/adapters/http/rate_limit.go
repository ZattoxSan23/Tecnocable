package http

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	nethttp "net/http"
	"strings"
	"time"
)

type AttemptLimiter interface {
	Allow(context.Context, string, int, time.Duration) (bool, error)
}

func RateLimit(limiter AttemptLimiter, scope string, limit int, window time.Duration, next nethttp.Handler) nethttp.Handler {
	return rateLimitWithIdentity(limiter, scope, limit, window, next, rateLimitIdentity)
}

// RateLimitLogin scopes password attempts to the submitted account. The reverse
// proxy independently limits requests by client IP, including unknown accounts.
func RateLimitLogin(limiter AttemptLimiter, scope string, limit int, window time.Duration, next nethttp.Handler) nethttp.Handler {
	return rateLimitWithIdentity(limiter, scope, limit, window, next, func(request *nethttp.Request) string {
		body, err := io.ReadAll(io.LimitReader(request.Body, 4097))
		request.Body = io.NopCloser(strings.NewReader(string(body)))
		if err != nil || len(body) > 4096 {
			return rateLimitIdentity(request)
		}
		var input struct {
			Username string `json:"username"`
			DNI      string `json:"dni"`
		}
		if json.Unmarshal(body, &input) != nil {
			return rateLimitIdentity(request)
		}
		account := strings.ToLower(strings.TrimSpace(input.Username))
		if account == "" {
			account = strings.TrimSpace(input.DNI)
		}
		if account == "" || len(account) > 128 {
			return rateLimitIdentity(request)
		}
		return "account:" + account
	})
}

func RateLimitProfile(limiter AttemptLimiter, scope string, limit int, window time.Duration, next nethttp.Handler) nethttp.Handler {
	return rateLimitWithIdentity(limiter, scope, limit, window, next, func(request *nethttp.Request) string {
		return rateLimitIdentity(request) + ":profile:" + request.PathValue("profile_id")
	})
}

func RateLimitSelectedProfile(limiter AttemptLimiter, scope string, limit int, window time.Duration, next nethttp.Handler) nethttp.Handler {
	return rateLimitWithIdentity(limiter, scope, limit, window, next, func(request *nethttp.Request) string {
		return rateLimitIdentity(request) + ":profile:" + request.Header.Get("X-Profile-ID")
	})
}

func rateLimitWithIdentity(limiter AttemptLimiter, scope string, limit int, window time.Duration, next nethttp.Handler, identityFor func(*nethttp.Request) string) nethttp.Handler {
	return nethttp.HandlerFunc(func(response nethttp.ResponseWriter, request *nethttp.Request) {
		identity := identityFor(request)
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
