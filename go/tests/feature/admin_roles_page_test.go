package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// Roles & Permissions panel page (PHP admin roles/permissions): admin
// sees the matrix, non-admin roles are denied.
func TestAdminRolesPermissionsPage(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleSuperAdmin
	})
	client.ActingAs(&admin).Get("/admin/roles").AssertOK()

	customer := client.Create(factories.User, func(u *models.User) {
		u.Role = models.RoleCustomer
	})
	client.ActingAs(&customer).Get("/admin/roles").AssertForbidden()
}
