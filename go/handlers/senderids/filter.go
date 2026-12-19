package senderids

import (
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type senderFilters struct {
	Search  string `json:"search"`
	Status  string `json:"status"`  // pending|approved|rejected
	Masking string `json:"masking"` // ""|"0"|"1"
}

// Filter is PHP POST senderids/filter (softcentsFilter): own sender
// IDs matching search/status/masking, JSON for AJAX callers.
func Filter(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	f, err := r.Query[senderFilters]()
	if err != nil {
		// POST body filters (PHP form post) fall back to form values.
		f = senderFilters{
			Search: r.FormValue("search"), Status: r.FormValue("status"),
			Masking: r.FormValue("masking"),
		}
	}
	if f.Search == "" {
		f.Search = r.FormValue("search")
	}
	if f.Status == "" {
		f.Status = r.FormValue("status")
	}
	if f.Masking == "" {
		f.Masking = r.FormValue("masking")
	}

	q := model.Query[models.SenderID]().WhereEq("user_id", user.ID)
	if search := strings.TrimSpace(f.Search); search != "" {
		q = q.WhereLike("name", "%"+search+"%", false)
	}
	switch f.Status {
	case "pending", "approved", "rejected":
		q = q.WhereEq("status", f.Status)
	}
	if f.Masking == "0" || f.Masking == "1" {
		q = q.WhereEq("masking", f.Masking == "1")
	}
	senders, err := q.OrderByDesc("is_default").Latest().Latest("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "senders": senders})
	}
	return inertia.Render("SenderIds", inertia.Props{
		"senders": senders, "search": f.Search, "status": f.Status,
	})
}

// MakeDefault marks one own approved sender ID as the default
// (PHP senderids.is_default), clearing the previous default.
func MakeDefault(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	sender, err := model.Query[models.SenderID]().
		WhereEq("id", r.PathValue("sender")).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	if sender.Status != "approved" {
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{
				"success": false,
				"message": "Only an approved sender ID can be the default.",
			}).WithStatus(http.StatusBadRequest)
		}
		return web.Back().WithError("sender", "Only an approved Sender ID can be set as default.")
	}
	if _, err := model.Query[models.SenderID]().
		WhereEq("user_id", user.ID).WhereEq("is_default", true).
		Update(r, db.Values{"is_default": false}); err != nil {
		return web.Fail(err)
	}
	sender.IsDefault = true
	if err := model.Save(r, &sender); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "message": "Default sender ID updated.",
			"sender": sender,
		})
	}
	inertia.Flash(r, "toast", "Default Sender ID has been set: "+sender.Name)
	return web.Back()
}

// Default returns the user's default sender (is_default, else first
// approved) as JSON for send-form pickers.
func Default(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	sender, err := model.Query[models.SenderID]().
		WhereEq("user_id", user.ID).WhereEq("is_default", true).
		WhereEq("status", "approved").First(r)
	if err != nil {
		sender, err = model.Query[models.SenderID]().
			WhereEq("user_id", user.ID).WhereEq("status", "approved").
			OrderBy("id").First(r)
		if err != nil {
			return web.JSON(map[string]any{"success": true, "sender": nil})
		}
	}
	return web.JSON(map[string]any{"success": true, "sender": sender})
}
