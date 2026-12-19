package senderids

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SenderForm struct {
	Name    string `json:"name"`
	Masking bool   `json:"masking"`
}

func (f *SenderForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(11)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters, err := r.Query[struct {
		Search string `json:"search"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.SenderID]().WhereEq("user_id", user.ID)
	if s := strings.TrimSpace(filters.Search); s != "" {
		q = q.WhereLike("name", "%"+s+"%", false)
	}
	senders, err := q.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("SenderIds", inertia.Props{
		"senders": senders, "search": filters.Search,
	})
}

// Store records a sender ID request; it stays pending until an admin approves.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[SenderForm]()
	if err != nil {
		return web.Fail(err)
	}

	sender := models.SenderID{
		UserID:  user.ID,
		Name:    form.Name,
		Masking: form.Masking,
		Status:  "pending",
	}
	if err := model.Create(r, &sender); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sender ID request submitted — awaiting admin approval.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	sender, err := model.Query[models.SenderID]().
		WhereEq("id", r.PathValue("sender")).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &sender); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sender ID has been deleted.")
	return web.Back()
}
