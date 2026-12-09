package http

import (
	"context"
	nethttp "net/http"
	"strings"
	authtoken "tecnocable-go/backend/internal/auth/adapters/token"
	"time"
)

type AccessTokenVerifier interface {
	Verify(accessToken string) (customerRef string, err error)
}

type customerRefContextKey struct{}
type accessSessionContextKey struct{}
type AccessSession struct {
	CustomerRef, JTI, SessionID string
	ExpiresAt                   time.Time
}
type sessionVerifier interface {
	VerifySession(string) (authtoken.AccessIdentity, error)
}

type contextualSessionVerifier interface {
	VerifySessionContext(context.Context, string) (authtoken.AccessIdentity, error)
}

func RequireAccessToken(verifier AccessTokenVerifier) func(nethttp.Handler) nethttp.Handler {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(response nethttp.ResponseWriter, request *nethttp.Request) {
			scheme, token, found := strings.Cut(request.Header.Get("Authorization"), " ")
			if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
				writeError(response, nethttp.StatusUnauthorized, "UNAUTHORIZED", "Token de acceso inválido")
				return
			}
			var customerRef string
			ctx := request.Context()
			if sessions, ok := verifier.(sessionVerifier); ok {
				var identity authtoken.AccessIdentity
				var sessionErr error
				if contextual, ok := verifier.(contextualSessionVerifier); ok {
					identity, sessionErr = contextual.VerifySessionContext(ctx, strings.TrimSpace(token))
				} else {
					identity, sessionErr = sessions.VerifySession(strings.TrimSpace(token))
				}
				if sessionErr != nil || identity.ID == "" || identity.JTI == "" {
					writeError(response, nethttp.StatusUnauthorized, "UNAUTHORIZED", "Token de acceso inválido")
					return
				}
				customerRef = identity.ID
				sessionID := identity.SessionID
				if sessionID == "" {
					sessionID = identity.JTI
				}
				ctx = context.WithValue(ctx, accessSessionContextKey{}, AccessSession{CustomerRef: identity.ID, JTI: identity.JTI, SessionID: sessionID, ExpiresAt: identity.ExpiresAt})
			} else {
				var err error
				customerRef, err = verifier.Verify(strings.TrimSpace(token))
				if err != nil {
					writeError(response, nethttp.StatusUnauthorized, "UNAUTHORIZED", "Token de acceso inválido")
					return
				}
			}
			ctx = context.WithValue(ctx, customerRefContextKey{}, customerRef)
			next.ServeHTTP(response, request.WithContext(ctx))
		})
	}
}

func Session(ctx context.Context) AccessSession {
	value, _ := ctx.Value(accessSessionContextKey{}).(AccessSession)
	return value
}

func CustomerRef(ctx context.Context) string {
	value, _ := ctx.Value(customerRefContextKey{}).(string)
	return value
}
