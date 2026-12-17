// Package auditlogs is the superadmin's "Histórico" page.
package auditlogs

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/platform"
)

type Filters struct {
	Workspace int64 `json:"workspace"`
}

type workspace struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Index(r *web.Request) *web.Response {
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	actions, err := platform.History(r, models.CurrentUser(r), filters.Workspace, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	all, err := db.Table("workspaces").Select("id", "name").OrderBy("name").OrderBy("id").Get[workspace](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Superadmin/History", inertia.Props{
		"actions": actions.WithQueryString(), "workspaces": all, "workspace": filters.Workspace,
	})
}
