package commands

// Gateway polling parity (PHP InboxService::syncAnbernet,
// CronSmsStatusController, Admin SmsGatewayController check_balance):
//   sms:sync-inbox       5m     — poll provider incoming -> inbox_messages
//   sms:poll-dlr         5m     — poll delivery status for sent messages
//   sms:gateway-balance  hourly — record provider balance per gateway row
//
// All three resolve through services.ResolveGateway: mock polls locally
// with no network, a non-live/unconfigured driver fails closed and
// writes nothing. A poll failure is reported on the console but does
// not fail the scheduler run, so one bad provider cannot stall cron.

import (
	"context"
	"errors"

	"go.laravel.com/console"

	"app/services"
	"app/sms"
)

type SyncInbox struct{}

func (*SyncInbox) Name() string { return "sms:sync-inbox" }
func (*SyncInbox) Description() string {
	return "Poll the SMS gateway for incoming messages into the inbox"
}
func (*SyncInbox) Run(ctx context.Context, c *console.Console) error {
	sel := services.From(ctx).ResolveGateway(ctx)
	result, err := services.SyncInbox(ctx, sel)
	if err != nil {
		c.Linef("Inbox sync skipped (%s): %v", sel.Name, err)
		return nil
	}
	c.Linef("Inbox sync (%s): fetched %d, inserted %d, duplicates %d, skipped %d",
		sel.Name, result.Fetched, result.Inserted, result.Duplicates, result.Skipped)
	return nil
}

type PollDLR struct{}

func (*PollDLR) Name() string        { return "sms:poll-dlr" }
func (*PollDLR) Description() string { return "Poll delivery reports for sent messages" }
func (*PollDLR) Run(ctx context.Context, c *console.Console) error {
	sel := services.From(ctx).ResolveGateway(ctx)
	result, err := services.PollDLRs(ctx, sel, 100)
	if err != nil {
		c.Linef("DLR poll (%s): checked %d, updated %d, error: %v",
			sel.Name, result.Checked, result.Updated, err)
		return nil
	}
	c.Linef("DLR poll (%s): checked %d, updated %d", sel.Name, result.Checked, result.Updated)
	return nil
}

type GatewayBalance struct{}

func (*GatewayBalance) Name() string { return "sms:gateway-balance" }
func (*GatewayBalance) Description() string {
	return "Check and record SMS gateway provider balances"
}
func (*GatewayBalance) Run(ctx context.Context, c *console.Console) error {
	svc := services.From(ctx)
	rows, err := services.ActiveGateways(ctx)
	if err != nil {
		// Table not migrated yet: fall back to the env selection only.
		rows = nil
	}
	if len(rows) == 0 {
		sel := svc.ResolveGateway(ctx)
		result, err := services.PollGatewayBalance(ctx, sel)
		if err != nil {
			c.Linef("Gateway balance skipped (%s): %v", sel.Name, err)
			return nil
		}
		c.Linef("Gateway balance (%s): %s", sel.Name, result.Formatted)
		return nil
	}
	for _, row := range rows {
		sel := svc.ResolveGatewayRow(row)
		result, err := services.PollGatewayBalance(ctx, sel)
		switch {
		case errors.Is(err, sms.ErrPollUnsupported):
			c.Linef("Gateway balance %s (%s): not supported by driver", row.Name, sel.Name)
		case err != nil:
			c.Linef("Gateway balance %s (%s): error: %v", row.Name, sel.Name, err)
		default:
			c.Linef("Gateway balance %s (%s): %s", row.Name, sel.Name, result.Formatted)
		}
	}
	return nil
}
