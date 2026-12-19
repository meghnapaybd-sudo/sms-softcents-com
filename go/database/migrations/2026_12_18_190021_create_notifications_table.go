package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// PHP notifications (2023_05_20_040815): uuid id, type, morphs(notifiable),
// data JSON text, read_at, soft deletes, timestamps. Same shape here so the
// 9 live rows import 1:1; notifiable_type stores the PHP class name
// (App\Models\User) for parity.
func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("type")
		table.String("notifiable_type")
		table.BigInteger("notifiable_id")
		table.Text("data")
		table.Timestamp("read_at").Nullable()
		table.SoftDeletes()
		table.Timestamps()
		table.Index("notifiable_type", "notifiable_id", "read_at")
	})
}
