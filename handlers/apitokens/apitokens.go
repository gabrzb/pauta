package apitokens

import (
	"cmp"
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/sessions"
	"app/models"
	"app/security"
	"app/services/identity"
)

type NewToken struct {
	sessions.Login
	// Device is what an earlier login on this device returned.
	Device string `json:"device"`
	Name   string `json:"name"`
}

func (f *NewToken) Rules() validation.Rules {
	return validation.For(f, append(f.Login.Fields(),
		rule.Field(&f.Device, rule.Max(100)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)...)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := sessions.Attempt(r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	return Finish(r, user, security.Challenge{
		UserID: user.ID, Purpose: identity.DeviceCode, Name: form.Name, Device: cmp.Or(form.Device, identity.NewDeviceID()),
	}, false)
}

// Finish does for apps what security.FinishLogin does for browsers: it answers
// with a token, or with a challenge when a second step is due.
func Finish(r *web.Request, user *models.User, challenge security.Challenge, byEmail bool) *web.Response {
	if user.Superadmin {
		return web.Invalid("email", "A conta de superadmin não participa das conversas. Entre com a conta que você usa no workspace.")
	}
	methods := identity.Methods(user)
	if user.EmailVerifiedAt == nil {
		challenge.Purpose, methods = identity.EmailCode, []identity.Method{identity.ByEmail}
		if err := identity.SendCode(r, user, identity.EmailCode, ""); err != nil && !errors.Is(err, identity.ErrResendTooSoon) {
			return web.Fail(err)
		}
	} else {
		needed, _, err := security.SecondStep(r, user, challenge.Device, byEmail)
		if err != nil {
			return web.Fail(err)
		}
		if !needed {
			if byEmail {
				if err := identity.TrustDevice(r, user.ID, challenge.Device); err != nil {
					return web.Fail(err)
				}
			}

			return Issue(r, user, challenge.Device, challenge.Name)
		}
	}
	sealed, err := challenge.Seal(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"challenge": sealed, "methods": methods}).WithStatus(http.StatusAccepted)
}

func Destroy(r *web.Request) *web.Response {
	if err := identity.RevokeToken(r, r.BearerToken()); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Issue(r *web.Request, user *models.User, device, name string) *web.Response {
	token, err := identity.IssueToken(r, user, name)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]any{"token": token, "device": device})
}
