// Package securitysettings is a superadmin's own second step: they have no
// workspace, so no preferences page to find it in.
package securitysettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/identity"
)

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Superadmin/Security", inertia.Props{"security": identity.SecurityOf(models.CurrentUser(r))})
}
