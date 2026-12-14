package invites

import (
	"errors"
	"net/url"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/workspaces"
)

func Show(r *web.Request) *web.Response {
	code := r.PathValue("code")
	user := models.CurrentUser(r)
	preview, err := workspaces.Find(r, code, user)
	if errors.Is(err, workspaces.ErrInvalidInvite) {
		return inertia.Render("Workspaces/Invite", inertia.Props{"invite": nil})
	}
	if err != nil {
		return web.Fail(err)
	}

	invite := inertia.Props{
		"code":      code,
		"workspace": preview.Workspace,
		"initials":  preview.Workspace.Initials(),
		"inviter":   preview.Inviter,
		"members":   preview.Members,
		"channels":  preview.Channels,
	}
	if user == nil {
		security.Intend(r, "/convite/"+url.PathEscape(code))
	} else {
		invite["role"] = workspaces.RoleFor(&preview.Workspace, user)
	}

	return inertia.Render("Workspaces/Invite", inertia.Props{"invite": invite})
}
