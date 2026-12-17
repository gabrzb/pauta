// Package workspacesuspensions suspends a workspace and lifts the suspension.
package workspacesuspensions

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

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
	inertia.Flash(r, "success", "Workspace "+ws.Name+" suspenso")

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
	inertia.Flash(r, "success", "Workspace "+ws.Name+" reativado")

	return web.Back()
}
