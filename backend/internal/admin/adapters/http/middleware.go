package http

import (
	"context"
	nethttp "net/http"
	"strings"

	"tecnocable-go/backend/internal/admin/application"
	"tecnocable-go/backend/internal/admin/domain"
	authtoken "tecnocable-go/backend/internal/auth/adapters/token"
)

type AdminTokenVerifier interface {
	VerifyAdmin(accessToken string) (authtoken.AccessIdentity, error)
}
type AdminIdentityStore interface {
	FindAdminByID(context.Context, string) (domain.Admin, error)
}
type actorKey struct{}

func RequireAdmin(verifier AdminTokenVerifier, stores ...AdminIdentityStore) func(nethttp.Handler) nethttp.Handler {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(response nethttp.ResponseWriter, request *nethttp.Request) {
			scheme, token, found := strings.Cut(request.Header.Get("Authorization"), " ")
			if !found || !strings.EqualFold(scheme, "Bearer") {
				writeError(response, nethttp.StatusUnauthorized, "UNAUTHORIZED", "Sesión administrativa inválida")
				return
			}
			identity, err := verifier.VerifyAdmin(strings.TrimSpace(token))
			role := domain.Role(identity.Role)
			if err != nil || !role.Valid() {
				writeError(response, nethttp.StatusUnauthorized, "UNAUTHORIZED", "Sesión administrativa inválida")
				return
			}
			if len(stores) > 0 {
				admin, lookupErr := stores[0].FindAdminByID(request.Context(), identity.ID)
				if lookupErr != nil || !admin.Active || !admin.Role.Valid() || admin.Role != role {
					writeError(response, nethttp.StatusUnauthorized, "UNAUTHORIZED", "Sesión administrativa inválida")
					return
				}
			}
			actor := application.Actor{ID: identity.ID, Role: role}
			next.ServeHTTP(response, request.WithContext(context.WithValue(request.Context(), actorKey{}, actor)))
		})
	}
}

func Actor(ctx context.Context) application.Actor {
	actor, _ := ctx.Value(actorKey{}).(application.Actor)
	return actor
}
