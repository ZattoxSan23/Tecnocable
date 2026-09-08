package application

import (
	"context"
	"errors"
	"strings"

	"tecnocable-go/backend/internal/admin/domain"
)

type ManagementStore interface {
	ListAdmins(context.Context) ([]domain.Admin, error)
	CreateAdmin(context.Context, string, string, domain.Role) (domain.Admin, error)
	UpdateAdmin(context.Context, string, *domain.Role, *bool) (domain.Admin, error)
	WriteAudit(context.Context, AuditEntry) error
}

type PasswordHasher interface{ HashPassword(string) (string, error) }
type ManagementService struct {
	store     ManagementStore
	passwords PasswordHasher
}
type CreateAdminCommand struct {
	Username string      `json:"username"`
	Password string      `json:"password"`
	Role     domain.Role `json:"role"`
}
type UpdateAdminCommand struct {
	Role   *domain.Role `json:"role"`
	Active *bool        `json:"active"`
}

func NewManagementService(store ManagementStore, passwords PasswordHasher) ManagementService {
	return ManagementService{store: store, passwords: passwords}
}
func (service ManagementService) ListAdmins(ctx context.Context, actor Actor) ([]domain.Admin, error) {
	if !actor.Role.Allows(domain.PermissionManageAdministrators) {
		return nil, ErrForbidden
	}
	return service.store.ListAdmins(ctx)
}
func (service ManagementService) CreateAdmin(ctx context.Context, actor Actor, command CreateAdminCommand) (domain.Admin, error) {
	if !actor.Role.Allows(domain.PermissionManageAdministrators) {
		return domain.Admin{}, ErrForbidden
	}
	command.Username = strings.TrimSpace(command.Username)
	if command.Username == "" || len(command.Password) < 8 || !command.Role.Valid() {
		return domain.Admin{}, errors.New("invalid administrator data")
	}
	hash, err := service.passwords.HashPassword(command.Password)
	if err != nil {
		return domain.Admin{}, err
	}
	item, err := service.store.CreateAdmin(ctx, command.Username, hash, command.Role)
	if err != nil {
		return domain.Admin{}, err
	}
	err = service.store.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "ADMIN_CREATED", EntityType: "ADMIN", EntityID: item.ID, Metadata: map[string]any{"role": item.Role}, RequestID: actor.RequestID})
	return item, err
}
func (service ManagementService) UpdateAdmin(ctx context.Context, actor Actor, id string, command UpdateAdminCommand) (domain.Admin, error) {
	if !actor.Role.Allows(domain.PermissionManageAdministrators) {
		return domain.Admin{}, ErrForbidden
	}
	if command.Role != nil && !command.Role.Valid() {
		return domain.Admin{}, errors.New("invalid administrator role")
	}
	if id == actor.ID && command.Active != nil && !*command.Active {
		return domain.Admin{}, errors.New("administrator cannot disable own account")
	}
	item, err := service.store.UpdateAdmin(ctx, id, command.Role, command.Active)
	if err != nil {
		return domain.Admin{}, err
	}
	err = service.store.WriteAudit(ctx, AuditEntry{AdminID: actor.ID, Action: "ADMIN_UPDATED", EntityType: "ADMIN", EntityID: item.ID, Metadata: map[string]any{"role": item.Role, "active": item.Active}, RequestID: actor.RequestID})
	return item, err
}
