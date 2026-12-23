package apichallenges

import (
	"errors"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/verifications"
	"app/models"
	"app/security"
	"app/services/identity"
)

const expired = "O tempo para confirmar acabou. Entre de novo com sua senha."

type Confirm struct {
	verifications.Confirm
	Challenge string `json:"challenge"`
}

type Resend struct {
	Challenge string `json:"challenge"`
}

// Store sends the challenge's code by e-mail again.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Resend]()
	if err != nil {
		return web.Fail(err)
	}
	challenge, err := security.OpenChallenge(r, form.Challenge)
	if err != nil {
		return web.Invalid("challenge", expired)
	}
	user, err := model.Find[models.User](r, challenge.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if challenge.Purpose == identity.DeviceCode && !user.TwoFactorEmail {
		return web.Invalid("code", "Esta conta não usa código por e-mail.")
	}
	err = identity.ResendCode(r, &user, challenge.Purpose, challenge.Device)
	if errors.Is(err, identity.ErrResendTooSoon) {
		return web.Invalid("code", "Aguarde 60 s para pedir outro código.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Update answers the challenge, which logs the device in.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Confirm]()
	if err != nil {
		return web.Fail(err)
	}
	challenge, err := security.OpenChallenge(r, form.Challenge)
	if err != nil {
		return web.Invalid("challenge", expired)
	}
	user, err := form.User(r, challenge.UserID, challenge.Purpose, challenge.Device)
	if err != nil {
		return web.Fail(err)
	}

	return apitokens.Issue(r, user, challenge.Device, challenge.Name)
}
