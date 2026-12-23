package apiservers

import (
	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/services/platform"
)

// Show lets an app check that an address is a Pauta server, before any login.
func Show(r *web.Request) *web.Response {
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	cfg := config.From(r).Broadcasting
	conn := cfg.Connections[cfg.Connection]

	return web.JSON(map[string]any{
		"product": "pauta", "name": platform.Name(r, settings), "logo": platform.LogoPath(settings),
		"realtime": map[string]string{"key": conn.Key, "url": conn.URL},
	})
}
