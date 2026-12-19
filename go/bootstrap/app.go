package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/handlers/reseller"
	"app/jobs"
	"app/listeners"
	"app/mailing"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		// Production runs PostgreSQL 18, matching the live PHP app
		// (postgres:// DATABASE_URL); SQLite stays compiled in for local
		// development and tests. MariaDB/MySQL is not used by this app.
		Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		// Platform SMTP transport (MAIL_MAILER=smtp); real sending also
		// requires MAIL_LIVE=true, otherwise mail stays on the log mailer.
		Register: func(app *laravel.Registrar) error {
			app.Mailer("smtp", mailing.SMTPTransportFromEnv(func(k string) string {
				return app.Env().String(k)
			}))
			return nil
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)
	var unread int64
	if user != nil {
		unread, _ = models.UnreadNotificationCount(r, user.ID)
	}
	return inertia.Props{
		"name":                 config.From(r).App.Name,
		"status":               r.Session().Get("status"),
		"auth.user":            user,
		"impersonator":         reseller.ImpersonatorBanner(r),
		"unread_notifications": unread,
	}, nil
}
