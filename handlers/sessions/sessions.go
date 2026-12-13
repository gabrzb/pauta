package sessions

import (
	"errors"
	"fmt"
	"math"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/identity"
)

const (
	lockout     = 15 * time.Minute
	maxAttempts = 5
)

// loginLimit allows 5 failed logins per e-mail and per IP within 15 minutes.
var loginLimit = rate.Per(maxAttempts, lockout)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	short := "A senha tem pelo menos 8 caracteres."
	return validation.For(f,
		rule.Field(&f.Email,
			rule.Required.Message("Digite um e-mail válido, como nome@empresa.com.br."),
			rule.Email.Message("Digite um e-mail válido, como nome@empresa.com.br.")),
		rule.Field(&f.Password, rule.Required.Message(short), rule.Min(8).Message(short), hash.Password),
	)
}

func Create(r *web.Request) *web.Response {
	google := config.From(r).Social.Google

	return inertia.Render("Auth/Login", inertia.Props{"google": google != nil && google.ClientID != ""})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	// TrimStrings and the lowercase transform normalize the e-mail, so
	// " Ana@X.com" and "ana@x.com" share one counter.
	keys := []string{"login:email:" + form.Email, "login:ip:" + r.IP()}

	if wait, err := lockedFor(r, keys); err != nil {
		return web.Fail(err)
	} else if wait > 0 {
		return web.Invalid("password", lockedMessage(wait))
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		left, err := fail(r, keys)
		if err != nil {
			return web.Fail(err)
		}
		if left == 0 {
			return web.Invalid("password", lockedMessage(lockout))
		}

		return web.Invalid("password", fmt.Sprintf("Senha incorreta. Restam %d tentativas antes do bloqueio por 15 min.", left))
	}
	if err := rate.Clear(r, keys[0]); err != nil {
		return web.Fail(err)
	}

	if user.EmailVerifiedAt == nil {
		security.StartPending(r, security.Pending{UserID: user.ID, Email: user.Email, Purpose: identity.EmailCode})
		if err := identity.SendCode(r, user, identity.EmailCode, ""); err != nil && !errors.Is(err, identity.ErrResendTooSoon) {
			return web.Fail(err)
		}

		return web.Redirect("/verificar")
	}

	device, newCookie := security.Device(r)
	trusted, err := identity.DeviceTrusted(r, user.ID, device)
	if err != nil {
		return web.Fail(err)
	}
	if !trusted {
		security.StartPending(r, security.Pending{UserID: user.ID, Email: user.Email, Purpose: identity.DeviceCode})
		if err := identity.SendCode(r, user, identity.DeviceCode, device); err != nil && !errors.Is(err, identity.ErrResendTooSoon) {
			return web.Fail(err)
		}
		res := web.Redirect("/verificar")
		if newCookie != nil {
			res.WithCookie(newCookie)
		}

		return res
	}

	if err := security.LogIn(r, user); err != nil {
		return web.Fail(err)
	}

	return security.RedirectHome(r)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}

// lockedFor returns how long the login stays blocked for any of keys.
func lockedFor(r *web.Request, keys []string) (time.Duration, error) {
	var wait time.Duration
	for _, key := range keys {
		until, locked, err := cache.Get[time.Time](r, "lock:"+key)
		if err != nil {
			return 0, err
		}
		if locked {
			wait = max(wait, until.Sub(date.Now(r)))
		}
	}

	return wait, nil
}

// fail counts a failed login against every key and returns how many tries
// are left. A key with none left stays locked for the full 15 minutes: the
// token bucket alone would give one try back every 3 minutes.
func fail(r *web.Request, keys []string) (int, error) {
	left := maxAttempts
	for _, key := range keys {
		if err := rate.Hit(r, key, loginLimit); err != nil {
			return 0, err
		}
		quota, err := rate.Check(r, key, loginLimit)
		if _, over := errors.AsType[*rate.TooManyAttemptsError](err); over {
			quota.Remaining = 0
		} else if err != nil {
			return 0, err
		}
		if quota.Remaining == 0 {
			if err := cache.Put(r, "lock:"+key, date.Now(r).Add(lockout), lockout); err != nil {
				return 0, err
			}
		}
		left = min(left, quota.Remaining)
	}

	return left, nil
}

func lockedMessage(wait time.Duration) string {
	return fmt.Sprintf("Muitas tentativas. Tente de novo em %d min.", int(math.Ceil(wait.Minutes())))
}
