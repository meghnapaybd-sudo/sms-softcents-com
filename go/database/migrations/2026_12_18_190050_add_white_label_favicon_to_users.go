package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Reseller white-label favicon path (uploads/white-label/... on the
// public disk), alongside white_label_logo from migration 190016. The
// live PHP users table has no equivalent column yet, so this is a new
// Go-side field; data migration simply leaves it null.
func addWhiteLabelFaviconToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("white_label_favicon").Nullable()
	})
}
