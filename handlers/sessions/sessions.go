package sessions

import (
	"errors"
	"fmt"
	"math"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/identity"
	"app/services/platform"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f, f.Fields()...)
}

func (f *Login) Fields() []validation.FieldRules {
	short := "A senha tem pelo menos 8 caracteres."
	return []validation.FieldRules{
		rule.Field(&f.Email,
			rule.Required.Message("Digite um e-mail válido, como nome@empresa.com.br."),
			rule.Email.Message("Digite um e-mail válido, como nome@empresa.com.br.")),
		rule.Field(&f.Password, rule.Required.Message(short), rule.Min(8).Message(short), hash.Password),
	}
}

func Create(r *web.Request) *web.Response {
	google := config.From(r).Social.Google
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/Login", inertia.Props{
		"google": google != nil && google.ClientID != "", "signup": !settings.InviteOnly,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := Attempt(r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if user.EmailVerifiedAt == nil {
		security.StartPending(r, security.Pending{UserID: user.ID, Email: user.Email, Purpose: identity.EmailCode, Remember: form.Remember}, true)
		if err := identity.SendCode(r, user, identity.EmailCode, ""); err != nil && !errors.Is(err, identity.ErrResendTooSoon) {
			return web.Fail(err)
		}

		return web.Redirect("/verify")
	}

	return security.FinishLogin(r, user, form.Remember, false)
}

// Attempt checks the password under the lockout that browsers and apps share.
func Attempt(r *web.Request, email, password string) (*models.User, error) {
	// TrimStrings and the lowercase transform normalize the e-mail, so
	// " Ana@X.com" and "ana@x.com" share one counter.
	throttle := identity.ThrottleLogin(email, r.IP())
	left, wait, err := throttle.Reserve(r)
	if err != nil {
		return nil, err
	}
	if wait > 0 {
		return nil, passwordError(lockedMessage(wait))
	}

	user, err := auth.Validate[models.User](r, email, password)
	if err != nil {
		return nil, err
	}
	if user == nil {
		if err := throttle.Failed(r); err != nil {
			return nil, err
		}
		if left == 0 {
			return nil, passwordError(lockedMessage(identity.LoginLockout))
		}

		return nil, passwordError(fmt.Sprintf("Senha incorreta. Restam %d tentativas antes do bloqueio por 15 min.", left))
	}

	return user, throttle.Succeeded(r)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}

func lockedMessage(wait time.Duration) string {
	return fmt.Sprintf("Muitas tentativas. Tente de novo em %d min.", int(math.Ceil(wait.Minutes())))
}

func passwordError(message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: "password", Messages: []string{message}}}}
}
