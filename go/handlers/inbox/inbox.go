package inbox

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Search string `json:"search"`
	Unread string `json:"unread"`
	// Status is the PHP inbox filter: all | unread | read. The old
	// unread=1 checkbox still works and maps to status=unread.
	Status string `json:"status"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	status := filters.Status
	if status == "" && filters.Unread == "1" {
		status = "unread"
	}
	query := model.Query[models.InboxMessage]().WhereEq("user_id", user.ID)
	switch status {
	case "unread":
		query = query.WhereEq("is_read", false)
	case "read":
		query = query.WhereEq("is_read", true)
	default:
		status = "all"
	}
	if s := strings.TrimSpace(filters.Search); s != "" {
		pattern := "%" + s + "%"
		query = query.WhereGroup(func(q *model.Builder[models.InboxMessage]) *model.Builder[models.InboxMessage] {
			return q.WhereLike("sender", pattern, false).
				OrWhereLike("receiver", pattern, false).
				OrWhereLike("message", pattern, false)
		})
	}
	messages, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	unread, err := model.Query[models.InboxMessage]().
		WhereEq("user_id", user.ID).WhereEq("is_read", false).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	total, err := model.Query[models.InboxMessage]().
		WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	// Active Sender Numbers KPI: distinct receiver numbers that have
	// received mail for this user (capped scan; KPI only).
	receivers, err := model.Query[models.InboxMessage]().
		WhereEq("user_id", user.ID).Limit(5000).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	active := map[string]bool{}
	for _, m := range receivers {
		if m.Receiver != "" {
			active[m.Receiver] = true
		}
	}
	return inertia.Render("Inbox", inertia.Props{
		"messages": messages, "unread": unread, "total": total,
		"active_senders": len(active), "status": status,
		"search": filters.Search, "unreadOnly": status == "unread",
	})
}

func MarkRead(r *web.Request) *web.Response {
	msg, err := ownMessage(r)
	if err != nil {
		return web.Fail(err)
	}
	msg.IsRead = true
	if err := model.Save(r, &msg); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func MarkAllRead(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	rows, err := model.Query[models.InboxMessage]().
		WhereEq("user_id", user.ID).WhereEq("is_read", false).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range rows {
		rows[i].IsRead = true
		if err := model.Save(r, &rows[i]); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "All inbox messages marked as read.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	msg, err := ownMessage(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &msg); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Inbox message has been deleted.")
	return web.Back()
}

func ownMessage(r *web.Request) (models.InboxMessage, error) {
	user := models.CurrentUser(r)
	return model.Query[models.InboxMessage]().
		WhereEq("id", r.PathValue("message")).
		WhereEq("user_id", user.ID).
		First(r)
}
