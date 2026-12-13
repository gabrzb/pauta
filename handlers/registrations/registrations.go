package registrations

import (
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/services/identity"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Informe nome e sobrenome."), rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required.Message("Digite um e-mail válido."),
			rule.Email.Message("Digite um e-mail válido."),
			rule.Max(255)),
		rule.Field(&f.Password,
			rule.Required.Message("Use pelo menos 8 caracteres."),
			rule.Min(8).Message("Use pelo menos 8 caracteres."),
			hash.Password),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}
	if len(strings.Fields(form.Name)) < 2 {
		return web.Invalid("name", "Informe nome e sobrenome.")
	}

	user, err := identity.Register(r, strings.Join(strings.Fields(form.Name), " "), form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	pending := security.Pending{Email: form.Email, Purpose: identity.EmailCode}
	if user != nil {
		pending.UserID = user.ID
	}
	security.StartPending(r, pending)

	return web.Redirect("/verificar")
}
