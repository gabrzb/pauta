package apireactions

import (
	"go.laravel.com/web"

	"app/handlers/reactions"
)

// Store adds the reaction, or takes it back when the user already had it.
func Store(r *web.Request) *web.Response {
	if err := reactions.Toggle(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
