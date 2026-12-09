package domain

type Role string

const (
	RoleSuperAdmin     Role = "SUPER_ADMIN"
	RoleContentManager Role = "CONTENT_MANAGER"
	RoleSupport        Role = "SUPPORT"
)

type Permission string

const (
	PermissionManageAdministrators   Permission = "MANAGE_ADMINISTRATORS"
	PermissionManageCatalog          Permission = "MANAGE_CATALOG"
	PermissionReadCustomers          Permission = "READ_CUSTOMERS"
	PermissionManageConfiguration    Permission = "MANAGE_CONFIGURATION"
	PermissionManageProfileTemplates Permission = "MANAGE_PROFILE_TEMPLATES"
	PermissionClassifyAdultContent   Permission = "CLASSIFY_ADULT_CONTENT"
)

func (role Role) Allows(permission Permission) bool {
	switch role {
	case RoleSuperAdmin:
		return true
	case RoleContentManager:
		return permission == PermissionManageCatalog
	case RoleSupport:
		return permission == PermissionReadCustomers
	default:
		return false
	}
}

func (role Role) Valid() bool {
	return role == RoleSuperAdmin || role == RoleContentManager || role == RoleSupport
}

type Admin struct {
	ID       string
	Username string
	Role     Role
	Active   bool
}
