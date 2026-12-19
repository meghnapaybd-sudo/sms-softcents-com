package contacts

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

// DestroyAll deletes the selected own contacts (PHP contacts/delete-all
// with ids[]); {"all":true} deletes every own contact. Other users'
// contacts are never touched.
func DestroyAll(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[idsForm]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.Contact]().WhereEq("user_id", user.ID)
	switch {
	case len(form.IDs) > 0:
		q = q.WhereIn("id", form.IDs)
	case form.All:
		// every own contact
	default:
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{
				"success": false, "message": "No items selected.",
			}).WithStatus(http.StatusBadRequest)
		}
		return web.Back().WithError("ids", "No contact selected.")
	}
	n, err := q.Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "deleted_count": n,
			"message": "Contacts deleted successfully",
		})
	}
	inertia.Flash(r, "toast", "Selected contacts have been deleted.")
	return web.Back()
}

type contactFilters struct {
	Search  string `json:"search"`
	GroupID int64  `json:"group_id"`
}

// Filter is PHP POST contacts/filter (softcentsFilter), strictly
// own-scoped (the PHP orWhereHas group clause escapes the user scope;
// that leak is deliberately not replicated). Search matches
// name/phone; group_id restricts to one own group.
func Filter(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	f, err := r.Query[contactFilters]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Search == "" {
		f.Search = r.FormValue("search")
	}
	q := model.Query[models.Contact]().WhereEq("user_id", user.ID).With("groups")
	if search := strings.TrimSpace(f.Search); search != "" {
		pattern := "%" + search + "%"
		q = q.WhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("phone", pattern, false)
		})
	}
	if f.GroupID > 0 {
		group, err := model.Query[models.ContactGroup]().
			WhereEq("id", f.GroupID).WhereEq("user_id", user.ID).First(r)
		if err != nil {
			return web.Fail(err)
		}
		memberIDs, err := memberContactIDs(r, group.ID)
		if err != nil {
			return web.Fail(err)
		}
		if len(memberIDs) == 0 {
			memberIDs = []int64{-1}
		}
		q = q.WhereIn("id", memberIDs)
	}
	contacts, err := q.Latest().Latest("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "contacts": contacts})
	}
	return inertia.Render("Contacts", inertia.Props{
		"contacts": contacts, "search": f.Search,
	})
}

func memberContactIDs(r *web.Request, groupID int64) ([]int64, error) {
	// contact_group_members is the pivot (see models.ContactGroup).
	rows, err := model.Query[models.Contact]().
		WhereRelationEq("groups", "id", groupID).Get(r)
	if err == nil {
		ids := make([]int64, 0, len(rows))
		for _, c := range rows {
			ids = append(ids, c.ID)
		}
		return ids, nil
	}
	return nil, err
}
