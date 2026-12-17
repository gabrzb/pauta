// Package workspaceexports downloads the superadmin's list of workspaces, as
// filtered, in CSV.
package workspaceexports

import (
	"strings"

	"go.laravel.com/web"

	"app/models"
	"app/services/workspaces"
	"app/support/sheet"
)

func Show(r *web.Request) *web.Response {
	var filters workspaces.OverviewFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	all, err := workspaces.AllOverview(r, user, filters)
	if err != nil {
		return web.Fail(err)
	}
	loc := user.Prefs().Location()

	return sheet.Download("workspaces.csv", []string{"Workspace", "Situação", "Administração", "Convites pendentes", "Criado em"},
		func(yield func([]string, error) bool) {
			for _, ws := range all {
				status := "Ativo"
				if ws.Suspended {
					status = "Suspenso"
				}
				if !yield([]string{ws.Name, status, strings.Join(ws.Admins, ", "), strings.Join(ws.PendingAdmins, ", "), ws.CreatedAt.In(loc).Format("02/01/2006")}, nil) {
					return
				}
			}
		})
}
