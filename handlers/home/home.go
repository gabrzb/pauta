// Package home is where a logged-in user lands: their first workspace, or,
// without one, the page that lets them use an invite or leave. A superadmin
// lands on the list of workspaces.
package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/workspaces"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Superadmin {
		return web.Redirect("/superadmin")
	}
	mine, err := workspaces.ForUser(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(mine) > 0 {
		return web.Redirect("/w/" + mine[0].Slug)
	}
	suspended, err := workspaces.SuspendedFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	names := make([]string, len(suspended))
	for i, ws := range suspended {
		names[i] = ws.Name
	}
	employee, err := workspaces.Employee(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Workspaces/None", inertia.Props{"employee": employee, "suspended": names})
}
