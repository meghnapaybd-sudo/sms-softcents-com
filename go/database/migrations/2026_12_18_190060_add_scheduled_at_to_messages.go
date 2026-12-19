package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Scheduled SMS: message stays queued until scheduled_at, then the
// redispatch command sends it.
func addScheduledAtToMessages(ctx context.Context) error {
	return schema.Alter(ctx, "messages", func(table *schema.Blueprint) {
		table.Timestamp("scheduled_at").Nullable()
		table.Index("status", "scheduled_at")
	})
}
