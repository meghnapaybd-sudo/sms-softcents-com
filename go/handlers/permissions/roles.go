package permissions

// Role-level permission sets edited from the admin Roles pages (PHP
// spatie roles + role_has_permissions). Resolution order for a user:
// code default (models/permissions.go) → role_permissions DB set when
// rows exist for the role → per-user user_permissions override.
// Admin/superadmin are locked to every permission and never read the
// DB set, so editing roles cannot lock the panel out.

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/models"
)

const (
	rolesTable           = "roles"
	rolePermissionsTable = "role_permissions"
)

// EnsureRoleTables creates the roles/role_permissions tables if the
// migration has not run yet (same lazy fallback as EnsureTable).
func EnsureRoleTables(ctx context.Context) error {
	if exists, err := schema.HasTable(ctx, rolesTable); err != nil {
		return err
	} else if !exists {
		if err := schema.Create(ctx, rolesTable, func(table *schema.Blueprint) {
			table.ID()
			table.String("name").Unique()
			table.String("label")
			table.Timestamps()
		}); err != nil {
			return err
		}
	}
	if exists, err := schema.HasTable(ctx, rolePermissionsTable); err != nil {
		return err
	} else if !exists {
		return schema.Create(ctx, rolePermissionsTable, func(table *schema.Blueprint) {
			table.ID()
			table.String("role")
			table.String("permission")
			table.Boolean("granted").Default(false)
			table.BigInteger("updated_by").Nullable()
			table.Timestamps()
			table.Unique("role", "permission")
			table.Index("role")
		})
	}
	return nil
}

type rolePermissionRow struct {
	Permission string `db:"permission"`
	Granted    bool   `db:"granted"`
}

// RolePermissions returns the role's effective permission set and
// whether it comes from the DB (customized) or the code default. A
// missing table or no rows for the role means the code default
// applies, never an error.
func RolePermissions(ctx context.Context, role models.Role) ([]models.Permission, bool, error) {
	if models.IsAdminRole(role) {
		return slices.Clone(models.AllPermissions), false, nil
	}
	exists, err := schema.HasTable(ctx, rolePermissionsTable)
	if err != nil {
		return nil, false, err
	}
	if !exists {
		return models.DefaultRolePermissions(role), false, nil
	}
	rows, err := db.Table(rolePermissionsTable).
		WhereEq("role", string(role)).Get[rolePermissionRow](ctx)
	if err != nil {
		return nil, false, err
	}
	if len(rows) == 0 {
		return models.DefaultRolePermissions(role), false, nil
	}
	granted := map[models.Permission]bool{}
	for _, row := range rows {
		granted[models.Permission(row.Permission)] = row.Granted
	}
	perms := make([]models.Permission, 0, len(rows))
	for _, perm := range models.AllPermissions {
		if granted[perm] {
			perms = append(perms, perm)
		}
	}
	return perms, true, nil
}

// SetRolePermissions replaces the role's DB set with exactly granted
// (one row per known permission, granted true/false, so an empty set
// is distinguishable from "no override"). The caller must have
// authorized the actor, rejected admin/superadmin, and validated that
// every granted permission is known.
func SetRolePermissions(ctx context.Context, actorID int64, role models.Role, granted []models.Permission) error {
	if err := EnsureRoleTables(ctx); err != nil {
		return err
	}
	now := time.Now()
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table(rolePermissionsTable).
			WhereEq("role", string(role)).Delete(ctx); err != nil {
			return err
		}
		for _, perm := range models.AllPermissions {
			if err := db.Table(rolePermissionsTable).Insert(ctx, db.Values{
				"role": string(role), "permission": string(perm),
				"granted": slices.Contains(granted, perm), "updated_by": actorID,
				"created_at": now, "updated_at": now,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// ResetRolePermissions deletes the role's DB set; the code default
// applies again (for a custom role that means no permissions).
func ResetRolePermissions(ctx context.Context, role models.Role) error {
	if err := EnsureRoleTables(ctx); err != nil {
		return err
	}
	_, err := db.Table(rolePermissionsTable).WhereEq("role", string(role)).Delete(ctx)
	return err
}

// CustomRoles lists admin-created roles (empty when the table does not
// exist yet).
func CustomRoles(ctx context.Context) ([]models.RoleRecord, error) {
	exists, err := schema.HasTable(ctx, rolesTable)
	if err != nil || !exists {
		return nil, err
	}
	return model.Query[models.RoleRecord]().OrderBy("name").Get(ctx)
}

// RoleExists reports whether role is a built-in role or a custom role
// in the roles table.
func RoleExists(ctx context.Context, role models.Role) (bool, error) {
	if models.IsSystemRole(role) {
		return true, nil
	}
	exists, err := schema.HasTable(ctx, rolesTable)
	if err != nil || !exists {
		return false, err
	}
	return model.Query[models.RoleRecord]().WhereEq("name", string(role)).Exists(ctx)
}

// CreateCustomRole inserts a custom role row. The caller validates the
// name (slug, not a system role, not taken).
func CreateCustomRole(ctx context.Context, name, label string) error {
	if err := EnsureRoleTables(ctx); err != nil {
		return err
	}
	row := models.RoleRecord{Name: name, Label: label}
	return model.Create(ctx, &row)
}

// RenameCustomRole renames a custom role and moves its members and
// permission set with it, so nobody loses their role mid-edit.
func RenameCustomRole(ctx context.Context, oldName, newName, label string) error {
	if err := EnsureRoleTables(ctx); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table(rolesTable).WhereEq("name", oldName).
			Update(ctx, db.Values{"name": newName, "label": label, "updated_at": time.Now()}); err != nil {
			return err
		}
		if _, err := db.Table(rolePermissionsTable).WhereEq("role", oldName).
			Update(ctx, db.Values{"role": newName}); err != nil {
			return err
		}
		_, err := db.Table("users").WhereEq("role", oldName).
			Update(ctx, db.Values{"role": newName})
		return err
	})
}

// UpdateCustomRoleLabel changes only the display label.
func UpdateCustomRoleLabel(ctx context.Context, name, label string) error {
	if err := EnsureRoleTables(ctx); err != nil {
		return err
	}
	_, err := db.Table(rolesTable).WhereEq("name", name).
		Update(ctx, db.Values{"label": label, "updated_at": time.Now()})
	return err
}

// DeleteCustomRole removes a custom role and its permission set. The
// caller must have checked no user still holds the role.
func DeleteCustomRole(ctx context.Context, name string) error {
	if err := EnsureRoleTables(ctx); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table(rolePermissionsTable).WhereEq("role", name).Delete(ctx); err != nil {
			return err
		}
		_, err := db.Table(rolesTable).WhereEq("name", name).Delete(ctx)
		return err
	})
}
