// Package codes sends a new 6-digit code for the login waiting in the session.
package codes

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/identity"
)

const tooSoon = "Aguarde 60 s para pedir outro código."

func Store(r *web.Request) *web.Response {
	pending, ok := security.PendingLogin(r)
	if !ok {
		return web.RedirectRoute("login")
	}
	if !pending.CanResend(r) {
		return web.Invalid("code", tooSoon)
	}

	if pending.UserID == 0 {
		// A sign-up for an e-mail that already had an account answers like
		// any other, down to the cap of 10 codes an hour (1 sent + 9 resends).
		if _, err := rate.Attempt(r, "codes:taken:"+pending.Email, rate.PerHour(9)); err != nil {
			if _, over := errors.AsType[*rate.TooManyAttemptsError](err); over {
				return web.Invalid("code", tooSoon)
			}
			return web.Fail(err)
		}
	} else {
		user, err := model.Find[models.User](r, pending.UserID)
		if err != nil {
			return web.Fail(err)
		}
		if pending.Purpose == identity.DeviceCode && !user.TwoFactorEmail {
			return web.Invalid("code", "Esta conta não usa código por e-mail.")
		}
		device, _ := security.Device(r)
		err = identity.ResendCode(r, &user, pending.Purpose, device)
		if errors.Is(err, identity.ErrResendTooSoon) {
			return web.Invalid("code", tooSoon)
		}
		if err != nil {
			return web.Fail(err)
		}
	}
	security.CodeResent(r, pending)
	inertia.Flash(r, "resent", true)

	return web.Back()
}
