package campaigns

// Recipient-list campaigns (PHP users/campaigns-messages): a named
// numbers list the customer maintains — Add Campaigns, table
// SL/Campaign Name/Total Numbers/Created At/Status/Send Sms/Edit/
// Delete, and the Create Campaign "Recipients" select reads from it.
// Stored in campaign_groups (the same table the admin Campaign Groups
// page uses) scoped by user_id; a nil user_id row is platform-owned
// and never shown or editable here.
//
// Routes needed (integrator, inside the auth group):
//   POST   /campaign-lists                 campaigns.ListStore
//   GET    /campaign-lists/{list}/edit     campaigns.ListEditPage
//   PUT    /campaign-lists/{list}          campaigns.ListUpdate
//   DELETE /campaign-lists/{list}          campaigns.ListDestroy

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/sendsms"
	"app/models"
)

type ListForm struct {
	Name        string  `json:"name"`
	Numbers     string  `json:"numbers"`
	Description string  `json:"description"`
	Status      *string `json:"status"`
}

func (f *ListForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Numbers, rule.Required, rule.Max(1000000)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

func (f *ListForm) active() bool {
	return f.Status == nil || (*f.Status != "0" && !strings.EqualFold(*f.Status, "deactive"))
}

// OwnLists returns the customer's recipient lists, newest first.
func OwnLists(r *web.Request, user *models.User) ([]models.CampaignGroup, error) {
	return model.Query[models.CampaignGroup]().
		WhereEq("user_id", user.ID).
		Latest().Latest("id").
		Limit(200).Get(r)
}

func ownList(r *web.Request) (models.CampaignGroup, error) {
	user := models.CurrentUser(r)
	return model.Query[models.CampaignGroup]().
		WhereEq("id", r.PathValue("list")).
		WhereEq("user_id", user.ID).
		First(r)
}

func applyListForm(row *models.CampaignGroup, form *ListForm) {
	row.Name = strings.TrimSpace(form.Name)
	row.Numbers = form.Numbers
	row.TotalNumbers = int64(len(sendsms.ExtractNumbers(form.Numbers)))
	row.Status = form.active()
	if desc := strings.TrimSpace(form.Description); desc != "" {
		row.Description = &desc
	} else {
		row.Description = nil
	}
}

// ListStore creates one recipient list (PHP Add Campaigns). No SMS is
// sent and no balance moves.
func ListStore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[ListForm]()
	if err != nil {
		return web.Fail(err)
	}
	row := models.CampaignGroup{UserID: &user.ID}
	applyListForm(&row, &form)
	if row.TotalNumbers == 0 {
		return web.Invalid("numbers", "Enter at least one valid mobile number.")
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	if !form.active() {
		// Create refreshes from the DB default; re-apply deactive.
		row.Status = false
		if err := model.Save(r, &row); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "Campaign recipient list has been created.")
	return web.Back()
}

// ListEditPage is the PHP campaign edit page for one recipient list.
func ListEditPage(r *web.Request) *web.Response {
	row, err := ownList(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("CampaignListEdit", inertia.Props{"list": row})
}

func ListUpdate(r *web.Request) *web.Response {
	row, err := ownList(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ListForm]()
	if err != nil {
		return web.Fail(err)
	}
	applyListForm(&row, &form)
	if row.TotalNumbers == 0 {
		return web.Invalid("numbers", "Enter at least one valid mobile number.")
	}
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Campaign recipient list has been updated.")
	return web.RedirectRoute("campaigns.index")
}

func ListDestroy(r *web.Request) *web.Response {
	row, err := ownList(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Campaign recipient list has been deleted.")
	return web.Back()
}
