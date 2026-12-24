package conversationmembers

import (
	"fmt"

	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/conversations"
	"app/services/workspaces"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	conv, err := conversations.Join(r, security.CurrentActor(r), id)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/w/%s/c/%d", r.PathValue("ws"), conv.ID))
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	if _, err := conversations.Leave(r, actor, id); err != nil {
		return web.Fail(err)
	}

	path, err := workspaces.GeneralPath(r, &models.Workspace{ID: actor.WorkspaceID, Slug: r.PathValue("ws")})
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(path)
}
