package apicodes

import (
	"cmp"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/codelogins"
	"app/handlers/codepasswords"
	"app/security"
	"app/services/identity"
)

type CodeLogin struct {
	codelogins.CodeLogin
	Device string `json:"device"`
	Name   string `json:"name"`
}

func (f *CodeLogin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Device, rule.Max(100)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

type FirstPassword struct {
	codepasswords.NewPassword
	Setup string `json:"setup"`
}

func (f *FirstPassword) Rules() validation.Rules {
	return validation.For(f, f.NewPassword.Fields()...)
}

// Store logs in with an access code. Someone still without a password gets a
// setup to create it with, instead of a token.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CodeLogin]()
	if err != nil {
		return web.Fail(err)
	}
	_, user, err := codelogins.Redeem(r, form.Code)
	if err != nil {
		return web.Fail(err)
	}
	challenge := security.Challenge{
		UserID: user.ID, Purpose: identity.DeviceCode, Name: form.Name, Device: cmp.Or(form.Device, identity.NewDeviceID()),
	}
	if user.Password != nil {
		return apitokens.Finish(r, user, challenge, true)
	}
	setup, err := challenge.SealSetup(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"setup": setup, "email": user.Email}).WithStatus(http.StatusAccepted)
}

// Update creates the first password, which logs the device in.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[FirstPassword]()
	if err != nil {
		return web.Fail(err)
	}
	challenge, err := security.OpenSetup(r, form.Setup)
	if err != nil {
		return web.Invalid("setup", "O tempo para criar a senha acabou. Peça outro código ao seu responsável.")
	}
	user, err := codepasswords.SetFirst(r, challenge.UserID, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("setup", "Esta conta já tem senha. Entre com seu e-mail e senha.")
	}

	return apitokens.Finish(r, user, *challenge, true)
}
