// Package notifications serves the user's notification list and the admin
// notification centre (PHP Admin\NotificationController mtIndex/mtView/
// mtReadAll, incl. its daily/weekly/15_days/monthly/yearly filters).
package notifications

import (
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Search string `json:"search"`
	Unread string `json:"unread"`
}

// Index is the signed-in user's own notifications (all roles).
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.Notification]().
		WhereEq("notifiable_type", models.NotifiableUser).
		WhereEq("notifiable_id", user.ID).
		WhereNull("deleted_at")
	if filters.Unread == "1" {
		query = query.WhereNull("read_at")
	}
	rows, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	unread, _ := models.UnreadNotificationCount(r, user.ID)
	return inertia.Render("Notifications", inertia.Props{
		"notifications": rows, "unread": unread, "unreadOnly": filters.Unread == "1",
	})
}

// Read marks one of the user's notifications read and follows its URL.
func Read(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	row, err := model.Query[models.Notification]().
		WhereEq("id", r.PathValue("notification")).
		WhereEq("notifiable_type", models.NotifiableUser).
		WhereEq("notifiable_id", user.ID).
		WhereNull("deleted_at").
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	if row.ReadAt == nil {
		now := time.Now()
		row.ReadAt = &now
		if err := model.Save(r, &row); err != nil {
			return web.Fail(err)
		}
	}
	if target := safeTarget(row.URL()); target != "" {
		return web.Redirect(target)
	}
	return web.Back()
}

func ReadAll(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := models.MarkAllNotificationsRead(r, user.ID); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "All notifications marked as read.")
	return web.Back()
}

// AdminIndex is the admin notification centre: every notification, PHP
// date-range filters via ?search=daily|weekly|15_days|monthly|yearly
// (empty = today, as in PHP).
func AdminIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.Notification]().WhereNull("deleted_at")
	from, to := rangeFor(filters.Search, time.Now())
	query = query.WhereBetween("created_at", from, to)
	rows, err := query.Latest().Latest("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminNotifications", inertia.Props{
		"notifications": rows, "search": filters.Search,
	})
}

// AdminView mirrors PHP mtView: mark read, redirect to data.url.
func AdminView(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	row, err := model.Query[models.Notification]().
		WhereEq("id", r.PathValue("notification")).
		WhereNull("deleted_at").
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	if row.ReadAt == nil {
		now := time.Now()
		row.ReadAt = &now
		if err := model.Save(r, &row); err != nil {
			return web.Fail(err)
		}
	}
	if target := safeTarget(row.URL()); target != "" {
		return web.Redirect(target)
	}
	return web.Back()
}

func AdminReadAll(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if err := models.MarkAllNotificationsRead(r, user.ID); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func rangeFor(search string, now time.Time) (time.Time, time.Time) {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch search {
	case "weekly":
		// PHP startOfWeek = Monday.
		offset := (int(now.Weekday()) + 6) % 7
		from := day.AddDate(0, 0, -offset)
		return from, from.AddDate(0, 0, 7)
	case "15_days":
		return day.AddDate(0, 0, -15), day.AddDate(0, 0, 1)
	case "monthly":
		from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
		return from, from.AddDate(0, 1, 0)
	case "yearly":
		from := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, now.Location())
		return from, from.AddDate(1, 0, 0)
	default: // daily + empty (PHP default: today)
		return day, day.AddDate(0, 0, 1)
	}
}

// safeTarget only follows same-site paths from notification payloads.
func safeTarget(target string) string {
	target = strings.TrimSpace(target)
	if strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "//") {
		return target
	}
	return ""
}
