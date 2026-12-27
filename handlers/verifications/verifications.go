package verifications

import (
	"cmp"
	"errors"
	"regexp"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/security"
	"app/services/access"
	"app/services/identity"
	"app/services/workspaces"
)

// wrongCode depends only on the method the person tried, never on what the
// account has on.
var (
	wrongCode = map[identity.Method]string{
		identity.ByEmail:         "Wrong or expired code. Check the last e-mail.",
		identity.ByAuthenticator: "Wrong or expired code. Check the current code in the app.",
		identity.ByKey:           "Wrong key. Check it and try again.",
		identity.ByRecovery:      "Wrong or already used code. Try another one from your list.",
	}
	sixDigits = regexp.MustCompile(`^[0-9]{6}$`)
)

type Confirm struct {
	Method identity.Method `json:"method"`
	Code   string          `json:"code"`
}

func (f *Confirm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Method, rule.In(identity.ByEmail, identity.ByAuthenticator, identity.ByKey, identity.ByRecovery)))
}

func Show(r *web.Request) *web.Response {
	pending, ok := security.PendingLogin(r)
	if !ok {
		return web.RedirectRoute("login")
	}

	methods := []identity.Method{identity.ByEmail}
	if pending.Purpose == identity.DeviceCode {
		user, err := model.Find[models.User](r, pending.UserID)
		if err != nil {
			return web.Fail(err)
		}
		methods = identity.Methods(&user)
		if len(identity.RecoveryCodes(&user)) > 0 {
			methods = append(methods, identity.ByRecovery)
		}
	}

	return inertia.Render("Auth/Verify", inertia.Props{
		"email": pending.Email, "purpose": pending.Purpose, "invite": pending.Invite,
		"methods": methods, "method": methods[0], "emailed": pending.SentAt != 0,
	})
}

func Store(r *web.Request) *web.Response {
	pending, ok := security.PendingLogin(r)
	if !ok {
		return web.RedirectRoute("login")
	}
	form, err := r.Validate[Confirm]()
	if err != nil {
		return web.Fail(err)
	}

	method := cmp.Or(form.Method, identity.ByEmail)
	if (method == identity.ByEmail || method == identity.ByAuthenticator) && !sixDigits.MatchString(form.Code) {
		return web.Invalid("code", wrongCode[method])
	}

	device, newCookie := security.Device(r)
	err = identity.ConfirmLogin(r, pending.UserID, pending.Purpose, method, device, form.Code)
	if errors.Is(err, identity.ErrInvalidCode) {
		return web.Invalid("code", wrongCode[method])
	}
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return web.Fail(tooMany.On("code", lang.T(r, "Too many tries. Try again in :seconds s.")))
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Find[models.User](r, pending.UserID)
	if err != nil {
		return web.Fail(err)
	}
	if pending.Purpose == identity.EmailCode {
		if err := identity.MarkEmailVerified(r, &user); err != nil {
			return web.Fail(err)
		}
	}
	if err := identity.TrustDevice(r, user.ID, device); err != nil {
		return web.Fail(err)
	}
	if err := security.LogIn(r, &user, pending.Remember); err != nil {
		return web.Fail(err)
	}

	res := security.RedirectHome(r, &user)
	if pending.Invite != "" {
		ws, err := workspaces.Accept(r, &user, pending.Invite)
		_, elsewhere := errors.AsType[*access.AdministersElsewhere](err)
		switch {
		case err == nil:
			path, err := workspaces.GeneralPath(r, ws)
			if err != nil {
				return web.Fail(err)
			}
			res = web.Redirect(path)
		case !errors.Is(err, workspaces.ErrInvalidInvite) && !elsewhere:
			return web.Fail(err)
		}
	}
	if newCookie != nil {
		res.WithCookie(newCookie)
	}

	return res
}
