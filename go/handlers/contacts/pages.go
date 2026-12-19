package contacts

// Contacts Book as separate pages like the legacy PHP panel:
// Create Contacts (users/contacts/create), Manage Contacts
// (users/contacts), Edit Contact (users/contacts/{id}/edit) and
// Bulk Contacts import (users/bulk-contacts). Manage Groups lives in
// handlers/contactgroups. The consolidated /contacts page stays as-is.

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/sendsms"
	"app/models"
	"app/sms"
)

type pageForm struct {
	Name  string `json:"name"` // PHP: optional, defaults to the number
	Phone string `json:"phone"`
	Email string `json:"email"`
	// Status is the PHP Active/Deactive select ("1"/"0"); a pointer so
	// forms that omit it keep the contact active.
	Status  *string `json:"status"`
	GroupID int64   `json:"group_id"`
}

func (f *pageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.Phone, rule.Required, rule.Max(20)),
		rule.Field(&f.Email, rule.Max(255)),
	)
}

func (f *pageForm) active() bool {
	return f.Status == nil || (*f.Status != "0" && !strings.EqualFold(*f.Status, "deactive"))
}

func (f *pageForm) emailPtr() *string {
	if e := strings.TrimSpace(f.Email); e != "" {
		return &e
	}
	return nil
}

// ownGroup resolves an optional group_id to one of the user's own groups.
func ownGroup(r *web.Request, user *models.User, groupID int64) (*models.ContactGroup, error) {
	if groupID <= 0 {
		return nil, nil
	}
	group, err := model.Query[models.ContactGroup]().
		WhereEq("id", groupID).WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func CreatePage(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	groups, err := sendsms.OwnGroups(r, user)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("CreateContacts", inertia.Props{"groups": groups})
}

// CreateStore is the Create Contacts form submit: name + number + the
// group the contact joins (PHP contacts/store with group_id).
func CreateStore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[pageForm]()
	if err != nil {
		return web.Fail(err)
	}
	phone, err := sms.NormalizeNumber(form.Phone)
	if err != nil {
		return web.Invalid("phone", "Enter a valid Bangladeshi mobile number (01XXXXXXXXX).")
	}
	group, err := ownGroup(r, user, form.GroupID)
	if err != nil {
		return web.Invalid("group_id", "Selected group not found.")
	}
	name := strings.TrimSpace(form.Name)
	if name == "" {
		name = phone
	}
	contact := models.Contact{
		UserID: user.ID, Name: name, Phone: phone,
		Email: form.emailPtr(), Status: form.active(),
	}
	if err := model.Create(r, &contact); err != nil {
		return web.Fail(err)
	}
	if !form.active() {
		contact.Status = false
		if err := model.Save(r, &contact); err != nil {
			return web.Fail(err)
		}
	}
	if group != nil {
		if err := model.Attach(r, &contact, *group); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "Contact has been added.")
	return web.Redirect("/contacts/manage")
}

type manageFilters struct {
	Search  string `json:"search"`
	GroupID int64  `json:"group_id"`
}

// ManagePage is the Manage Contacts list with search + group filter and
// per-row edit/delete (PHP users/contacts index).
func ManagePage(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters, err := r.Query[manageFilters]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.Contact]().WhereEq("user_id", user.ID).With("groups")
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("phone", pattern, false).
				OrWhereLike("email", pattern, false)
		})
	}
	if filters.GroupID > 0 {
		if _, err := ownGroup(r, user, filters.GroupID); err != nil {
			return web.Fail(err)
		}
		q = q.WhereRelationEq("groups", "id", filters.GroupID)
	}
	contacts, err := q.OrderBy("name").OrderBy("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	groups, err := sendsms.OwnGroups(r, user)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("ManageContacts", inertia.Props{
		"contacts": contacts, "groups": groups,
		"search": filters.Search, "group_id": filters.GroupID,
	})
}

func EditPage(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	contact, err := model.Query[models.Contact]().
		WhereEq("id", r.PathValue("contact")).
		WhereEq("user_id", user.ID).
		With("groups").
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	groups, err := sendsms.OwnGroups(r, user)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("EditContact", inertia.Props{
		"contact": contact, "groups": groups,
	})
}

// EditUpdate saves name/number and sets the contact's group to the
// selected one (or none), replacing previous membership.
func EditUpdate(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	contact, err := ownContact(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[pageForm]()
	if err != nil {
		return web.Fail(err)
	}
	phone, err := sms.NormalizeNumber(form.Phone)
	if err != nil {
		return web.Invalid("phone", "Enter a valid Bangladeshi mobile number (01XXXXXXXXX).")
	}
	group, err := ownGroup(r, user, form.GroupID)
	if err != nil {
		return web.Invalid("group_id", "Selected group not found.")
	}
	contact.Name = strings.TrimSpace(form.Name)
	if contact.Name == "" {
		contact.Name = phone
	}
	contact.Phone = phone
	contact.Email = form.emailPtr()
	contact.Status = form.active()
	if err := model.Save(r, &contact); err != nil {
		return web.Fail(err)
	}
	groupIDs := []int64{}
	if group != nil {
		groupIDs = []int64{group.ID}
	}
	if _, err := model.Sync(r, &contact, "groups", groupIDs); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Contact has been updated.")
	return web.Redirect("/contacts/manage")
}

// BulkPage is the Bulk Contacts import page (PHP users/bulk-contacts);
// the form posts to the existing /contacts/import handler with group_id.
func BulkPage(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	groups, err := sendsms.OwnGroups(r, user)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("BulkContacts", inertia.Props{"groups": groups})
}
