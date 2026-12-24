package archives

import (
	"fmt"

	"go.laravel.com/inertia"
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
	actor := security.CurrentActor(r)
	conv, err := conversations.Archive(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("#%s arquivado", *conv.Name))
	path, err := workspaces.GeneralPath(r, &models.Workspace{ID: actor.WorkspaceID, Slug: r.PathValue("ws")})
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(path)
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
