package bootstrap

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/resources"
	"app/routes"
	"app/security"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Session.HTTPOnly = true
			cfg.Session.SameSite = http.SameSiteLaxMode
			if cfg.App.Env == config.Production {
				cfg.Session.Secure = config.SecureAlways
			}

			// No file has a public URL: every download goes through a permission check and a temporary URL.
			delete(cfg.Filesystems.Disks, "public")
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Global.Prepend(security.Headers{})

			m.Web.Append(auth.Session[models.User]{}, security.SessionEpoch{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Register: func(app *laravel.Registrar) error {
			env := app.Env()
			app.Mailer("smtp", mails.SMTP{
				Host:     env.String("MAIL_HOST", "127.0.0.1"),
				Port:     env.Int("MAIL_PORT", 1025),
				Username: env.String("MAIL_USERNAME", ""),
				Password: env.String("MAIL_PASSWORD", ""),
			})

			return nil
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"auth.user": models.CurrentUser(r),
	}, nil
}
