package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// blog_comments mirrors live PHP `comments`: public comment on a blog
// post (cms_items type=blog here), optional parent comment for replies
// (PHP comment_id), status = approved/visible. Public submissions start
// unapproved; admin moderation flips status.
func createBlogCommentsTable(ctx context.Context) error {
	return schema.Create(ctx, "blog_comments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("blog_id").References("cms_items").CascadeOnDelete()
		table.ForeignID("comment_id").Nullable().References("blog_comments").CascadeOnDelete()
		table.String("name")
		table.String("email")
		table.Text("comment")
		table.Boolean("status").Default(false)
		table.Timestamps()
		table.Index("blog_id", "status")
		table.Index("comment_id")
	})
}
