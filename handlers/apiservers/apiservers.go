package apiservers

import "go.laravel.com/web"

// Show lets the app check that an address is a Pauta server, before any login.
func Show(r *web.Request) *web.Response {
	return web.JSON(map[string]string{"product": "pauta"})
}
