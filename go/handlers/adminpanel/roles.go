package adminpanel

// Roles & Permissions pages (PHP admin/roles + admin/permissions).
// Role permission sets are editable with checkboxes and take effect
// immediately: saving writes role_permissions rows that override the
// code defaults in models/permissions.go (handlers/permissions
// resolves DB set → per-user override). Admin/superadmin are locked
// to every permission — editing them is refused with the reason, so
// the panel can never lock itself out. Custom roles can be created,
// renamed and deleted (delete only while nobody holds the role).

import (
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/permissions"
	"app/models"
)

const adminRoleLockReason = "Admin/Superadmin have all permissions and this cannot be changed — " +
	"otherwise you risk locking yourself out of the admin panel. " +
	"To reduce someone's permissions, change their role to SP/SSP/Customer or a custom role, " +
	"or revoke per-user permissions from the user's Edit page."

// roleInfo is one row of the Roles list / edit form.
type roleInfo struct {
	Name        string   `json:"name"`
	Role        string   `json:"role"` // alias of Name (older JSON shape)
	Label       string   `json:"label"`
	Custom      bool     `json:"custom"`
	Locked      bool     `json:"locked"`
	Customized  bool     `json:"customized"` // DB set overrides code default
	UsersCount  int64    `json:"users_count"`
	Permissions []string `json:"permissions"`
	Count       int      `json:"count"`
}

func loadRoleInfo(r *web.Request, name, label string, custom bool) (roleInfo, error) {
	role := models.Role(name)
	perms, customized, err := permissions.RolePermissions(r, role)
	if err != nil {
		return roleInfo{}, err
	}
	users, err := model.Query[models.User]().WhereEq("role", name).Count(r)
	if err != nil {
		return roleInfo{}, err
	}
	names := make([]string, 0, len(perms))
	for _, perm := range perms {
		names = append(names, string(perm))
	}
	sort.Strings(names)
	return roleInfo{
		Name: name, Role: name, Label: label, Custom: custom,
		Locked: models.IsAdminRole(role), Customized: customized,
		UsersCount: int64(users), Permissions: names, Count: len(names),
	}, nil
}

// allRoleInfos lists built-in roles then custom roles.
func allRoleInfos(r *web.Request) ([]roleInfo, error) {
	infos := make([]roleInfo, 0, len(models.SystemRoles))
	for _, role := range models.SystemRoles {
		info, err := loadRoleInfo(r, string(role), models.RoleLabel(role), false)
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	custom, err := permissions.CustomRoles(r)
	if err != nil {
		return nil, err
	}
	for _, role := range custom {
		info, err := loadRoleInfo(r, role.Name, role.Label, true)
		if err != nil {
			return nil, err
		}
		infos = append(infos, info)
	}
	return infos, nil
}

// permissionGroups groups permission names by module for the checkbox
// grid (PHP RoleController create/edit grouping).
func permissionGroups() []map[string]any {
	groups := map[string][]string{}
	order := []string{}
	for _, perm := range models.AllPermissions {
		name := string(perm)
		module := name
		for _, suffix := range []string{"-create", "-read", "-update", "-delete"} {
			module = strings.TrimSuffix(module, suffix)
		}
		if _, ok := groups[module]; !ok {
			order = append(order, module)
		}
		groups[module] = append(groups[module], name)
	}
	out := make([]map[string]any, 0, len(order))
	for _, module := range order {
		out = append(out, map[string]any{
			"module": module, "permissions": groups[module],
		})
	}
	return out
}

// RolesPermissions is the Roles list page (existing /admin/roles
// route): every role with user count, permission count, whether the
// set is customized in DB, and Edit/Create actions.
func RolesPermissions(r *web.Request) *web.Response {
	infos, err := allRoleInfos(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "roles": infos})
	}
	return inertia.Render("AdminRoles", inertia.Props{
		"roles": infos, "lock_reason": adminRoleLockReason,
	})
}

// RoleCreatePage is Add New Role: name + permission checkboxes.
func RoleCreatePage(r *web.Request) *web.Response {
	return inertia.Render("AdminRoleCreate", inertia.Props{
		"groups": permissionGroups(), "all_permissions": models.AllPermissions,
	})
}

// RoleEditPage edits one role's permission checkboxes. Locked
// admin/superadmin roles render read-only with the reason.
func RoleEditPage(r *web.Request) *web.Response {
	name := r.PathValue("role")
	info, fail := findRoleInfo(r, name)
	if fail != nil {
		return fail
	}
	return inertia.Render("AdminRoleEdit", inertia.Props{
		"role": info, "groups": permissionGroups(),
		"all_permissions": models.AllPermissions,
		"lock_reason":     adminRoleLockReason,
	})
}

func findRoleInfo(r *web.Request, name string) (roleInfo, *web.Response) {
	role := models.Role(name)
	if models.IsSystemRole(role) {
		info, err := loadRoleInfo(r, name, models.RoleLabel(role), false)
		if err != nil {
			return info, web.Fail(err)
		}
		return info, nil
	}
	custom, err := permissions.CustomRoles(r)
	if err != nil {
		return roleInfo{}, web.Fail(err)
	}
	for _, row := range custom {
		if row.Name == name {
			info, err := loadRoleInfo(r, row.Name, row.Label, true)
			if err != nil {
				return info, web.Fail(err)
			}
			return info, nil
		}
	}
	return roleInfo{}, web.Abort(http.StatusNotFound)
}

type roleForm struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Permissions []string `json:"permissions"`
}

func (f *roleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(50)),
		rule.Field(&f.Label, rule.Max(100)),
	)
}

var roleNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,30}$`)

// validateRolePermissions converts submitted names to known
// permissions, rejecting unknown ones instead of silently dropping.
func validateRolePermissions(names []string) ([]models.Permission, *web.Response) {
	perms := make([]models.Permission, 0, len(names))
	for _, name := range names {
		perm := models.Permission(strings.TrimSpace(name))
		if perm == "" {
			continue
		}
		if !permissions.Known(perm) {
			return nil, web.Back().WithError("permissions", "Unknown permission: "+name)
		}
		if !slices.Contains(perms, perm) {
			perms = append(perms, perm)
		}
	}
	return perms, nil
}

// RoleStore creates a custom role with its permission set.
func RoleStore(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[roleForm]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.ToLower(strings.TrimSpace(form.Name))
	if !roleNamePattern.MatchString(name) {
		return web.Back().WithError("name",
			"Role name must start with a lowercase letter and contain only a-z, 0-9, - and _ (2-31 characters).")
	}
	if models.IsSystemRole(models.Role(name)) || name == "user" {
		return web.Back().WithError("name", "A built-in role with this name already exists.")
	}
	exists, err := permissions.RoleExists(r, models.Role(name))
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Back().WithError("name", "A role with this name already exists.")
	}
	perms, fail := validateRolePermissions(form.Permissions)
	if fail != nil {
		return fail
	}
	label := strings.TrimSpace(form.Label)
	if label == "" {
		label = name
	}
	if err := permissions.CreateCustomRole(r, name, label); err != nil {
		return web.Fail(err)
	}
	if err := permissions.SetRolePermissions(r, actor.ID, models.Role(name), perms); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "role": name}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "toast", "Role created: "+label)
	return web.Redirect("/admin/roles")
}

// RoleUpdate saves the checkbox set (and rename/label for custom
// roles). Admin/superadmin are refused with the lock reason.
func RoleUpdate(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	name := r.PathValue("role")
	info, fail := findRoleInfo(r, name)
	if fail != nil {
		return fail
	}
	if info.Locked {
		return web.Back().WithError("permissions", adminRoleLockReason)
	}
	form, err := r.Validate[roleForm]()
	if err != nil {
		return web.Fail(err)
	}
	perms, fail := validateRolePermissions(form.Permissions)
	if fail != nil {
		return fail
	}
	newName := name
	if info.Custom {
		label := strings.TrimSpace(form.Label)
		if label == "" {
			label = info.Label
		}
		if candidate := strings.ToLower(strings.TrimSpace(form.Name)); candidate != "" && candidate != name {
			if !roleNamePattern.MatchString(candidate) {
				return web.Back().WithError("name",
					"Role name must start with a lowercase letter and contain only a-z, 0-9, - and _ (2-31 characters).")
			}
			if models.IsSystemRole(models.Role(candidate)) || candidate == "user" {
				return web.Back().WithError("name", "A built-in role with this name already exists.")
			}
			exists, err := permissions.RoleExists(r, models.Role(candidate))
			if err != nil {
				return web.Fail(err)
			}
			if exists {
				return web.Back().WithError("name", "A role with this name already exists.")
			}
			if err := permissions.RenameCustomRole(r, name, candidate, label); err != nil {
				return web.Fail(err)
			}
			newName = candidate
		} else if label != info.Label {
			if err := permissions.UpdateCustomRoleLabel(r, name, label); err != nil {
				return web.Fail(err)
			}
		}
	}
	if err := permissions.SetRolePermissions(r, actor.ID, models.Role(newName), perms); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "role": newName, "permissions": perms,
		})
	}
	inertia.Flash(r, "toast", "Role permissions updated: "+info.Label)
	return web.Redirect("/admin/roles")
}

// RoleReset removes the DB set so the code default applies again.
func RoleReset(r *web.Request) *web.Response {
	name := r.PathValue("role")
	info, fail := findRoleInfo(r, name)
	if fail != nil {
		return fail
	}
	if info.Locked {
		return web.Back().WithError("permissions", adminRoleLockReason)
	}
	if err := permissions.ResetRolePermissions(r, models.Role(name)); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "role": name})
	}
	inertia.Flash(r, "toast", "Role permissions reset to default: "+info.Label)
	return web.Redirect("/admin/roles")
}

// RoleDestroy deletes a custom role nobody holds. Built-in roles
// cannot be deleted.
func RoleDestroy(r *web.Request) *web.Response {
	name := r.PathValue("role")
	info, fail := findRoleInfo(r, name)
	if fail != nil {
		return fail
	}
	if !info.Custom {
		return web.Back().WithError("role", "A built-in role cannot be deleted.")
	}
	if info.UsersCount > 0 {
		return web.Back().WithError("role",
			"This role has users — change their role first, then delete it.")
	}
	if err := permissions.DeleteCustomRole(r, name); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "role": name})
	}
	inertia.Flash(r, "toast", "Role deleted: "+info.Label)
	return web.Back()
}

// PermissionsIndex is the Permissions list page (PHP
// admin/permissions): every permission with the roles holding it,
// plus the assign-role-to-user form.
func PermissionsIndex(r *web.Request) *web.Response {
	infos, err := allRoleInfos(r)
	if err != nil {
		return web.Fail(err)
	}
	rows := make([]map[string]any, 0, len(models.AllPermissions))
	for _, perm := range models.AllPermissions {
		holders := []string{}
		for _, info := range infos {
			if slices.Contains(info.Permissions, string(perm)) {
				holders = append(holders, info.Label)
			}
		}
		rows = append(rows, map[string]any{
			"permission": string(perm), "roles": holders,
		})
	}
	users, err := model.Query[models.User]().
		Where("role", "!=", "superadmin").OrderBy("name").Limit(500).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := roleOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "permissions": rows})
	}
	return inertia.Render("AdminPermissions", inertia.Props{
		"permissions": rows, "groups": permissionGroups(),
		"users": users, "roles": roles,
		"actor_is_superadmin": models.CurrentUser(r).IsSuperAdmin(),
	})
}

type assignRoleForm struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
}

func (f *assignRoleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required),
		rule.Field(&f.Role, rule.Required, rule.Max(50)),
	)
}

// PermissionAssignRole is PHP permissions/store: assign a role to a
// user. Same guards as user edit — only a superadmin assigns
// admin/superadmin, nobody changes their own role, plain admins
// cannot touch admin accounts.
func PermissionAssignRole(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	form, err := r.Validate[assignRoleForm]()
	if err != nil {
		return web.Fail(err)
	}
	target, err := model.Find[models.User](r, form.UserID)
	if err != nil {
		return web.Back().WithError("user_id", "User not found.")
	}
	if !canManage(actor, &target) {
		return web.Abort(http.StatusForbidden)
	}
	if target.ID == actor.ID {
		return web.Back().WithError("role", "You cannot change your own role.")
	}
	role := models.Role(strings.TrimSpace(form.Role))
	exists, err := permissions.RoleExists(r, role)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.Back().WithError("role", "Select a valid role.")
	}
	if models.IsAdminRole(role) && !actor.IsSuperAdmin() {
		return web.Back().WithError("role",
			"Only a superadmin can assign the Admin/Superadmin role.")
	}
	target.Role = role
	if err := model.Save(r, &target); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "user_id": target.ID, "role": string(role),
		})
	}
	inertia.Flash(r, "toast", "Role assigned: "+target.Email+" → "+string(role))
	return web.Back()
}
