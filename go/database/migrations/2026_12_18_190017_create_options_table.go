package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Options/settings parity: live PHP `options` (id, key, value JSON text,
// status, timestamps; 4 rows: general, sms-settings, manage-pages, notice).
// Go adds a unique index on key — live has only the PK, but every PHP read
// is `where('key', ...)->first()` and writes are updateOrCreate by key, so
// key is the de-facto identity; uniqueness makes import upserts idempotent.
// Secret values are never stored here (models.SetOptionMap drops them);
// PHP system-settings (.env rewrite) are intentionally not replicated.
func createOptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "options", func(table *schema.Blueprint) {
		table.ID()
		table.String("key").Unique()
		table.Text("value")
		table.Boolean("status").Default(true)
		table.Timestamps()
	})
}
