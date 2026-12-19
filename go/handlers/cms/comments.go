package cms

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Blog comments (PHP `comments` table): public store + approved list
// on the blog page; admin moderation lives in handlers/adminpanel.
// New comments start unapproved (status=false) so nothing public
// appears without moderation.

type CommentForm struct {
	Name      string `json:"name"`
	Email     string `json:"email" transform:"lowercase"`
	Comment   string `json:"comment"`
	CommentID *int64 `json:"comment_id"` // parent comment for replies
}

func (f *CommentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Comment, rule.Required, rule.Max(5000)),
	)
}

// CommentStore stores a public comment on the blog named by {slug}.
func CommentStore(r *web.Request) *web.Response {
	blog, err := model.Query[models.CMSItem]().
		WhereEq("type", "blog").WhereEq("slug", r.PathValue("slug")).
		WhereEq("status", true).First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[CommentForm]()
	if err != nil {
		return web.Fail(err)
	}
	var parentID *int64
	if form.CommentID != nil && *form.CommentID > 0 {
		// Reply parent must be an approved comment on this same blog.
		parent, err := model.Query[models.BlogComment]().
			WhereEq("id", *form.CommentID).WhereEq("blog_id", blog.ID).
			WhereEq("status", true).First(r)
		if err != nil {
			return web.Back().WithError("comment_id", "Parent comment not found.")
		}
		parentID = &parent.ID
	}
	row := models.BlogComment{
		BlogID:    blog.ID,
		CommentID: parentID,
		Name:      strings.TrimSpace(form.Name),
		Email:     form.Email,
		Comment:   strings.TrimSpace(form.Comment),
		Status:    false, // pending admin moderation
	}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{
			"success": true, "id": row.ID, "status": "pending",
			"message": "Comment submitted; it will be visible after approval.",
		}).WithStatus(http.StatusCreated)
	}
	inertia.Flash(r, "toast", "Comment submitted; it will be visible after approval.")
	return web.Back()
}

// approvedComments loads the visible comments for one blog, oldest
// first (thread order), capped for the public page.
func approvedComments(r *web.Request, blogID int64) ([]models.BlogComment, error) {
	return model.Query[models.BlogComment]().
		WhereEq("blog_id", blogID).WhereEq("status", true).
		OrderBy("id").Limit(200).Get(r)
}
