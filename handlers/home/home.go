// Package home is where a logged-in user lands: their first workspace, or,
// without one, the page that lets them create one, use an invite or leave.
package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/workspaces"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	mine, err := workspaces.ForUser(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(mine) > 0 {
		return web.Redirect("/w/" + mine[0].Slug)
	}
	employee, err := workspaces.Employee(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Workspaces/None", inertia.Props{"employee": employee})
}
