package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// gateway_types mirrors live PHP `gateway_types`: gateway family name,
// dynamic input definitions (JSON text), namespace, driver, status.
// Input definitions carry field names/labels only — credential values
// are never stored (env: references only, see services.ConfigFromParams).
func createGatewayTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "gateway_types", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.LongText("inputs")
		table.String("namespace").Nullable()
		table.String("driver").Nullable()
		table.Boolean("status").Default(true)
		table.Timestamps()
		table.Index("driver", "status")
	})
}
