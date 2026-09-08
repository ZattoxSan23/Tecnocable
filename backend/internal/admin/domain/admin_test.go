package domain

import "testing"

func TestRolePermissionsKeepSupportReadOnlyAndManagersAwayFromAdministrators(t *testing.T) {
	tests := []struct {
		role       Role
		permission Permission
		allowed    bool
	}{
		{RoleSuperAdmin, PermissionManageAdministrators, true},
		{RoleContentManager, PermissionManageCatalog, true},
		{RoleContentManager, PermissionManageAdministrators, false},
		{RoleSupport, PermissionReadCustomers, true},
		{RoleSupport, PermissionManageCatalog, false},
	}

	for _, test := range tests {
		if got := test.role.Allows(test.permission); got != test.allowed {
			t.Errorf("%s allows %s = %v, want %v", test.role, test.permission, got, test.allowed)
		}
	}
}
