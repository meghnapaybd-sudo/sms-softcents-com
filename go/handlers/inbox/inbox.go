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
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.InboxMessage]().WhereEq("user_id", user.ID)
	if filters.Unread == "1" {
		query = query.WhereEq("is_read", false)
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
	return inertia.Render("Inbox", inertia.Props{
		"messages": messages, "unread": unread,
		"search": filters.Search, "unreadOnly": filters.Unread == "1",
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
	inertia.Flash(r, "toast", "সব inbox message পড়া হয়েছে বলে চিহ্নিত।")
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
	inertia.Flash(r, "toast", "Inbox message মুছে ফেলা হয়েছে।")
	return web.Back()
}

func ownMessage(r *web.Request) (models.InboxMessage, error) {
	user := models.CurrentUser(r)
	return model.Query[models.InboxMessage]().
		WhereEq("id", r.PathValue("message")).
		WhereEq("user_id", user.ID).
		First(r)
}
