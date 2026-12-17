package sociallogin

import (
	"errors"

	"go.laravel.com/auth/social"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/security"
	"app/services/identity"
	"app/services/workspaces"
)

func Redirect(r *web.Request) *web.Response {
	security.RememberThroughRedirect(r, r.URL.Query().Get("remember") == "1")

	return social.Redirect(r, social.Provider(r.PathValue("provider")))
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if errors.Is(err, social.ErrDenied) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	mayCreate, err := workspaces.MaySignUp(r, security.IntendedInvite(r), profile.VerifiedEmail())
	if err != nil {
		return web.Fail(err)
	}
	if !mayCreate {
		// Google vouches for the e-mail, so an invite sent to it is enough without its link.
		if mayCreate, err = workspaces.Invited(r, profile.VerifiedEmail()); err != nil {
			return web.Fail(err)
		}
	}
	user, err := identity.UserFromProfile(r, profile, mayCreate)
	if errors.Is(err, identity.ErrSignUpClosed) {
		inertia.Flash(r, "error", err.Error())

		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		inertia.Flash(r, "error", "Não conseguimos confirmar seu e-mail com o Google. Entre com e-mail e senha.")

		return web.RedirectRoute("login")
	}

	// The provider already checked who this is, so this browser is trusted.
	device, newCookie := security.Device(r)
	if err := identity.TrustDevice(r, user.ID, device); err != nil {
		return web.Fail(err)
	}
	if err := security.LogIn(r, user, security.RememberedChoice(r)); err != nil {
		return web.Fail(err)
	}

	res := security.RedirectHome(r, user)
	if newCookie != nil {
		res.WithCookie(newCookie)
	}

	return res
}
