package http

import (
	"context"
	nethttp "net/http"
	"strings"
)

type AccessTokenVerifier interface {
	Verify(accessToken string) (customerRef string, err error)
}

type customerRefContextKey struct{}

func RequireAccessToken(verifier AccessTokenVerifier) func(nethttp.Handler) nethttp.Handler {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(response nethttp.ResponseWriter, request *nethttp.Request) {
			scheme, token, found := strings.Cut(request.Header.Get("Authorization"), " ")
			if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
				writeError(response, nethttp.StatusUnauthorized, "UNAUTHORIZED", "Token de acceso inválido")
				return
			}
			customerRef, err := verifier.Verify(strings.TrimSpace(token))
			if err != nil {
				writeError(response, nethttp.StatusUnauthorized, "UNAUTHORIZED", "Token de acceso inválido")
				return
			}
			ctx := context.WithValue(request.Context(), customerRefContextKey{}, customerRef)
			next.ServeHTTP(response, request.WithContext(ctx))
		})
	}
}

func CustomerRef(ctx context.Context) string {
	value, _ := ctx.Value(customerRefContextKey{}).(string)
	return value
}
