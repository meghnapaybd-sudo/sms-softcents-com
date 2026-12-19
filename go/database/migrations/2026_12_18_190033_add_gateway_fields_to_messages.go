package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Send-path gateway selection bookkeeping: each message records which
// sms_gateways row / driver actually carried it plus the provider
// transaction id (PHP sms.gateway_txnid / mno_txnid). sms_gateways
// gains the PHP type_id (gateway_types) and namespace columns.
func addGatewayFieldsToMessages(ctx context.Context) error {
	if err := schema.Alter(ctx, "sms_gateways", func(table *schema.Blueprint) {
		table.ForeignID("type_id").Nullable().References("gateway_types").NullOnDelete()
		table.String("namespace").Nullable()
		table.Index("type_id")
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "messages", func(table *schema.Blueprint) {
		table.ForeignID("gateway_id").Nullable().References("sms_gateways").NullOnDelete()
		table.String("gateway_name").Nullable()
		table.String("gateway_driver").Nullable()
		table.String("gateway_txnid").Nullable()
		table.String("mno_txnid").Nullable()
		table.Index("gateway_id", "created_at")
		table.Index("gateway_txnid")
	})
}
