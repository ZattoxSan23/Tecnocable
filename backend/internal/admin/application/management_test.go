package application

import (
	"context"
	"errors"
	"testing"

	"tecnocable-go/backend/internal/admin/domain"
)

func TestSuperAdminCreatesAdministratorWithHashedPassword(t *testing.T) {
	store := &managementStoreSpy{}
	service := NewManagementService(store, passwordHasherStub{})
	admin, err := service.CreateAdmin(context.Background(), Actor{ID: "root", Role: domain.RoleSuperAdmin}, CreateAdminCommand{Username: "editor", Password: "strong-pass", Role: domain.RoleContentManager})
	if err != nil || admin.Username != "editor" || store.hash != "hashed:strong-pass" || len(store.audits) != 1 {
		t.Fatalf("CreateAdmin() = %#v, %v hash=%q audits=%d", admin, err, store.hash, len(store.audits))
	}
}

func TestContentManagerCannotCreateAdministrator(t *testing.T) {
	service := NewManagementService(&managementStoreSpy{}, passwordHasherStub{})
	_, err := service.CreateAdmin(context.Background(), Actor{Role: domain.RoleContentManager}, CreateAdminCommand{Username: "x", Password: "strong-pass", Role: domain.RoleSupport})
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("CreateAdmin() error = %v", err)
	}
}

type passwordHasherStub struct{}

func (passwordHasherStub) HashPassword(raw string) (string, error) { return "hashed:" + raw, nil }

type managementStoreSpy struct {
	hash   string
	audits []AuditEntry
	admins []domain.Admin
}

func (store *managementStoreSpy) ListAdmins(context.Context) ([]domain.Admin, error) {
	return store.admins, nil
}
func (store *managementStoreSpy) CreateAdmin(_ context.Context, username, hash string, role domain.Role) (domain.Admin, error) {
	store.hash = hash
	item := domain.Admin{ID: "admin-2", Username: username, Role: role, Active: true}
	store.admins = append(store.admins, item)
	return item, nil
}
func (store *managementStoreSpy) UpdateAdmin(_ context.Context, id string, role *domain.Role, active *bool) (domain.Admin, error) {
	item := domain.Admin{ID: id, Username: "editor", Role: domain.RoleContentManager, Active: true}
	if role != nil {
		item.Role = *role
	}
	if active != nil {
		item.Active = *active
	}
	return item, nil
}
func (store *managementStoreSpy) WriteAudit(_ context.Context, audit AuditEntry) error {
	store.audits = append(store.audits, audit)
	return nil
}
