package passwords

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/security"
	"app/services/identity"
	"app/services/platform"
)

const expiredLink = "Este link expirou ou já foi usado. Peça um novo."

type ForgotPassword struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email,
		rule.Required.Message("Digite um e-mail válido."),
		rule.Email.Message("Digite um e-mail válido.")))
}

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required.Message(expiredLink)),
		rule.Field(&f.Email, rule.Required.Message(expiredLink)),
		rule.Field(&f.Password,
			rule.Required.Message("Use pelo menos 8 caracteres."),
			rule.Min(8).Message("Use pelo menos 8 caracteres."),
			hash.Password,
			rule.Confirmed.Message("As senhas não conferem.")),
	)
}

// Store e-mails a reset link. The answer is the same whether or not the
// e-mail has an account.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	err = auth.SendResetLinkWith(r, form.Email, func(ctx context.Context, user *models.User, link string) error {
		brand, err := platform.Brand(ctx)
		if err != nil {
			return err
		}

		return mail.To(user).Queue(ctx, mails.ResetPassword{Brand: brand, Link: link})
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "sent", form.Email)

	return web.Back()
}

func Edit(r *web.Request) *web.Response {
	token, email := r.PathValue("token"), r.URL.Query().Get("email")

	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/ResetPassword", inertia.Props{"token": token, "email": email, "valid": user != nil})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	previous, err := auth.ValidateResetToken[models.User](r, form.Email, form.Token)
	if err != nil {
		return web.Fail(err)
	}
	if previous == nil {
		return web.Invalid("password", expiredLink)
	}
	if hash.Check(form.Password, previous.AuthPassword()) {
		return web.Invalid("password", "Use uma senha diferente da anterior.")
	}

	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := identity.InvalidateSessions(r, user.ID); err != nil {
		return web.Fail(err)
	}
	r.Session().Regenerate()
	// Someone resetting from a session of their own account keeps it.
	if current := models.CurrentUser(r); current != nil && current.ID == user.ID {
		// Reloaded: the new epoch and remember token go into this session.
		fresh, err := model.Find[models.User](r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		if err := security.LogIn(r, &fresh, r.CookieValue("remember_web") != ""); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "reset", true)

	return web.Back()
}
