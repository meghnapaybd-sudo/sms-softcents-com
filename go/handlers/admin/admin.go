package admin

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// Index is the admin overview: platform totals, customers, and sender ID
// requests waiting for approval. Every handler here checks the admin ability.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}

	users, err := model.Query[models.User]().
		Latest().Latest("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	pendingSenders, err := model.Query[models.SenderID]().
		WhereEq("status", "pending").
		With("user").
		Latest().Latest("id").
		Paginate(r, r.PageNamed("senders", 20))
	if err != nil {
		return web.Fail(err)
	}

	customers, err := model.Query[models.User]().WhereEq("role", models.RoleCustomer).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	messages, err := model.Query[models.Message]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	revenuePaisa, err := model.Query[models.Campaign]().Sum[int64](r, "total_cost_paisa")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin", inertia.Props{
		"users":           users,
		"pending_senders": pendingSenders,
		"stats": map[string]int64{
			"customers":     int64(customers),
			"messages":      int64(messages),
			"revenue_paisa": revenuePaisa,
		},
	})
}

func ApproveSender(r *web.Request) *web.Response {
	return decideSender(r, "approved")
}

func RejectSender(r *web.Request) *web.Response {
	return decideSender(r, "rejected")
}

func decideSender(r *web.Request, status string) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}

	sender, err := model.FromRoute[models.SenderID](r, "sender")
	if err != nil {
		return web.Fail(err)
	}
	sender.Status = status
	if err := model.Save(r, &sender); err != nil {
		return web.Fail(err)
	}

	if status == "approved" {
		_ = models.NotifySenderIDApproved(r, sender.UserID, sender.Name)
	}
	inertia.Flash(r, "toast", "Sender ID has been "+status+".")
	return web.Back()
}

type senderIDsForm struct {
	IDs []int64 `json:"ids"`
}

func (f *senderIDsForm) Rules() validation.Rules { return validation.For(f) }

// SenderDeleteAll removes the selected sender IDs (PHP admin
// senderids delete-all with ids). An empty selection deletes nothing.
func SenderDeleteAll(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[senderIDsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.IDs) == 0 {
		return web.Back().WithError("ids", "No Sender ID selected.")
	}
	n, err := model.Query[models.SenderID]().WhereIn("id", form.IDs).Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Selected Sender IDs have been deleted.")
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "deleted": n})
	}
	return web.Back()
}

// SenderDestroy deletes one sender ID (admin).
func SenderDestroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	row, err := model.Query[models.SenderID]().WhereEq("id", r.PathValue("sender")).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Sender ID has been deleted.")
	return web.Back()
}
