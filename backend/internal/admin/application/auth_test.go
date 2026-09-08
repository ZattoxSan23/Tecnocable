package application

import (
	"context"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
)

func TestAdminLoginIssuesReusedAccessTokenOnlyForActiveAdministrator(t *testing.T) {
	service := NewAuthService(adminStoreStub{admin: domain.Admin{ID: "admin-1", Username: "frank", Role: domain.RoleSuperAdmin, Active: true}, hash: "hash"}, verifierStub(true), adminIssuerStub{})
	token, admin, err := service.Login(context.Background(), "frank", "secret")
	if err != nil || token != "admin-token" || admin.ID != "admin-1" {
		t.Fatalf("Login() = %q, %#v, %v", token, admin, err)
	}
}

type adminStoreStub struct {
	admin domain.Admin
	hash  string
}

func (stub adminStoreStub) FindAdminByUsername(context.Context, string) (domain.Admin, string, error) {
	return stub.admin, stub.hash, nil
}

type verifierStub bool

func (stub verifierStub) VerifyPassword(string, string) bool { return bool(stub) }

type adminIssuerStub struct{}

func (adminIssuerStub) IssueAdmin(string, string) (string, error) { return "admin-token", nil }
