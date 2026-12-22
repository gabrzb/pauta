package setupcodes

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/identity"
	"app/services/setup"
)

type Address struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *Address) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email,
		rule.Required.Message("Digite um e-mail válido."), rule.Email.Message("Digite um e-mail válido."), rule.Max(255)))
}

type Code struct {
	Code string `json:"code"`
}

func (f *Code) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required.Message("Digite o código do e-mail."), rule.Max(6)))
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
		return web.Invalid("email", "Aguarde 60 s para pedir outro código.")
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Código enviado para "+form.Email)

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Code]()
	if err != nil {
		return web.Fail(err)
	}
	err = setup.ConfirmEmail(r, models.CurrentUser(r), form.Code)
	if errors.Is(err, identity.ErrInvalidCode) {
		return web.Invalid("code", "Código incorreto ou expirado. Confira o último e-mail.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/setup")
}
