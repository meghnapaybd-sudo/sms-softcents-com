package commands

import (
	"context"

	"go.laravel.com/schedule"
)

// Schedule mirrors the PHP cron frequencies (admin cron-jobs page):
// schedule-messages every minute, low-balance notify every 12 hours,
// plus daily plan expiry. Run with `app schedule:work` (systemd unit in
// docs/DEPLOY.md) or a per-minute crontab calling `app schedule:run`.
func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("sms:redispatch-queued").EveryMinute()
	s.Command("sms:low-balance-notify").TwiceDaily(0, 12)
	s.Command("sms:expire-plans").Daily()
	// Gateway polling; local no-ops under the mock gateway.
	s.Command("sms:sync-inbox").EveryFiveMinutes()
	s.Command("sms:poll-dlr").EveryFiveMinutes()
	s.Command("sms:gateway-balance").Hourly()
}
