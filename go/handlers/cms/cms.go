// Package cms serves public site content (pages/blogs/faqs/services/
// testimonials), newsletter signup, contact messages and admin CMS CRUD.
// PHP parity notes: static pages (about/privacy/refund/terms) are cms_items
// type=page; blogs/faqs/services/testimonials are their own types.
package cms

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var validTypes = map[string]bool{
	"page": true, "blog": true, "faq": true, "service": true, "testimonial": true,
}

// Page renders a static page by slug (about-us, privacy, refund, terms…).
func Page(slug string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		item, err := model.Query[models.CMSItem]().
			WhereEq("type", "page").WhereEq("slug", slug).WhereEq("status", true).First(r)
		if err != nil {
			// Not seeded yet: render the shell with the slug as title so the
			// public route never 500s before CMS content lands.
			item = models.CMSItem{Type: "page", Slug: slug, Title: strings.Title(strings.ReplaceAll(slug, "-", " "))}
		}
		return inertia.Render("CmsPage", inertia.Props{"item": item})
	}
}

// List renders a public content list (blogs, faqs, services, testimonials).
func List(itemType, page string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		items, err := model.Query[models.CMSItem]().
			WhereEq("type", itemType).WhereEq("status", true).
			OrderBy("sort_order").Latest("id").
			Paginate(r, r.Page(12))
		if err != nil {
			return web.Fail(err)
		}
		return inertia.Render(page, inertia.Props{"items": items, "type": itemType})
	}
}

// Show renders one blog/service by slug. Blogs also carry their
// approved comments (public store: CommentStore).
func Show(itemType, page string) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		item, err := model.Query[models.CMSItem]().
			WhereEq("type", itemType).WhereEq("slug", r.PathValue("slug")).
			WhereEq("status", true).First(r)
		if err != nil {
			return web.Abort(http.StatusNotFound)
		}
		props := inertia.Props{"item": item}
		if itemType == "blog" {
			comments, err := approvedComments(r, item.ID)
			if err != nil {
				return web.Fail(err)
			}
			props["comments"] = comments
		}
		return inertia.Render(page, props)
	}
}

type NewsletterForm struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *NewsletterForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}

func NewsletterStore(r *web.Request) *web.Response {
	form, err := r.Validate[NewsletterForm]()
	if err != nil {
		return web.Fail(err)
	}
	exists, err := model.Query[models.NewsletterSubscriber]().WhereEq("email", form.Email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		row := models.NewsletterSubscriber{Email: form.Email, Status: "subscribed"}
		if err := model.Create(r, &row); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", "Subscribed to the newsletter.")
	return web.Back()
}

type ContactForm struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (f *ContactForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Subject, rule.Max(255)),
		rule.Field(&f.Message, rule.Required, rule.Max(5000)),
	)
}

// ContactStore stores a contact message as an unpublished cms item
// (PHP `messages` table is write-only; admin reads it here).
func ContactStore(r *web.Request) *web.Response {
	form, err := r.Validate[ContactForm]()
	if err != nil {
		return web.Fail(err)
	}
	body := form.Message + "\n\n— " + form.Name + " <" + form.Email + ">"
	title := form.Subject
	if title == "" {
		title = "Contact message"
	}
	row := models.CMSItem{Type: "message", Slug: fmt.Sprintf("msg-%d", time.Now().UnixNano()), Title: title, Body: &body, Status: false}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Message has been sent.")
	return web.Back()
}

// ---- Admin CMS CRUD ----

func AdminIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	items, err := model.Query[models.CMSItem]().
		Latest().Latest("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	subscribers, _ := model.Query[models.NewsletterSubscriber]().Count(r)
	return inertia.Render("AdminCms", inertia.Props{
		"items": items, "subscribers": subscribers,
	})
}

type ItemForm struct {
	Type      string `json:"type"`
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Excerpt   string `json:"excerpt"`
	SortOrder int64  `json:"sort_order"`
	Status    bool   `json:"status"`
}

func (f *ItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.Max(30)),
		rule.Field(&f.Slug, rule.Max(255)),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Max(100000)),
		rule.Field(&f.Excerpt, rule.Max(1000)),
	)
}

func slugify(s string) string {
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

func AdminStore(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ItemForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !validTypes[form.Type] {
		return web.Back().WithError("type", "Unknown content type.")
	}
	slug := form.Slug
	if slug == "" {
		slug = slugify(form.Title)
	}
	var body, excerpt *string
	if form.Body != "" {
		body = &form.Body
	}
	if form.Excerpt != "" {
		excerpt = &form.Excerpt
	}
	row := models.CMSItem{Type: form.Type, Slug: slug, Title: form.Title,
		Body: body, Excerpt: excerpt, SortOrder: form.SortOrder, Status: form.Status}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Content has been created.")
	return web.Back()
}

func AdminUpdate(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	row, err := model.FromRoute[models.CMSItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ItemForm]()
	if err != nil {
		return web.Fail(err)
	}
	row.Title = form.Title
	if form.Slug != "" {
		row.Slug = form.Slug
	}
	if form.Body != "" {
		row.Body = &form.Body
	}
	if form.Excerpt != "" {
		row.Excerpt = &form.Excerpt
	}
	row.SortOrder = form.SortOrder
	row.Status = form.Status
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Content has been updated.")
	return web.Back()
}

func AdminDestroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminOnly()); err != nil {
		return web.Fail(err)
	}
	row, err := model.FromRoute[models.CMSItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Content has been deleted.")
	return web.Back()
}
