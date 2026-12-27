package authenticators

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/security"
	"app/services/identity"
	"app/services/platform"
)

type Confirm struct {
	Code string `json:"code"`
}

func Store(r *web.Request) *web.Response {
	if err := security.ConfirmPassword(r); err != nil {
		return web.Fail(err)
	}
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}
	setup, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}
	if setup == nil {
		return web.Back()
	}
	// Laravel's own address has APP_NAME, not the name the superadmin picked.
	inertia.Flash(r, "authenticator", inertia.Props{
		"secret": setup.Secret(), "uri": identity.TOTPURI(platform.Name(r, settings), models.CurrentUser(r).Email, setup.Secret()),
	})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Confirm]()
	if err != nil {
		return web.Fail(err)
	}
	setup, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}
	if setup == nil {
		return web.Invalid("code", "This setup expired. Start again.")
	}
	if err := auth.ConfirmTwoFactor(r, form.Code); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "recoveryCodes", identity.RecoveryCodes(models.CurrentUser(r)))
	inertia.Flash(r, "success", lang.T(r, "Authenticator turned on"))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := security.ConfirmPassword(r); err != nil {
		return web.Fail(err)
	}
	err := identity.TurnOff(r, models.CurrentUser(r).ID, identity.ByAuthenticator)
	if errors.Is(err, identity.ErrLastMethod) {
		return web.Invalid("method", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Authenticator removed"))

	return web.Back()
}
