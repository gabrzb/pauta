// Package authenticators is the authenticator app the signed-in person may use
// as their second step.
package authenticators

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/identity"
	"app/services/platform"
)

// secretKey holds the secret in the session until a code proves the app has it.
const secretKey = "auth.totp"

type Form struct {
	CurrentPassword string `json:"current_password"`
}

type Confirm struct {
	Code string `json:"code"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := security.ConfirmPassword(r, form.CurrentPassword); err != nil {
		return web.Fail(err)
	}
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	secret := identity.NewTOTPSecret()
	r.Session().Put(secretKey, secret)
	inertia.Flash(r, "authenticator", inertia.Props{
		"secret": secret, "uri": identity.TOTPURI(platform.Name(r, settings), models.CurrentUser(r).Email, secret),
	})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Confirm]()
	if err != nil {
		return web.Fail(err)
	}
	secret, ok := r.Session().Value[string](secretKey)
	if !ok {
		return web.Invalid("code", "Esta configuração expirou. Comece de novo.")
	}
	err = identity.EnableAuthenticator(r, models.CurrentUser(r), secret, form.Code)
	if errors.Is(err, identity.ErrInvalidCode) {
		return web.Invalid("code", "Código incorreto. Confira o código atual no aplicativo.")
	}
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Forget(secretKey)
	inertia.Flash(r, "success", "Autenticador ativado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := security.ConfirmPassword(r, form.CurrentPassword); err != nil {
		return web.Fail(err)
	}
	err = identity.TurnOff(r, models.CurrentUser(r).ID, identity.ByAuthenticator)
	if errors.Is(err, identity.ErrLastMethod) {
		return web.Invalid("method", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Autenticador removido")

	return web.Back()
}
