// Package auditlogexports downloads the history, as filtered, in CSV.
package auditlogexports

import (
	"go.laravel.com/web"

	"app/handlers/auditlogs"
	"app/models"
	"app/services/platform"
	"app/support/sheet"
)

func Show(r *web.Request) *web.Response {
	_, filters, err := auditlogs.Filters(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	lines, err := platform.AllHistory(r, user, filters)
	if err != nil {
		return web.Fail(err)
	}
	loc := user.Prefs().Location()

	return sheet.Download("historico.csv", []string{"Quando", "Quem", "Superadmin", "O que fez", "Workspace"},
		func(yield func([]string, error) bool) {
			for line, err := range lines {
				superadmin := "Não"
				if line.Superadmin {
					superadmin = "Sim"
				}
				if !yield([]string{line.CreatedAt.In(loc).Format("02/01/2006 15:04"), line.Actor, superadmin, line.Description, line.Workspace}, err) {
					return
				}
			}
		})
}
