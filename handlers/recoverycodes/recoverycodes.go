package recoverycodes

import (
	"go.laravel.com/auth"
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
	if err := auth.RegenerateRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "recoveryCodes", identity.RecoveryCodes(models.CurrentUser(r)))
	inertia.Flash(r, "success", lang.T(r, "Recovery codes created"))

	return web.Back()
}
