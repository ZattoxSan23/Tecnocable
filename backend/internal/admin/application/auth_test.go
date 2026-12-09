package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"tecnocable-go/backend/internal/admin/domain"
)

func TestAdminLoginIssuesReusedAccessTokenOnlyForActiveAdministrator(t *testing.T) {
	service := NewAuthService(adminStoreStub{admin: domain.Admin{ID: "admin-1", Username: "frank", Role: domain.RoleSuperAdmin, Active: true}, hash: "hash"}, verifierStub(true), adminIssuerStub{})
	session, admin, err := service.Login(context.Background(), "frank", "secret")
	if err != nil || session.AccessToken != "admin-token" || session.RefreshToken != "admin-refresh" || admin.ID != "admin-1" {
		t.Fatalf("Login() = %#v, %#v, %v", session, admin, err)
	}
}

func TestAdminRefreshUsesCurrentRoleAndRejectsInactiveAdministrator(t *testing.T) {
	store := adminStoreStub{admin: domain.Admin{ID: "admin-1", Username: "frank", Role: domain.RoleContentManager, Active: true}, hash: "hash"}
	service := NewAuthService(store, verifierStub(true), adminIssuerStub{})
	session, admin, err := service.Refresh(context.Background(), "valid-refresh")
	if err != nil || session.AccessToken != "admin-token" || admin.Role != domain.RoleContentManager {
		t.Fatalf("Refresh() = %#v, %#v, %v", session, admin, err)
	}
	store.admin.Active = false
	service = NewAuthService(store, verifierStub(true), adminIssuerStub{})
	if _, _, err := service.Refresh(context.Background(), "valid-refresh"); !errors.Is(err, ErrInvalidAdminSession) {
		t.Fatalf("inactive Refresh() error = %v", err)
	}
}

type adminStoreStub struct {
	admin domain.Admin
	hash  string
}

func (stub adminStoreStub) FindAdminByUsername(context.Context, string) (domain.Admin, string, error) {
	return stub.admin, stub.hash, nil
}
func (stub adminStoreStub) FindAdminByID(context.Context, string) (domain.Admin, error) {
	return stub.admin, nil
}

type verifierStub bool

func (stub verifierStub) VerifyPassword(string, string) bool { return bool(stub) }

type adminIssuerStub struct{}

func (adminIssuerStub) IssueAdmin(string, string) (string, error) { return "admin-token", nil }
func (adminIssuerStub) IssueAdminRefresh(string) (string, time.Time, error) {
	return "admin-refresh", time.Now().Add(time.Hour), nil
}
func (adminIssuerStub) VerifyAdminRefresh(token string) (string, error) {
	if token != "valid-refresh" {
		return "", ErrInvalidAdminSession
	}
	return "admin-1", nil
}
