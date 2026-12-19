package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Admin panel pages round: editable Roles & Permissions (custom roles +
// DB role → permission sets overriding the code defaults in
// models/permissions.go) and admin Campaign Groups (PHP admin
// `campaigns`: named numbers lists, distinct from bulk-send campaigns).
// Idempotent like the user_permissions migration: the handlers also
// lazy-create these tables, so either path is safe.
func createRolesRolePermissionsCampaignGroups(ctx context.Context) error {
	if exists, err := schema.HasTable(ctx, "roles"); err != nil {
		return err
	} else if !exists {
		if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
			table.ID()
			table.String("name").Unique() // slug stored in users.role
			table.String("label")
			table.Timestamps()
		}); err != nil {
			return err
		}
	}
	if exists, err := schema.HasTable(ctx, "role_permissions"); err != nil {
		return err
	} else if !exists {
		if err := schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
			table.ID()
			table.String("role")
			table.String("permission")
			table.Boolean("granted").Default(false)
			table.BigInteger("updated_by").Nullable()
			table.Timestamps()
			table.Unique("role", "permission")
			table.Index("role")
		}); err != nil {
			return err
		}
	}
	if exists, err := schema.HasTable(ctx, "campaign_groups"); err != nil {
		return err
	} else if !exists {
		return schema.Create(ctx, "campaign_groups", func(table *schema.Blueprint) {
			table.ID()
			table.BigInteger("user_id").Nullable() // null = platform group
			table.String("name")
			table.Text("numbers")
			table.BigInteger("total_numbers").Default(0)
			table.Text("description").Nullable()
			table.Boolean("status").Default(true)
			table.Timestamps()
			table.Index("user_id", "status")
		})
	}
	return nil
}
