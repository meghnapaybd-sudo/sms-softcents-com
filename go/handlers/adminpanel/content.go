package adminpanel

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// ---------- Admin blog comments (PHP Admin\SoftcentsCommentController) ----------

type commentFilters struct {
	Search string `json:"search"`
	Status string `json:"status"` // "", "approved", "pending"
	BlogID int64  `json:"blog_id"`
}

// Comments lists blog comments for moderation (newest first),
// filterable by blog and approval state (PHP blogs/comments/{id}).
func Comments(r *web.Request) *web.Response {
	filters, err := r.Query[commentFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.BlogComment]().With("blog")
	if filters.BlogID > 0 {
		query = query.WhereEq("blog_id", filters.BlogID)
	}
	switch filters.Status {
	case "approved":
		query = query.WhereEq("status", true)
	case "pending":
		query = query.WhereEq("status", false)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.BlogComment]) *model.Builder[models.BlogComment] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("comment", pattern, false)
		})
	}
	comments, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	pending, err := model.Query[models.BlogComment]().WhereEq("status", false).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminComments", inertia.Props{
		"comments": comments, "pending": pending,
		"search": filters.Search, "status": filters.Status, "blog_id": filters.BlogID,
	})
}

// CommentToggleStatus approves/unapproves one comment.
func CommentToggleStatus(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.BlogComment](r, "comment")
	if err != nil {
		return web.Fail(err)
	}
	row.Status = !row.Status
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "status": row.Status})
	}
	inertia.Flash(r, "toast", "Comment status changed.")
	return web.Back()
}

func CommentDestroy(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.BlogComment](r, "comment")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Comment deleted.")
	return web.Back()
}

func CommentDeleteAll(r *web.Request) *web.Response {
	return deleteAll[models.BlogComment](r, "comment")
}

// ---------- Admin newsletters (PHP Admin\SoftcentsNewsletterController) ----------

// Newsletters lists subscribers (PHP index; signup is public).
func Newsletters(r *web.Request) *web.Response {
	filters, err := r.Query[currencyFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.NewsletterSubscriber]()
	if search := strings.TrimSpace(filters.Search); search != "" {
		query = query.WhereLike("email", "%"+search+"%", false)
	}
	subscribers, err := query.Latest().Latest("id").Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	total, err := model.Query[models.NewsletterSubscriber]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminNewsletters", inertia.Props{
		"subscribers": subscribers, "total": total, "search": filters.Search,
	})
}

func NewsletterDestroy(r *web.Request) *web.Response {
	row, err := model.FromRoute[models.NewsletterSubscriber](r, "newsletter")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Subscriber deleted.")
	return web.Back()
}

func NewsletterDeleteAll(r *web.Request) *web.Response {
	return deleteAll[models.NewsletterSubscriber](r, "subscriber")
}

// ---------- Admin contact messages (PHP `messages` table) ----------
//
// Contact-form submissions are stored as cms_items type=message
// (handlers/cms.ContactStore); this is their admin inbox. Status
// true on the row means read/handled here (public store writes false).

// ContactMessages lists contact-form submissions, newest first.
func ContactMessages(r *web.Request) *web.Response {
	filters, err := r.Query[commentFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.CMSItem]().WhereEq("type", "message")
	switch filters.Status {
	case "read":
		query = query.WhereEq("status", true)
	case "unread":
		query = query.WhereEq("status", false)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.CMSItem]) *model.Builder[models.CMSItem] {
			return q.WhereLike("title", pattern, false).OrWhereLike("body", pattern, false)
		})
	}
	messages, err := query.Latest().Latest("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	unread, err := model.Query[models.CMSItem]().
		WhereEq("type", "message").WhereEq("status", false).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("AdminContactMessages", inertia.Props{
		"messages": messages, "unread": unread,
		"search": filters.Search, "status": filters.Status,
	})
}

func contactMessageFromRoute(r *web.Request) (models.CMSItem, *web.Response) {
	row, err := model.FromRoute[models.CMSItem](r, "message")
	if err != nil {
		return row, web.Fail(err)
	}
	if row.Type != "message" {
		return row, web.Abort(http.StatusNotFound)
	}
	return row, nil
}

// ContactMessageMarkRead marks one submission read/handled.
func ContactMessageMarkRead(r *web.Request) *web.Response {
	row, fail := contactMessageFromRoute(r)
	if fail != nil {
		return fail
	}
	row.Status = true
	if err := model.Save(r, &row); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true})
	}
	return web.Back()
}

func ContactMessageDestroy(r *web.Request) *web.Response {
	row, fail := contactMessageFromRoute(r)
	if fail != nil {
		return fail
	}
	if err := model.Delete(r, &row); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Contact message deleted.")
	return web.Back()
}

func ContactMessageDeleteAll(r *web.Request) *web.Response {
	form, err := r.Validate[idsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.IDs) == 0 {
		if r.ExpectsJSON() {
			return web.JSON(map[string]any{"success": false, "message": "No items selected."}).
				WithStatus(http.StatusBadRequest)
		}
		return web.Back().WithError("ids", "No message selected.")
	}
	// Scoped to contact messages only, never other CMS content.
	if _, err := model.Query[models.CMSItem]().
		WhereEq("type", "message").WhereIn("id", form.IDs).Delete(r); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "message": "Selected messages removed successfully."})
	}
	inertia.Flash(r, "toast", "Selected messages deleted.")
	return web.Back()
}

// deleteAll is the shared PHP deleteAll(ids) shape for admin lists.
func deleteAll[T any](r *web.Request, label string) *web.Response {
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
	if _, err := model.Query[T]().WhereIn("id", form.IDs).Delete(r); err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"success": true, "message": "Selected " + label + "s removed successfully."})
	}
	inertia.Flash(r, "toast", "Selected "+label+"s deleted.")
	return web.Back()
}
