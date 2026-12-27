package sessions

import (
	"context"
	"errors"
	"math"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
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
	short := "The password has at least 8 characters."
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message("Enter a valid e-mail, like name@company.com."),
			rule.Email.Message("Enter a valid e-mail, like name@company.com.")),
		rule.Field(&f.Password, rule.Required.Message(short), rule.Min(8).Message(short), hash.Password),
	)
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
	// TrimStrings and the lowercase transform normalize the e-mail, so
	// " Ana@X.com" and "ana@x.com" share one counter.
	throttle := identity.ThrottleLogin(form.Email, r.IPNetwork())
	left, wait, err := throttle.Reserve(r)
	if err != nil {
		return web.Fail(err)
	}
	if wait > 0 {
		return web.Invalid("password", lockedMessage(r, wait))
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		if err := throttle.Failed(r); err != nil {
			return web.Fail(err)
		}
		if left == 0 {
			return web.Invalid("password", lockedMessage(r, identity.LoginLockout))
		}

		return web.Invalid("password", lang.T(r, "Wrong password. %d tries left before a 15 min lock.", left))
	}
	if err := throttle.Succeeded(r); err != nil {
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

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}

func lockedMessage(ctx context.Context, wait time.Duration) string {
	return lang.T(ctx, "Too many tries. Try again in %d min.", int(math.Ceil(wait.Minutes())))
}
