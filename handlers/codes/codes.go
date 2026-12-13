// Package codes sends a new 6-digit code for the login waiting in the session.
package codes

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/identity"
)

func Store(r *web.Request) *web.Response {
	pending, ok := security.PendingLogin(r)
	if !ok {
		return web.RedirectRoute("login")
	}
	// A sign-up for an e-mail that already had an account answers like any other.
	if pending.UserID != 0 {
		user, err := model.Find[models.User](r, pending.UserID)
		if err != nil {
			return web.Fail(err)
		}
		device, _ := security.Device(r)
		err = identity.ResendCode(r, &user, pending.Purpose, device)
		if errors.Is(err, identity.ErrResendTooSoon) {
			return web.Invalid("code", "Aguarde 60 s para pedir outro código.")
		}
		if err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "resent", true)

	return web.Back()
}
