package bootstrap

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/lang"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/resources"
	"app/routes"
	"app/security"
	"app/services"
	"app/services/platform"
)

func Options() laravel.Options {
	var proxies []string

	return laravel.Options{
		Routes: laravel.Routes{
			Web:       routes.Web,
			API:       routes.API,
			APIPrefix: "/api/v1",
			Channels:  routes.Channels,
			Health:    "/up",
		},
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Session.HTTPOnly = true
			cfg.Session.SameSite = http.SameSiteLaxMode
			if cfg.App.Env == config.Production {
				cfg.Session.Secure = config.SecureAlways
			}

			delete(cfg.Filesystems.Disks, "public")
			proxies = env.List("TRUSTED_PROXIES")
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if len(proxies) > 0 {
				m.TrustedProxies = proxies
			}
			m.Global.Prepend(security.Headers{})

			m.Web.Append(security.OldLinks{}, auth.Session[models.User]{}, security.SessionEpoch{}, security.Language{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			}, web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
				inertia.ViewData(r, "lang", lang.Tag(lang.Of(r)))

				return next(r)
			}))
		},
		Register: func(app *laravel.Registrar) error {
			env := app.Env()
			app.Mailer("smtp", platform.Mailer{Default: mails.SMTP{
				Host:     env.String("MAIL_HOST", "127.0.0.1"),
				Port:     env.Int("MAIL_PORT", 1025),
				Username: env.String("MAIL_USERNAME", ""),
				Password: env.String("MAIL_PASSWORD", ""),
			}})

			return nil
		},
		Errors: web.Errors{Render: security.TranslateErrors},
		Views:  resources.Views,

		Translations: lang.Files,
		Users:        []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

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
	settings, err := platform.Settings(r)
	if err != nil {
		return nil, err
	}
	name, logo := platform.Name(r, settings), platform.LogoPath(settings)
	icon := head.Icon{Href: "/favicon.svg", Type: "image/svg+xml"}
	if logo != "" {
		icon = head.Icon{Href: logo, Type: "image/png"}
	}
	head.Merge(r, head.Head{TitleTemplate: "%s · " + name, Icons: []head.Icon{icon}})

	return inertia.Props{
		"platform": inertia.Props{
			"name": name, "logo": logo,
			"maxFileMb": settings.MaxFileMB, "inviteDays": settings.InviteDays, "codeDays": settings.CodeDays,
		},
		"language": inertia.Props{
			"tag": lang.Tag(lang.Of(r)), "own": lang.Own(r), "general": lang.General(r),
		},
		"status":    r.Session().Get("status"),
		"auth.user": models.CurrentUser(r),
	}, nil
}
