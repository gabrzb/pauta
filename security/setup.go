package security

import (
	"go.laravel.com/web"

	"app/services/setup"
)

const installerKey = "setup.installer"

// Setup lets in only the browser that opened the install's link, and nobody
// once the install is done. Everything else gets the 404 of an unknown page.
type Setup struct{}

func (Setup) Handle(r *web.Request, next web.Next) *web.Response {
	open, err := setup.Open(r)
	if err != nil {
		return web.Fail(err)
	}
	if !open {
		return web.Abort(404)
	}

	token := r.URL.Query().Get("token")
	if token == "" {
		if installer, _ := r.Session().Value[bool](installerKey); !installer {
			return web.Abort(404)
		}

		return next(r)
	}
	if !setup.Matches(r, token) {
		return web.Abort(404)
	}
	// Opening the link again picks the install up where it stopped.
	user, err := setup.Superadmin(r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		r.Session().Regenerate()
	} else if err := LogIn(r, user, false); err != nil {
		return web.Fail(err)
	}
	r.Session().Put(installerKey, true)

	return web.Redirect("/setup")
}

func CloseSetup(r *web.Request) {
	r.Session().Forget(installerKey)
}
