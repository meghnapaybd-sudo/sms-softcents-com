package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Admin panel parity (Sophia: old admin panel fields must all exist):
// blog SEO meta + tags, testimonial satisfy-about/stars (PHP
// website-setting blogs/testimonials forms), and user address +
// low-balance alert threshold (PHP admin users create/edit form).
func addAdminParityColumns(ctx context.Context) error {
	if err := schema.Alter(ctx, "cms_items", func(table *schema.Blueprint) {
		table.String("meta_title").Nullable()
		table.Text("meta_description").Nullable()
		table.Text("tags").Nullable()
		table.String("satisfy_about").Nullable()
		table.BigInteger("star").Default(0)
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("address").Nullable()
		table.BigInteger("low_blnc_alrt_paisa").Default(0)
	})
}
