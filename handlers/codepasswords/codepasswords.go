package codepasswords

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
)

type NewPassword struct {
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f, f.Fields()...)
}

func (f *NewPassword) Fields() []validation.FieldRules {
	return []validation.FieldRules{rule.Field(&f.Password,
		rule.Required.Message("Use pelo menos 8 caracteres."),
		rule.Min(8).Message("Use pelo menos 8 caracteres."),
		hash.Password,
		rule.Confirmed.Message("As senhas não conferem."))}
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

func Store(r *web.Request) *web.Response {
	setup, ok := security.PendingPasswordSetup(r)
	if !ok {
		return web.Redirect("/login/code")
	}
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := SetFirst(r, setup.UserID, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Redirect("/login")
	}
	security.Intend(r, "/w/"+setup.Workspace)

	return security.FinishLogin(r, user, false, true)
}

// SetFirst returns nil when the account already has a password, which it keeps.
func SetFirst(ctx context.Context, userID int64, password string) (*models.User, error) {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return nil, err
	}
	set, err := model.Query[models.User]().WhereEq("id", userID).WhereNull("password").Update(ctx, db.Values{"password": hashed})
	if err != nil || set == 0 {
		return nil, err
	}
	user, err := model.Find[models.User](ctx, userID)

	return &user, err
}
