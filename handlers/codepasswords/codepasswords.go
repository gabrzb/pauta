// Package codepasswords is the step after a first access code: the person
// chooses their password, and logs in with e-mail and password from then on.
package codepasswords

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/identity"
)

type NewPassword struct {
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password,
		rule.Required.Message("Use pelo menos 8 caracteres."),
		rule.Min(8).Message("Use pelo menos 8 caracteres."),
		hash.Password,
		rule.Confirmed.Message("As senhas não conferem.")))
}

func Create(r *web.Request) *web.Response {
	setup, ok := security.PendingPasswordSetup(r)
	if !ok {
		return web.Redirect("/login/code")
	}
	user, err := model.Find[models.User](r, setup.UserID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/SetPassword", inertia.Props{"email": user.Email})
}

// Store sets the password, trusts this device (the code proved the e-mail)
// and logs in. It only fills an empty password: it never replaces one.
func Store(r *web.Request) *web.Response {
	setup, ok := security.PendingPasswordSetup(r)
	if !ok {
		return web.Redirect("/login/code")
	}
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	set, err := model.Query[models.User]().WhereEq("id", setup.UserID).WhereNull("password").Update(r, db.Values{"password": hashed})
	if err != nil {
		return web.Fail(err)
	}
	if set == 0 {
		return web.Redirect("/login")
	}
	user, err := model.Find[models.User](r, setup.UserID)
	if err != nil {
		return web.Fail(err)
	}
	device, cookie := security.Device(r)
	if err := identity.TrustDevice(r, user.ID, device); err != nil {
		return web.Fail(err)
	}
	if err := security.LogIn(r, &user, false); err != nil {
		return web.Fail(err)
	}
	res := web.Redirect("/w/" + setup.Workspace)
	if cookie != nil {
		res.WithCookie(cookie)
	}

	return res
}
