package loginkeys

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/security"
	"app/services/identity"
)

func Store(r *web.Request) *web.Response {
	if err := security.ConfirmPassword(r); err != nil {
		return web.Fail(err)
	}
	key, err := identity.IssueLoginKey(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "key", key)
	inertia.Flash(r, "success", lang.T(r, "Key created"))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := security.ConfirmPassword(r); err != nil {
		return web.Fail(err)
	}
	err := identity.TurnOff(r, models.CurrentUser(r).ID, identity.ByKey)
	if errors.Is(err, identity.ErrLastMethod) {
		return web.Invalid("method", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Key removed"))

	return web.Back()
}
