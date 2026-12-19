package contactgroups

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type GroupForm struct {
	Name       string  `json:"name"`
	ContactIDs []int64 `json:"contact_ids"`
	// Status is the PHP Active/Deactive select ("1"/"0"); nil = active
	// on create, unchanged on update.
	Status *string `json:"status"`
}

func (f *GroupForm) active() *bool {
	if f.Status == nil {
		return nil
	}
	v := *f.Status != "0" && *f.Status != "deactive"
	return &v
}

func (f *GroupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[GroupForm]()
	if err != nil {
		return web.Fail(err)
	}

	group := models.ContactGroup{UserID: user.ID, Name: form.Name, Status: true}
	if active := form.active(); active != nil {
		group.Status = *active
	}
	if err := model.Create(r, &group); err != nil {
		return web.Fail(err)
	}
	if active := form.active(); active != nil && !*active {
		group.Status = false
		if err := model.Save(r, &group); err != nil {
			return web.Fail(err)
		}
	}

	if len(form.ContactIDs) > 0 {
		contacts, err := model.Query[models.Contact]().
			WhereEq("user_id", user.ID).
			WhereIn("id", form.ContactIDs).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if err := model.Attach(r, &group, contacts...); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Group has been created.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	group, err := model.Query[models.ContactGroup]().
		WhereEq("id", r.PathValue("group")).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &group); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Group has been deleted.")
	return web.Back()
}
