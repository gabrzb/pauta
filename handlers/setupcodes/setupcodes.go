package setupcodes

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/rules"
	"app/services/identity"
	"app/services/setup"
)

type Address struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *Address) Rules() validation.Rules {
	return validation.For(f, rules.Email(&f.Email))
}

type Code struct {
	Code string `json:"code"`
}

func (f *Code) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required.Message("Enter the code from the e-mail."), rule.Max(6)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Address]()
	if err != nil {
		return web.Fail(err)
	}
	err = setup.SendCode(r, models.CurrentUser(r), form.Email)
	switch {
	case errors.Is(err, setup.ErrEmailTaken):
		return web.Invalid("email", err.Error())
	case errors.Is(err, identity.ErrResendTooSoon):
		return web.Invalid("email", "Wait 60 s to ask for another code.")
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Code sent to %s", form.Email))

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Code]()
	if err != nil {
		return web.Fail(err)
	}
	err = setup.ConfirmEmail(r, models.CurrentUser(r), form.Code)
	if errors.Is(err, identity.ErrInvalidCode) {
		return web.Invalid("code", "Wrong or expired code. Check the last e-mail.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/setup")
}
