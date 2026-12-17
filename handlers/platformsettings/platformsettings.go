// Package platformsettings is the superadmin's "Geral" page: the platform's
// name, who may sign up and the limits every workspace follows.
package platformsettings

import (
	"cmp"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services/platform"
)

func Edit(r *web.Request) *web.Response {
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	settings.Name = cmp.Or(settings.Name, &config.From(r).App.Name)

	return inertia.Render("Superadmin/Settings", inertia.Props{"settings": settings})
}
