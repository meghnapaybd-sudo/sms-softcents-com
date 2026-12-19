package models

import "slices"

// Permission names follow the live PHP app's spatie/laravel-permission
// naming (`<resource>-<action>`, e.g. `senderips-read`,
// `smsgateways-update`) so migrated route guards read the same as the PHP
// `permission:...` middleware they replace. The map below is the
// seed/default: the admin Roles & Permissions pages can override a
// role's set in the `role_permissions` table (handlers/permissions
// resolves DB rows over this map when they exist), and per-user
// overrides in `user_permissions` still apply on top. Admin/superadmin
// are locked to the full set so the panel can never lock itself out.
type Permission string

const (
	PermDashboardRead Permission = "dashboard-read"

	PermUsersRead   Permission = "users-read"
	PermUsersCreate Permission = "users-create"
	PermUsersUpdate Permission = "users-update"
	PermUsersDelete Permission = "users-delete"

	PermSenderIPsRead   Permission = "senderips-read"
	PermSenderIPsUpdate Permission = "senderips-update"

	PermInboxRead   Permission = "inbox-read"
	PermInboxUpdate Permission = "inbox-update"

	// Payment gateways (PHP `gateways`); SMS gateway records use the
	// PHP `smsgateways-*` names below.
	PermGatewaysRead   Permission = "gateways-read"
	PermGatewaysCreate Permission = "gateways-create"
	PermGatewaysUpdate Permission = "gateways-update"
	PermGatewaysDelete Permission = "gateways-delete"

	PermSmsGatewaysRead   Permission = "smsgateways-read"
	PermSmsGatewaysCreate Permission = "smsgateways-create"
	PermSmsGatewaysUpdate Permission = "smsgateways-update"
	PermSmsGatewaysDelete Permission = "smsgateways-delete"

	PermPlansRead   Permission = "plans-read"
	PermPlansCreate Permission = "plans-create"
	PermPlansUpdate Permission = "plans-update"
	PermPlansDelete Permission = "plans-delete"

	PermCurrenciesRead   Permission = "currencies-read"
	PermCurrenciesCreate Permission = "currencies-create"
	PermCurrenciesUpdate Permission = "currencies-update"
	PermCurrenciesDelete Permission = "currencies-delete"

	// PHP module name is `gateways-types` (routes + PermissionSeeder).
	PermGatewayTypesRead   Permission = "gateways-types-read"
	PermGatewayTypesCreate Permission = "gateways-types-create"
	PermGatewayTypesUpdate Permission = "gateways-types-update"
	PermGatewayTypesDelete Permission = "gateways-types-delete"

	PermNewslettersRead   Permission = "newsletters-read"
	PermNewslettersDelete Permission = "newsletters-delete"

	PermCampaignsRead   Permission = "campaigns-read"
	PermCampaignsCreate Permission = "campaigns-create"
	PermCampaignsUpdate Permission = "campaigns-update"
	PermCampaignsDelete Permission = "campaigns-delete"

	// Blog comments + contact-message inbox ride the PHP blogs module.
	PermBlogsRead   Permission = "blogs-read"
	PermBlogsCreate Permission = "blogs-create"
	PermBlogsUpdate Permission = "blogs-update"
	PermBlogsDelete Permission = "blogs-delete"

	PermReportsRead Permission = "reports-read"

	PermSettingsRead      Permission = "settings-read"
	PermSettingsUpdate    Permission = "settings-update"
	PermSmsSettingsRead   Permission = "sms-settings-read"
	PermSmsSettingsUpdate Permission = "sms-settings-update"

	PermQueueMonitorRead Permission = "queue-monitor-read"
	PermCronJobsRead     Permission = "cron-jobs-read"

	PermRolesRead   Permission = "roles-read"
	PermRolesCreate Permission = "roles-create"
	PermRolesUpdate Permission = "roles-update"
	PermRolesDelete Permission = "roles-delete"

	PermPermissionsRead   Permission = "permissions-read"
	PermPermissionsCreate Permission = "permissions-create"

	// Admin Sender IDs (PHP admin/senderids) and the Website Settings
	// content modules (PHP admin/blogs|faqs|services|testimonials;
	// services/testimonials names are the PHP seeder's).
	PermSenderIDsRead   Permission = "senderids-read"
	PermSenderIDsCreate Permission = "senderids-create"
	PermSenderIDsUpdate Permission = "senderids-update"
	PermSenderIDsDelete Permission = "senderids-delete"

	PermFaqsRead   Permission = "faqs-read"
	PermFaqsCreate Permission = "faqs-create"
	PermFaqsUpdate Permission = "faqs-update"
	PermFaqsDelete Permission = "faqs-delete"

	PermServicesRead   Permission = "services-read"
	PermServicesCreate Permission = "services-create"
	PermServicesUpdate Permission = "services-update"
	PermServicesDelete Permission = "services-delete"

	PermTestimonialsRead   Permission = "testimonials-read"
	PermTestimonialsCreate Permission = "testimonials-create"
	PermTestimonialsUpdate Permission = "testimonials-update"
	PermTestimonialsDelete Permission = "testimonials-delete"
)

// AllPermissions is every permission the app knows about. Admin and
// superadmin hold all of them.
var AllPermissions = []Permission{
	PermDashboardRead,
	PermUsersRead, PermUsersCreate, PermUsersUpdate, PermUsersDelete,
	PermSenderIPsRead, PermSenderIPsUpdate,
	PermInboxRead, PermInboxUpdate,
	PermGatewaysRead, PermGatewaysCreate, PermGatewaysUpdate, PermGatewaysDelete,
	PermSmsGatewaysRead, PermSmsGatewaysCreate, PermSmsGatewaysUpdate, PermSmsGatewaysDelete,
	PermPlansRead, PermPlansCreate, PermPlansUpdate, PermPlansDelete,
	PermCurrenciesRead, PermCurrenciesCreate, PermCurrenciesUpdate, PermCurrenciesDelete,
	PermGatewayTypesRead, PermGatewayTypesCreate, PermGatewayTypesUpdate, PermGatewayTypesDelete,
	PermNewslettersRead, PermNewslettersDelete,
	PermCampaignsRead, PermCampaignsCreate, PermCampaignsUpdate, PermCampaignsDelete,
	PermBlogsRead, PermBlogsCreate, PermBlogsUpdate, PermBlogsDelete,
	PermReportsRead,
	PermSettingsRead, PermSettingsUpdate, PermSmsSettingsRead, PermSmsSettingsUpdate,
	PermQueueMonitorRead, PermCronJobsRead,
	PermRolesRead, PermRolesCreate, PermRolesUpdate, PermRolesDelete,
	PermPermissionsRead, PermPermissionsCreate,
	PermSenderIDsRead, PermSenderIDsCreate, PermSenderIDsUpdate, PermSenderIDsDelete,
	PermFaqsRead, PermFaqsCreate, PermFaqsUpdate, PermFaqsDelete,
	PermServicesRead, PermServicesCreate, PermServicesUpdate, PermServicesDelete,
	PermTestimonialsRead, PermTestimonialsCreate, PermTestimonialsUpdate, PermTestimonialsDelete,
}

// rolePermissions is the role → permission map for non-admin roles.
// Admin/superadmin are not listed: they hold every permission (the PHP
// seeders grant the admin roles the full spatie set). A permission check
// is never sufficient on its own for admin-panel routes — those also
// require IsAdmin, because e.g. an SP legitimately holds users-read for
// its own downline but must not list every platform user.
var rolePermissions = map[Role][]Permission{
	RoleSP: {
		PermDashboardRead,
		PermUsersRead, PermUsersCreate, PermUsersUpdate,
		PermSenderIPsRead, PermSenderIPsUpdate,
		PermInboxRead, PermInboxUpdate,
		PermGatewaysRead, PermGatewaysCreate, PermGatewaysUpdate, PermGatewaysDelete,
		PermPlansRead,
		PermReportsRead,
		PermQueueMonitorRead,
	},
	RoleSSP: {
		PermDashboardRead,
		PermUsersRead, PermUsersCreate, PermUsersUpdate,
		PermSenderIPsRead, PermSenderIPsUpdate,
		PermInboxRead, PermInboxUpdate,
		PermGatewaysRead, PermGatewaysCreate, PermGatewaysUpdate, PermGatewaysDelete,
		PermPlansRead,
		PermReportsRead,
		PermQueueMonitorRead,
	},
	RoleCustomer: {
		PermDashboardRead,
		PermSenderIPsRead, PermSenderIPsUpdate,
		PermInboxRead, PermInboxUpdate,
		PermGatewaysRead,
		PermPlansRead,
		PermReportsRead,
	},
}

// SystemRoles are the built-in roles (users.role values the code knows
// about). Admins may add custom roles (roles table); those hold only
// what role_permissions grants them.
var SystemRoles = []Role{RoleSuperAdmin, RoleAdmin, RoleSP, RoleSSP, RoleCustomer}

// IsSystemRole reports whether role is one of the built-in roles.
func IsSystemRole(role Role) bool { return slices.Contains(SystemRoles, role) }

// IsAdminRole reports whether role is admin/superadmin (locked to the
// full permission set; see the package note above).
func IsAdminRole(role Role) bool { return role == RoleAdmin || role == RoleSuperAdmin }

// RoleLabel is the panel display name for a role (PHP sidebar wording).
func RoleLabel(role Role) string {
	switch role {
	case RoleSuperAdmin:
		return "Super Admin"
	case RoleAdmin:
		return "Admin / Staff"
	case RoleSP:
		return "Reseller (SP)"
	case RoleSSP:
		return "Sub Reseller (SSP)"
	case RoleCustomer:
		return "Customer / User"
	default:
		return string(role)
	}
}

// DefaultRolePermissions is the code seed/default set for a role, before
// any role_permissions DB override. Admin/superadmin default to (and are
// locked to) every permission; an unknown/custom role defaults to none.
func DefaultRolePermissions(role Role) []Permission {
	if IsAdminRole(role) {
		return slices.Clone(AllPermissions)
	}
	return slices.Clone(rolePermissions[role])
}

// Permissions returns the code-default permissions the user's role
// holds. For the DB-aware effective set (role override + per-user
// override) use handlers/permissions.Effective.
func (u *User) Permissions() []Permission {
	if u == nil {
		return nil
	}
	return DefaultRolePermissions(u.Role)
}

// Can reports whether the user's role holds perm by code default
// (spatie `can()` parity). DB role overrides and per-user overrides are
// resolved by handlers/permissions.CanEffective, which the route
// middleware uses.
// Unknown permissions are denied for non-admin roles and allowed for
// admin/superadmin, matching the PHP full-grant seeding.
func (u *User) Can(perm Permission) bool {
	if u == nil || perm == "" {
		return false
	}
	if u.IsAdmin() {
		return true
	}
	return slices.Contains(rolePermissions[u.Role], perm)
}

// CanAny reports whether the user holds at least one of perms (spatie
// `permission:a|b` middleware parity).
func (u *User) CanAny(perms ...Permission) bool {
	for _, perm := range perms {
		if u.Can(perm) {
			return true
		}
	}
	return false
}
