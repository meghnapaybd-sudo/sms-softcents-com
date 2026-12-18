package commands

// Scheduler/cron parity (PHP /cron/* endpoints, now real scheduled
// commands instead of unauthenticated HTTP cron):
//   sms:expire-plans        daily   — will_expire passed -> allow_api off
//   sms:redispatch-queued   minute  — re-dispatch stuck queued messages
//   sms:low-balance-notify  12h     — count low-balance users (log only;
//                                     mail wiring needs approval)

import (
	"context"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/jobs"
	"app/models"
)

type ExpirePlans struct{}

func (*ExpirePlans) Name() string        { return "sms:expire-plans" }
func (*ExpirePlans) Description() string { return "Disable API access for expired plans" }
func (*ExpirePlans) Run(ctx context.Context, c *console.Console) error {
	users, err := model.Query[models.User]().
		WhereEq("allow_api", true).
		Where("will_expire", "<", time.Now()).Get(ctx)
	if err != nil {
		return err
	}
	for i := range users {
		users[i].AllowAPI = false
		if err := model.Save(ctx, &users[i]); err != nil {
			return err
		}
	}
	c.Linef("Expired plans processed: %d", len(users))
	return nil
}

type RedispatchQueued struct{}

func (*RedispatchQueued) Name() string        { return "sms:redispatch-queued" }
func (*RedispatchQueued) Description() string { return "Re-dispatch stuck queued SMS messages" }
func (*RedispatchQueued) Run(ctx context.Context, c *console.Console) error {
	messages, err := model.Query[models.Message]().
		WhereEq("status", "queued").
		Where("created_at", "<", time.Now().Add(-2*time.Minute)).
		Limit(500).Get(ctx)
	if err != nil {
		return err
	}
	for _, m := range messages {
		if _, err := queue.Dispatch(ctx, jobs.SendSmsJob{MessageID: m.ID}); err != nil {
			return err
		}
	}
	c.Linef("Re-dispatched queued messages: %d", len(messages))
	return nil
}

type LowBalanceNotify struct{}

func (*LowBalanceNotify) Name() string        { return "sms:low-balance-notify" }
func (*LowBalanceNotify) Description() string { return "Report low-balance users (log only)" }
func (*LowBalanceNotify) Run(ctx context.Context, c *console.Console) error {
	count, err := model.Query[models.User]().
		WhereEq("status", "active").
		Where("balance_paisa", "<", 10000).Count(ctx)
	if err != nil {
		return err
	}
	// PHP notified the first superadmin; mail sending is not wired here.
	c.Linef("Low-balance active users (<100 taka): %d", count)
	return nil
}
