package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// PHP senderids.is_default: the sender a user gets by default.
func addIsDefaultToSenderIDs(ctx context.Context) error {
	return schema.Alter(ctx, "sender_ids", func(table *schema.Blueprint) {
		table.Boolean("is_default").Default(false)
		table.Index("user_id", "is_default")
	})
}
