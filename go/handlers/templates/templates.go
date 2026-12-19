package templates

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// TemplateForm mirrors the live PHP validation: name required (max 250),
// text required, status a boolean.
type TemplateForm struct {
	Name   string `json:"name"`
	Text   string `json:"text"`
	Status bool   `json:"status"`
}

func (f *TemplateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(250)),
		rule.Field(&f.Text, rule.Required),
	)
}

type TemplateFilters struct {
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	filters, err := r.Query[TemplateFilters]()
	if err != nil {
		return web.Fail(err)
	}
	search := strings.TrimSpace(filters.Search)

	query := model.Query[models.Template]().WhereEq("user_id", user.ID)
	if search != "" {
		// WhereLike with caseSensitive=false: plain LIKE is case-sensitive
		// on PostgreSQL but not on SQLite, so search must not rely on it.
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Template]) *model.Builder[models.Template] {
			return q.WhereLike("name", pattern, false).OrWhereLike("text", pattern, false)
		})
	}

	templates, err := query.Latest().Latest("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Templates", inertia.Props{
		"templates": templates,
		"search":    search,
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[TemplateForm]()
	if err != nil {
		return web.Fail(err)
	}

	template := models.Template{
		UserID: user.ID,
		Name:   form.Name,
		Text:   form.Text,
		Status: form.Status,
	}
	if err := model.Create(r, &template); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Template has been created.")
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	template, err := ownTemplate(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TemplateForm]()
	if err != nil {
		return web.Fail(err)
	}

	template.Name = form.Name
	template.Text = form.Text
	template.Status = form.Status
	if err := model.Save(r, &template); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Template has been updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	template, err := ownTemplate(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &template); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Template has been deleted.")
	return web.Back()
}

type idsForm struct {
	IDs []int64 `json:"ids"`
	All bool    `json:"all"`
}

func (f *idsForm) Rules() validation.Rules { return validation.For(f) }

// DestroyAll deletes the selected own templates (PHP checkbox
// multi-delete with ids[]); {"all":true} — or a bare POST from the old
// delete-all button — deletes every own template.
func DestroyAll(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[idsForm]()
	if err != nil {
		return web.Fail(err)
	}
	q := model.Query[models.Template]().WhereEq("user_id", user.ID)
	if len(form.IDs) > 0 && !form.All {
		q = q.WhereIn("id", form.IDs)
	}
	if _, err := q.Delete(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Selected templates have been deleted.")
	return web.Back()
}

// ToggleStatus flips active/inactive for one own template.
func ToggleStatus(r *web.Request) *web.Response {
	template, err := ownTemplate(r)
	if err != nil {
		return web.Fail(err)
	}
	template.Status = !template.Status
	if err := model.Save(r, &template); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Template status has been changed.")
	return web.Back()
}

// Popup returns all the user's templates as JSON for the send-SMS picker
// (PHP get-templates includes inactive ones; status is in the payload).
func Popup(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	templates, err := model.Query[models.Template]().
		WhereEq("user_id", user.ID).
		Latest().Latest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	type item struct {
		ID     int64  `json:"id"`
		Name   string `json:"name"`
		Text   string `json:"text"`
		Status bool   `json:"status"`
	}
	items := make([]item, 0, len(templates))
	for _, t := range templates {
		items = append(items, item{t.ID, t.Name, t.Text, t.Status})
	}
	return web.JSON(map[string]any{"templates": items})
}

// ownTemplate loads the routed template only if it belongs to the signed-in
// user; another customer's template is a 404, not a 403 (as in the PHP app).
func ownTemplate(r *web.Request) (models.Template, error) {
	user := models.CurrentUser(r)
	return model.Query[models.Template]().
		WhereEq("id", r.PathValue("template")).
		WhereEq("user_id", user.ID).
		First(r)
}
