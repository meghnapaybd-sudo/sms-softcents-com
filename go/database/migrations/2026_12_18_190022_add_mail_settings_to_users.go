package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// PHP users.mail_settings (array cast, SP/SSP SMTP settings) + users.image
// (profile avatar path). mail_settings is JSON text here; the SMTP password
// inside it is a credential — server-side only, never serialized to the
// frontend or logs (models.User.MailSettings has json:"-").
func addMailSettingsToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("mail_settings").Nullable()
		table.String("image").Nullable()
	})
}
