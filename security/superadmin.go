package security

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// RequireSuperadmin answers 403 to anyone but a superadmin. It runs behind
// auth.Authenticate.
type RequireSuperadmin struct{}

func (RequireSuperadmin) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.AuthorizeFor(r, models.CurrentUser(r), policies.ManageWorkspaces()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
