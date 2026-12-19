package adminpanel

// Website Settings content pages (PHP admin/blogs, admin/faqs,
// admin/services, admin/testimonials) as separate list/create/edit
// pages per module instead of the combined /admin/cms form. All four
// reuse cms_items (type blog/faq/service/testimonial), so the public
// site keeps reading the same rows.

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// websiteKind describes one Website Settings module: its cms_items
// type, URL base, page names and field labels (PHP wording).
type websiteKind struct {
	Type       string
	Base       string // /admin/blogs …
	ListPage   string
	CreatePage string
	EditPage   string
	Title      string // Manage Blogs …
	Singular   string // Blog …
	TitleLabel string // Title / Question / Client Name
	BodyLabel  string // Description / Answer / Review
	ExcerptLbl string
	HasSlug    bool
}

var websiteKinds = map[string]websiteKind{
	"blog": {
		Type: "blog", Base: "/admin/blogs",
		ListPage: "AdminBlogs", CreatePage: "AdminBlogCreate", EditPage: "AdminBlogEdit",
		Title: "Manage Blogs", Singular: "Blog",
		TitleLabel: "Title", BodyLabel: "Description", ExcerptLbl: "Excerpt / Meta Description",
		HasSlug: true,
	},
	"faq": {
		Type: "faq", Base: "/admin/faqs",
		ListPage: "AdminFaqs", CreatePage: "AdminFaqCreate", EditPage: "AdminFaqEdit",
		Title: "Manage FAQs", Singular: "FAQ",
		TitleLabel: "Question", BodyLabel: "Answer", ExcerptLbl: "Short note (optional)",
	},
	"service": {
		Type: "service", Base: "/admin/services",
		ListPage: "AdminServices", CreatePage: "AdminServiceCreate", EditPage: "AdminServiceEdit",
		Title: "Services", Singular: "Service",
		TitleLabel: "Title", BodyLabel: "Description", ExcerptLbl: "Excerpt",
		HasSlug: true,
	},
	"testimonial": {
		Type: "testimonial", Base: "/admin/testimonials",
		ListPage: "AdminTestimonials", CreatePage: "AdminTestimonialCreate", EditPage: "AdminTestimonialEdit",
		Title: "Testimonials", Singular: "Testimonial",
		TitleLabel: "Client Name", BodyLabel: "Review", ExcerptLbl: "Satisfy About / Stars",
	},
}

func (k websiteKind) props() map[string]any {
	return map[string]any{
		"type": k.Type, "base": k.Base, "title": k.Title, "singular": k.Singular,
		"title_label": k.TitleLabel, "body_label": k.BodyLabel,
		"excerpt_label": k.ExcerptLbl, "has_slug": k.HasSlug,
	}
}

type websiteFilters struct {
	Search string `json:"search"`
	Status string `json:"status"` // "", "0", "1"
}

// WebsiteList renders one module's list page (search + status filter).
func WebsiteList(kind string) func(*web.Request) *web.Response {
	k := websiteKinds[kind]
	return func(r *web.Request) *web.Response {
		filters, err := r.Query[websiteFilters]()
		if err != nil {
			return web.Fail(err)
		}
		query := model.Query[models.CMSItem]().WhereEq("type", k.Type)
		if filters.Status == "0" || filters.Status == "1" {
			query = query.WhereEq("status", filters.Status == "1")
		}
		if search := strings.TrimSpace(filters.Search); search != "" {
			pattern := "%" + search + "%"
			query = query.WhereGroup(func(q *model.Builder[models.CMSItem]) *model.Builder[models.CMSItem] {
				return q.WhereLike("title", pattern, false).
					OrWhereLike("slug", pattern, false).
					OrWhereLike("body", pattern, false)
			})
		}
		items, err := query.OrderBy("sort_order").Latest("id").Paginate(r, r.Page(20))
		if err != nil {
			return web.Fail(err)
		}
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"success": true, "items": items})
		}
		return inertia.Render(k.ListPage, inertia.Props{
			"kind": k.props(), "items": items,
			"search": filters.Search, "status": filters.Status,
		})
	}
}

// WebsiteCreatePage renders one module's create page.
func WebsiteCreatePage(kind string) func(*web.Request) *web.Response {
	k := websiteKinds[kind]
	return func(r *web.Request) *web.Response {
		return inertia.Render(k.CreatePage, inertia.Props{"kind": k.props()})
	}
}

// WebsiteEditPage renders one module's edit page for one item.
func WebsiteEditPage(kind string) func(*web.Request) *web.Response {
	k := websiteKinds[kind]
	return func(r *web.Request) *web.Response {
		item, fail := websiteItemFromRoute(r, k)
		if fail != nil {
			return fail
		}
		return inertia.Render(k.EditPage, inertia.Props{
			"kind": k.props(), "item": item,
		})
	}
}

func websiteItemFromRoute(r *web.Request, k websiteKind) (models.CMSItem, *web.Response) {
	item, err := model.FromRoute[models.CMSItem](r, "item")
	if err != nil {
		return item, web.Fail(err)
	}
	if item.Type != k.Type {
		return item, web.Abort(http.StatusNotFound)
	}
	return item, nil
}

type websiteForm struct {
	Title     string `json:"title"`
	Slug      string `json:"slug"`
	Excerpt   string `json:"excerpt"`
	Body      string `json:"body"`
	Image     string `json:"image"` // stored path or URL, as in cms_items.image
	SortOrder int64  `json:"sort_order"`
	Status    string `json:"status"` // "1" published / "0" draft
	// PHP blog/testimonial fields.
	MetaTitle       string `json:"meta_title"`
	MetaDescription string `json:"meta_description"`
	Tags            string `json:"tags"`
	SatisfyAbout    string `json:"satisfy_about"`
	Star            int64  `json:"star"`
}

func (f *websiteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Max(255)),
		rule.Field(&f.Excerpt, rule.Max(1000)),
		rule.Field(&f.Body, rule.Max(100000)),
		rule.Field(&f.Image, rule.Max(500)),
		rule.Field(&f.Status, rule.Max(10)),
		rule.Field(&f.MetaTitle, rule.Max(255)),
		rule.Field(&f.MetaDescription, rule.Max(2000)),
		rule.Field(&f.Tags, rule.Max(2000)),
		rule.Field(&f.SatisfyAbout, rule.Max(255)),
	)
}

// websiteSlugify mirrors handlers/cms slug rules for public URLs.
func websiteSlugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, c := range s {
		switch {
		case c >= 'a' && c <= 'z' || c >= '0' && c <= '9':
			b.WriteRune(c)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// uniqueWebsiteSlug returns a slug free within the module, suffixing
// -2, -3, … on collision (cms_items has unique(type, slug)).
func uniqueWebsiteSlug(r *web.Request, k websiteKind, base string, excludeID int64) (string, error) {
	if base == "" {
		base = k.Type + "-" + strconv.FormatInt(time.Now().Unix(), 10)
	}
	slug := base
	for i := 2; ; i++ {
		query := model.Query[models.CMSItem]().
			WhereEq("type", k.Type).WhereEq("slug", slug)
		if excludeID != 0 {
			query = query.Where("id", "!=", excludeID)
		}
		exists, err := query.Exists(r)
		if err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
		slug = base + "-" + strconv.Itoa(i)
	}
}

func applyWebsiteForm(r *web.Request, k websiteKind, item *models.CMSItem, form *websiteForm) *web.Response {
	slug := websiteSlugify(form.Slug)
	if slug == "" {
		slug = websiteSlugify(form.Title)
	}
	unique, err := uniqueWebsiteSlug(r, k, slug, item.ID)
	if err != nil {
		return web.Fail(err)
	}
	item.Type = k.Type
	item.Title = strings.TrimSpace(form.Title)
	item.Slug = unique
	item.SortOrder = form.SortOrder
	item.Status = form.Status != "0" && !strings.EqualFold(form.Status, "false")
	item.Star = form.Star
	if item.Star < 0 {
		item.Star = 0
	}
	if item.Star > 5 {
		item.Star = 5
	}
	for _, field := range []struct {
		value string
		dest  **string
	}{
		{form.Body, &item.Body},
		{form.Excerpt, &item.Excerpt},
		{form.Image, &item.Image},
		{form.MetaTitle, &item.MetaTitle},
		{form.MetaDescription, &item.MetaDescription},
		{form.Tags, &item.Tags},
		{form.SatisfyAbout, &item.SatisfyAbout},
	} {
		if value := strings.TrimSpace(field.value); value != "" {
			*field.dest = &value
		} else {
			*field.dest = nil
		}
	}
	return nil
}

// WebsiteStore creates one item in the module.
func WebsiteStore(kind string) func(*web.Request) *web.Response {
	k := websiteKinds[kind]
	return func(r *web.Request) *web.Response {
		form, err := r.Validate[websiteForm]()
		if err != nil {
			return web.Fail(err)
		}
		item := models.CMSItem{}
		if resp := applyWebsiteForm(r, k, &item, &form); resp != nil {
			return resp
		}
		if err := model.Create(r, &item); err != nil {
			return web.Fail(err)
		}
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"success": true, "item": item}).WithStatus(http.StatusCreated)
		}
		inertia.Flash(r, "toast", k.Singular+" created: "+item.Title)
		return web.Redirect(k.Base)
	}
}

// WebsiteUpdate saves one item's edit form.
func WebsiteUpdate(kind string) func(*web.Request) *web.Response {
	k := websiteKinds[kind]
	return func(r *web.Request) *web.Response {
		item, fail := websiteItemFromRoute(r, k)
		if fail != nil {
			return fail
		}
		form, err := r.Validate[websiteForm]()
		if err != nil {
			return web.Fail(err)
		}
		if resp := applyWebsiteForm(r, k, &item, &form); resp != nil {
			return resp
		}
		if err := model.Save(r, &item); err != nil {
			return web.Fail(err)
		}
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"success": true, "item": item})
		}
		inertia.Flash(r, "toast", k.Singular+" updated: "+item.Title)
		return web.Redirect(k.Base)
	}
}

// WebsiteStatus toggles published/draft (PHP {module}/status/{id}).
func WebsiteStatus(kind string) func(*web.Request) *web.Response {
	k := websiteKinds[kind]
	return func(r *web.Request) *web.Response {
		item, fail := websiteItemFromRoute(r, k)
		if fail != nil {
			return fail
		}
		form, err := r.Validate[statusForm]()
		if err != nil {
			return web.Fail(err)
		}
		if form.Status != nil {
			item.Status = *form.Status
		} else {
			item.Status = !item.Status
		}
		if err := model.Save(r, &item); err != nil {
			return web.Fail(err)
		}
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"success": true, "status": item.Status})
		}
		inertia.Flash(r, "toast", k.Singular+" status changed.")
		return web.Back()
	}
}

// WebsiteDestroy deletes one item in the module.
func WebsiteDestroy(kind string) func(*web.Request) *web.Response {
	k := websiteKinds[kind]
	return func(r *web.Request) *web.Response {
		item, fail := websiteItemFromRoute(r, k)
		if fail != nil {
			return fail
		}
		if err := model.Delete(r, &item); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", k.Singular+" deleted.")
		return web.Back()
	}
}

// WebsiteDeleteAll deletes the selected items, scoped to the module.
func WebsiteDeleteAll(kind string) func(*web.Request) *web.Response {
	k := websiteKinds[kind]
	return func(r *web.Request) *web.Response {
		form, err := r.Validate[idsForm]()
		if err != nil {
			return web.Fail(err)
		}
		if len(form.IDs) == 0 {
			if r.ExpectsJSON() {
				return web.JSON(map[string]any{"success": false, "message": "No items selected."}).
					WithStatus(http.StatusBadRequest)
			}
			return web.Back().WithError("ids", "Nothing selected.")
		}
		if _, err := model.Query[models.CMSItem]().
			WhereEq("type", k.Type).WhereIn("id", form.IDs).Delete(r); err != nil {
			return web.Fail(err)
		}
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"success": true, "message": "Selected items removed successfully."})
		}
		inertia.Flash(r, "toast", "Selected "+k.Singular+" items deleted.")
		return web.Back()
	}
}
