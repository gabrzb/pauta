package auditlogexports

import (
	"go.laravel.com/web"

	"app/handlers/auditlogs"
	"app/lang"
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

	return sheet.Download(lang.T(r, "history.csv"), []string{lang.T(r, "When"), lang.T(r, "Who"), "Superadmin", lang.T(r, "What they did"), "Workspace"},
		func(yield func([]string, error) bool) {
			for line, err := range lines {
				superadmin := lang.T(r, "No")
				if line.Superadmin {
					superadmin = lang.T(r, "Yes")
				}
				if !yield([]string{line.CreatedAt.In(loc).Format("02/01/2006 15:04"), line.Actor, superadmin, line.Description, line.Workspace}, err) {
					return
				}
			}
		})
}
