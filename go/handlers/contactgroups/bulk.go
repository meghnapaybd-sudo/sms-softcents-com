package contactgroups

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type idsForm struct {
	IDs []int64 `json:"ids"`
	All bool    `json:"all"`
}

func (f *idsForm) Rules() validation.Rules { return validation.For(f) }

// DestroyAll deletes the selected own groups (PHP groups/delete-all
// with ids[]); {"all":true} deletes every own group. Contacts
// themselves are kept; only group membership rows cascade.
func DestroyAll(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[idsForm]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.ContactGroup]().WhereEq("user_id", user.ID)
	switch {
	case len(form.IDs) > 0:
		q = q.WhereIn("id", form.IDs)
	case form.All:
	default:
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{
				"success": false, "message": "No items selected.",
			}).WithStatus(http.StatusBadRequest)
		}
		return web.Back().WithError("ids", "No group selected.")
	}
	n, err := q.Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "deleted_count": n,
			"message": "Groups deleted successfully",
		})
	}
	inertia.Flash(r, "toast", "Selected groups have been deleted.")
	return web.Back()
}

type groupFilters struct {
	Search string `json:"search"`
}

// Filter is PHP POST groups/filter (softcentsFilter): own groups by
// name search, with contact counts.
func Filter(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	f, err := r.Query[groupFilters]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Search == "" {
		f.Search = r.FormValue("search")
	}
	q := model.Query[models.ContactGroup]().
		WhereEq("user_id", user.ID).WithCount("contacts")
	if search := strings.TrimSpace(f.Search); search != "" {
		q = q.WhereLike("name", "%"+search+"%", false)
	}
	groups, err := q.Latest().Latest("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "groups": groups})
	}
	return inertia.Render("Contacts", inertia.Props{"groups": groups, "search": f.Search})
}

// Update renames one own group (PHP groups resource update) and, when
// contact_ids are supplied, replaces membership with own contacts.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	group, err := model.Query[models.ContactGroup]().
		WhereEq("id", r.PathValue("group")).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[GroupForm]()
	if err != nil {
		return web.Fail(err)
	}
	group.Name = form.Name
	if active := form.active(); active != nil {
		group.Status = *active
	}
	if err := model.Save(r, &group); err != nil {
		return web.Fail(err)
	}
	if len(form.ContactIDs) > 0 {
		contacts, err := model.Query[models.Contact]().
			WhereEq("user_id", user.ID).
			WhereIn("id", form.ContactIDs).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		// Attach is additive; membership removal stays with contact edits.
		if err := model.Attach(r, &group, contacts...); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "Group has been updated.")
	return web.Back()
}
