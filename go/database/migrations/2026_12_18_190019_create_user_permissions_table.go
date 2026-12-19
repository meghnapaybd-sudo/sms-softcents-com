package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Per-user permission overrides (admin permission UI): one row per
// (user, permission) differing from the role default; granted=true adds,
// granted=false revokes. granted_by + timestamps are the audit trail.
func createUserPermissionsTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "user_permissions")
	if err != nil || exists {
		return err
	}
	return schema.Create(ctx, "user_permissions", func(table *schema.Blueprint) {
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
