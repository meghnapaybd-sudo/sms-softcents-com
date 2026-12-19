package contactgroups

// Manage Groups page (PHP users/groups): its own page with search, the
// create-group form and per-group rename/delete, reusing the existing
// Store/Update/Destroy handlers.

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type manageFilters struct {
	Search string `json:"search"`
}

func ManagePage(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	filters, err := r.Query[manageFilters]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.ContactGroup]().
		WhereEq("user_id", user.ID).
		WithCount("contacts")
	if search := strings.TrimSpace(filters.Search); search != "" {
		q = q.WhereLike("name", "%"+search+"%", false)
	}
	groups, err := q.OrderBy("name").OrderBy("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("ManageGroups", inertia.Props{
		"groups": groups, "search": filters.Search,
	})
}
