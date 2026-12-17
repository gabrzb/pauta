package verifications

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/access"
	"app/services/identity"
	"app/services/workspaces"
)

const wrongCode = "Código incorreto ou expirado. Confira o último e-mail."

type Confirm struct {
	Code string `json:"code"`
}

func (f *Confirm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required.Message(wrongCode), rule.Regex(`^[0-9]{6}$`).Message(wrongCode)))
}

func Show(r *web.Request) *web.Response {
	pending, ok := security.PendingLogin(r)
	if !ok {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Auth/Verify", inertia.Props{"email": pending.Email, "purpose": pending.Purpose, "invite": pending.Invite})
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

	device, newCookie := security.Device(r)
	err = identity.ConfirmCode(r, pending.UserID, pending.Purpose, device, form.Code)
	if errors.Is(err, identity.ErrInvalidCode) {
		return web.Invalid("code", wrongCode)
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
	// The code reached the owner's inbox from this browser: trust it.
	if err := identity.TrustDevice(r, user.ID, device); err != nil {
		return web.Fail(err)
	}
	if err := security.LogIn(r, &user, pending.Remember); err != nil {
		return web.Fail(err)
	}

	res := security.RedirectHome(r, &user)
	// A sign-up that came from an invite lands in the workspace; an invite that
	// went stale meanwhile leaves the person on its page, which says so.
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
