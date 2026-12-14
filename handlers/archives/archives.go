// Package archives archives a channel and restores it.
package archives

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/security"
	"app/services/conversations"
	"app/services/workspaces"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	conv, err := conversations.Archive(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("#%s arquivado", *conv.Name))
	general, err := workspaces.GeneralChannelID(r, actor.WorkspaceID)
	if err != nil || general == conv.ID {
		return web.Redirect("/w/" + r.PathValue("ws"))
	}

	return web.Redirect(fmt.Sprintf("/w/%s/c/%d", r.PathValue("ws"), general))
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	conv, err := conversations.Restore(r, security.CurrentActor(r), id)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", fmt.Sprintf("#%s restaurado", *conv.Name))

	return web.Back()
}
