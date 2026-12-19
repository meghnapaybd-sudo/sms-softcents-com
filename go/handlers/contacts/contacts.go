package contacts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/sms"
)

type ContactForm struct {
	Name   string  `json:"name"`
	Phone  string  `json:"phone"`
	Email  string  `json:"email"`
	Status *string `json:"status"`
}

func (f *ContactForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Phone, rule.Required, rule.Max(20)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	contacts, err := model.Query[models.Contact]().
		WhereEq("user_id", user.ID).
		With("groups").
		OrderBy("name").OrderBy("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	groups, err := model.Query[models.ContactGroup]().
		WhereEq("user_id", user.ID).
		WithCount("contacts").
		OrderBy("name").OrderBy("id").
		Paginate(r, r.PageNamed("groups", 20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Contacts", inertia.Props{
		"contacts": contacts,
		"groups":   groups,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[ContactForm]()
	if err != nil {
		return web.Fail(err)
	}
	phone, err := sms.NormalizeNumber(form.Phone)
	if err != nil {
		return web.Invalid("phone", "Enter a valid Bangladeshi mobile number (01XXXXXXXXX).")
	}

	contact := models.Contact{UserID: user.ID, Name: form.Name, Phone: phone, Status: true}
	if form.Email != "" {
		contact.Email = &form.Email
	}
	if form.Status != nil {
		contact.Status = *form.Status != "0" && *form.Status != "deactive"
	}
	if err := model.Create(r, &contact); err != nil {
		return web.Fail(err)
	}
	if form.Status != nil && *form.Status != "active" && *form.Status != "1" {
		contact.Status = false
		if err := model.Save(r, &contact); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Contact has been added.")
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	contact, err := ownContact(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ContactForm]()
	if err != nil {
		return web.Fail(err)
	}
	phone, err := sms.NormalizeNumber(form.Phone)
	if err != nil {
		return web.Invalid("phone", "Enter a valid Bangladeshi mobile number (01XXXXXXXXX).")
	}

	contact.Name = form.Name
	contact.Phone = phone
	if err := model.Save(r, &contact); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Contact has been updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	contact, err := ownContact(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &contact); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Contact has been deleted.")
	return web.Back()
}

// ownContact loads the routed contact only if it belongs to the signed-in
// user; another customer's contact is a 404, not a 403.
func ownContact(r *web.Request) (models.Contact, error) {
	user := models.CurrentUser(r)
	return model.Query[models.Contact]().
		WhereEq("id", r.PathValue("contact")).
		WhereEq("user_id", user.ID).
		First(r)
}
