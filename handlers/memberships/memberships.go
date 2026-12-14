package memberships

import (
	"errors"
	"net/url"

	"go.laravel.com/web"

	"app/models"
	"app/services/workspaces"
)

// Store accepts the invite in the route, making the user a member.
func Store(r *web.Request) *web.Response {
	ws, err := workspaces.Accept(r, models.CurrentUser(r), r.PathValue("code"))
	if errors.Is(err, workspaces.ErrInvalidInvite) {
		return web.Redirect("/convite/" + url.PathEscape(r.PathValue("code")))
	}
	if err != nil {
		return web.Fail(err)
	}

	path, err := workspaces.GeneralPath(r, ws)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(path)
}
