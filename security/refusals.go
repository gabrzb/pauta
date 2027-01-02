package security

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services/access"
)

// RefuseAdmin answers a failed action, and says who already administers another workspace when that is why.
func RefuseAdmin(r *web.Request, err error) *web.Response {
	elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err)
	if !ok {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", elsewhere.Text(r))

	return web.Back()
}
