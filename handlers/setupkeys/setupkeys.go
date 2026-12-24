package setupkeys

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/identity"
)

func Store(r *web.Request) *web.Response {
	key, err := identity.IssueLoginKey(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "key", key)

	return web.Redirect("/setup")
}
