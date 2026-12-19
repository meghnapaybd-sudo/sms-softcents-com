package adminpanel

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// CronJobs lists scheduled commands (PHP admin cron-jobs page). Read-only:
// the scheduler runs as its own systemd unit, never from HTTP.
func CronJobs(r *web.Request) *web.Response {
	// First three mirror the PHP cron-jobs page cards (title, copy-able
	// command, description); the rest are Go-only scheduled commands.
	jobs := []map[string]any{
		{"name": "sms:poll-dlr", "title": "SMS status check cron job", "schedule": "every minute",
			"command":     "php artisan schedule:run  # cron.sms-status (Go: sms:poll-dlr)",
			"description": "SMS status check cron job. This cron job will run every 1 minute."},
		{"name": "sms:redispatch-queued", "title": "Schedule message cron job.", "schedule": "every minute",
			"command":     "php artisan schedule:run  # cron.schedule-messages (Go: sms:redispatch-queued)",
			"description": "Schedule message cron job. This cron job will run every 1 minute."},
		{"name": "sms:low-balance-notify", "title": "Low balance notify cron job.", "schedule": "every 12 hours",
			"command":     "php artisan schedule:run  # cron.low-blanace-notify (Go: sms:low-balance-notify)",
			"description": "Low balance notify cron job. This cron job will send a notification to the superadmin when the user balance is low. This cron job will run every 12 hours, or whatever you prefer."},
		{"name": "sms:sync-inbox", "title": "Inbox sync", "schedule": "every 5 minutes", "command": "sms:sync-inbox", "description": "Sync incoming SMS from gateway (mock no-op)"},
		{"name": "sms:gateway-balance", "title": "Gateway balance check", "schedule": "hourly", "command": "sms:gateway-balance", "description": "Check gateway balances (read-only)"},
		{"name": "sms:expire-plans", "title": "Expire plans", "schedule": "daily", "command": "sms:expire-plans", "description": "Disable API access for expired plans"},
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "jobs": jobs})
	}
	return inertia.Render("AdminCronJobs", inertia.Props{"jobs": jobs})
}
