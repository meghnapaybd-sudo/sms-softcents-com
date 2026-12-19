// Package permissions provides spatie-style `permission:...` route
// middleware. A user's effective set resolves in three layers: the
// code default role map in models/permissions.go, the admin-edited
// role set in `role_permissions` when rows exist for the role (see
// roles.go; custom roles live in `roles`), and per-user overrides in
// `user_permissions` — one row per (user, permission) that differs
// from the role set, with `granted_by` + timestamps as the audit
// trail. Removing an override row restores the role behaviour, so
// empty tables mean pure code-default role checks. Admin/superadmin
// always hold everything and ignore both DB layers.
//
// Migrations 2026_12_18_190019/190070 create the tables; the Ensure*
// helpers remain as lazy fallbacks and every read path treats a
// missing table as "no DB set", so the app is safe either way.
package permissions

import (
	"context"
	"net/http"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
	"go.laravel.com/web"

	"app/models"
)

const overridesTable = "user_permissions"

// Override is one per-user permission row that differs from the role
// default. Granted=true adds the permission, Granted=false revokes it.
type Override struct {
	ID         int64      `db:"id" json:"id"`
	UserID     int64      `db:"user_id" json:"user_id"`
	Permission string     `db:"permission" json:"permission"`
	Granted    bool       `db:"granted" json:"granted"`
	GrantedBy  *int64     `db:"granted_by" json:"granted_by"`
	CreatedAt  *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt  *time.Time `db:"updated_at" json:"updated_at"`
}

// EnsureTable creates the overrides table if it does not exist yet
// (see the package note about the missing migration).
func EnsureTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, overridesTable)
	if err != nil || exists {
		return err
	}
	return schema.Create(ctx, overridesTable, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("permission")
		table.Boolean("granted").Default(true)
		table.BigInteger("granted_by").Nullable()
		table.Timestamps()
		table.Unique("user_id", "permission")
		table.Index("user_id")
	})
}

// Overrides returns the user's override rows keyed by permission. A
// missing table (migration not run / UI never used) means no
// overrides, never an error — role defaults apply.
func Overrides(ctx context.Context, userID int64) (map[models.Permission]Override, error) {
	exists, err := schema.HasTable(ctx, overridesTable)
	if err != nil {
		return nil, err
	}
	overrides := map[models.Permission]Override{}
	if !exists {
		return overrides, nil
	}
	rows, err := db.Table(overridesTable).WhereEq("user_id", userID).Get[Override](ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		overrides[models.Permission(row.Permission)] = row
	}
	return overrides, nil
}

// Effective returns the permissions the user actually holds: the
// role set (DB override over code default) with per-user grants added
// and revokes removed, in AllPermissions order. Admin/superadmin
// always hold everything — DB sets never apply to them.
func Effective(ctx context.Context, user *models.User) ([]models.Permission, error) {
	if user == nil {
		return nil, nil
	}
	if user.IsAdmin() {
		return slices.Clone(models.AllPermissions), nil
	}
	overrides, err := Overrides(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	role, _, err := RolePermissions(ctx, user.Role)
	if err != nil {
		return nil, err
	}
	effective := make([]models.Permission, 0, len(models.AllPermissions))
	for _, perm := range models.AllPermissions {
		held := slices.Contains(role, perm)
		if override, ok := overrides[perm]; ok {
			held = override.Granted
		}
		if held {
			effective = append(effective, perm)
		}
	}
	return effective, nil
}

// CanEffective reports whether the user effectively holds at least one
// of perms (role set + per-user overrides). Unknown permission names
// are ignored for non-admins; admins hold everything.
func CanEffective(ctx context.Context, user *models.User, perms ...models.Permission) (bool, error) {
	if user == nil {
		return false, nil
	}
	if user.IsAdmin() {
		return len(perms) > 0, nil
	}
	overrides, err := Overrides(ctx, user.ID)
	if err != nil {
		return false, err
	}
	role, _, err := RolePermissions(ctx, user.Role)
	if err != nil {
		return false, err
	}
	for _, perm := range perms {
		held := slices.Contains(role, perm)
		if override, ok := overrides[perm]; ok {
			held = override.Granted
		}
		if held {
			return true, nil
		}
	}
	return false, nil
}

// SetOverride assigns or revokes one permission for a user. Setting it
// to the value the role set already gives deletes the override row
// (back to role behaviour). The caller must have authorized the actor
// and validated that perm is a known permission and target is not an
// admin.
func SetOverride(ctx context.Context, actorID int64, target *models.User, perm models.Permission, granted bool) error {
	if err := EnsureTable(ctx); err != nil {
		return err
	}
	role, _, err := RolePermissions(ctx, target.Role)
	if err != nil {
		return err
	}
	if slices.Contains(role, perm) == granted {
		_, err := db.Table(overridesTable).
			WhereEq("user_id", target.ID).WhereEq("permission", string(perm)).
			Delete(ctx)
		return err
	}
	now := time.Now()
	return db.Table(overridesTable).UpdateOrInsert(ctx,
		db.Values{"user_id": target.ID, "permission": string(perm)},
		db.Values{
			"granted": granted, "granted_by": actorID,
			"created_at": now, "updated_at": now,
		})
}

// ClearOverrides removes every override for the user (role defaults
// apply again).
func ClearOverrides(ctx context.Context, userID int64) error {
	if err := EnsureTable(ctx); err != nil {
		return err
	}
	_, err := db.Table(overridesTable).WhereEq("user_id", userID).Delete(ctx)
	return err
}

// Known reports whether perm is one of the known permissions.
func Known(perm models.Permission) bool {
	return slices.Contains(models.AllPermissions, perm)
}

// Require admits signed-in users who effectively hold at least one of
// perms (spatie `permission:a|b` parity, per-user overrides included).
// Everyone else gets 403; guests are expected to be stopped earlier by
// auth.Authenticate. A database error denies (fail closed).
func Require(perms ...models.Permission) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		allowed, err := CanEffective(r, models.CurrentUser(r), perms...)
		if err != nil || !allowed {
			return web.Abort(http.StatusForbidden)
		}
		return next(r)
	})
}

// Admin admits platform admins (admin/superadmin) holding at least one
// of perms. Admin-panel routes need both checks: a reseller role may hold
// e.g. users-read for its own downline, which must not open the admin
// panel's platform-wide lists. This mirrors the PHP stack of the `admin`
// role middleware plus `permission:...` in the controller constructor.
// Admins hold every permission, so per-user overrides (which never
// apply to admins) cannot lock an admin out of the panel.
func Admin(perms ...models.Permission) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		user := models.CurrentUser(r)
		if user == nil || !user.IsAdmin() {
			return web.Abort(http.StatusForbidden)
		}
		allowed, err := CanEffective(r, user, perms...)
		if err != nil || !allowed {
			return web.Abort(http.StatusForbidden)
		}
		return next(r)
	})
}
