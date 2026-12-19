package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// sms_gateways mirrors the live PHP `smsgateways` table for per-gateway
// config selection (services.ResolveGateway). params holds non-secret
// config plus "env:VAR_NAME" references for secrets; literal secret
// values are never stored or used. sender_ids.gateway_id routes a
// sender through a specific gateway row (PHP senderids.gateway_id).
func createSmsGatewaysTable(ctx context.Context) error {
	if err := schema.Create(ctx, "sms_gateways", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("driver") // anbernet, whiteinfobd, sys, panel, twilio
		table.BigInteger("priority").Default(0)
		table.Boolean("status").Default(false)
		table.Text("params").Nullable()
		table.String("status_api").Nullable()
		table.Text("status_params").Nullable()
		table.BigInteger("masking_rate_paisa").Default(0)
		table.BigInteger("non_masking_rate_paisa").Default(0)
		table.BigInteger("last_balance_paisa").Nullable()
		table.String("last_balance_status").Nullable()
		table.Timestamp("last_balance_at").Nullable()
		table.Timestamps()
		table.Index("status", "priority")
		table.Index("driver", "status")
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "sender_ids", func(table *schema.Blueprint) {
		table.ForeignID("gateway_id").Nullable().References("sms_gateways").NullOnDelete()
		table.Index("gateway_id")
	})
}
