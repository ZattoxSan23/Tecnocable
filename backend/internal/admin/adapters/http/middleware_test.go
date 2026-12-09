package http

import (
	"context"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
	authtoken "tecnocable-go/backend/internal/auth/adapters/token"
)

type adminVerifierStub struct{ identity authtoken.AccessIdentity }

func (stub adminVerifierStub) VerifyAdmin(string) (authtoken.AccessIdentity, error) {
	return stub.identity, nil
}

type adminStoreStub struct{ admin domain.Admin }

func (stub adminStoreStub) FindAdminByID(context.Context, string) (domain.Admin, error) {
	return stub.admin, nil
}

func TestRequireAdminChecksCurrentAccountAndRole(t *testing.T) {
	for _, test := range []struct {
		name string
		admin domain.Admin
		want int
	}{
		{"active", domain.Admin{ID: "a", Role: domain.RoleSuperAdmin, Active: true}, nethttp.StatusNoContent},
		{"disabled", domain.Admin{ID: "a", Role: domain.RoleSuperAdmin, Active: false}, nethttp.StatusUnauthorized},
		{"role changed", domain.Admin{ID: "a", Role: domain.RoleSupport, Active: true}, nethttp.StatusUnauthorized},
	} {
		t.Run(test.name, func(t *testing.T) {
			handler := RequireAdmin(adminVerifierStub{authtoken.AccessIdentity{ID: "a", Role: string(domain.RoleSuperAdmin)}}, adminStoreStub{test.admin})(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, _ *nethttp.Request) {
				w.WriteHeader(nethttp.StatusNoContent)
			}))
			request := httptest.NewRequest(nethttp.MethodGet, "/v1/admin/movies", nil)
			request.Header.Set("Authorization", "Bearer token")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.want {
				t.Fatalf("status=%d want=%d", response.Code, test.want)
			}
		})
	}
}
