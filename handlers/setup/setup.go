package setup

import (
	"errors"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/platform"
	"app/services/setup"
)

type Account struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Account) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Informe nome e sobrenome."), rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required.Message("Digite um e-mail válido."), rule.Email.Message("Digite um e-mail válido."), rule.Max(255)),
		rule.Field(&f.Password,
			rule.Required.Message("Use pelo menos 8 caracteres."), rule.Min(8).Message("Use pelo menos 8 caracteres."), hash.Password),
	)
}

func Show(r *web.Request) *web.Response {
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	user, err := setup.Superadmin(r)
	if err != nil {
		return web.Fail(err)
	}
	step, wanted := string(setup.Next(settings, user)), r.URL.Query().Get("etapa")
	switch {
	case step == string(setup.Confirm) && wanted == "servidor":
		step = string(setup.Mail)
	case step == string(setup.Ready) && (wanted == "aparencia" || wanted == "workspace"):
		step = wanted
	}
	settings.Name = new(platform.Name(r, settings))
	email := ""
	if user != nil {
		email = user.Email
	}

	return inertia.Render("Setup", inertia.Props{"step": step, "email": email, "settings": settings})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Account]()
	if err != nil {
		return web.Fail(err)
	}
	if len(strings.Fields(form.Name)) < 2 {
		return web.Invalid("name", "Informe nome e sobrenome.")
	}
	user, err := setup.CreateSuperadmin(r, strings.Join(strings.Fields(form.Name), " "), form.Email, form.Password)
	switch {
	case errors.Is(err, setup.ErrEmailTaken):
		return web.Invalid("email", err.Error())
	case errors.Is(err, setup.ErrStarted):
		return web.Redirect("/setup")
	case err != nil:
		return web.Fail(err)
	}
	if err := security.LogIn(r, user, false); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/setup")
}

func Update(r *web.Request) *web.Response {
	err := setup.Finish(r, models.CurrentUser(r))
	if errors.Is(err, setup.ErrUnfinished) {
		return web.Redirect("/setup")
	}
	if err != nil {
		return web.Fail(err)
	}
	security.CloseSetup(r)

	return web.Redirect("/superadmin")
}
