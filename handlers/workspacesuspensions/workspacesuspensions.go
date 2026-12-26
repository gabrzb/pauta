package workspacesuspensions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services/workspaces"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	ws, err := workspaces.Suspend(r, models.CurrentUser(r), id)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Workspace %s suspended", ws.Name))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	ws, err := workspaces.Reactivate(r, models.CurrentUser(r), id)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Workspace %s reactivated", ws.Name))

	return web.Back()
}
