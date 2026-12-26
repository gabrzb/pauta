package sociallogin

import (
	"errors"

	"go.laravel.com/auth/social"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/lang"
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
		if mayCreate, err = workspaces.Invited(r, profile.VerifiedEmail()); err != nil {
			return web.Fail(err)
		}
	}
	user, err := identity.UserFromProfile(r, profile, mayCreate)
	if errors.Is(err, identity.ErrSignUpClosed) {
		inertia.Flash(r, "error", lang.T(r, err.Error()))

		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		inertia.Flash(r, "error", lang.T(r, "We couldn't confirm your e-mail with Google. Log in with your e-mail and password."))

		return web.RedirectRoute("login")
	}

	return security.FinishLogin(r, user, security.RememberedChoice(r), true)
}
