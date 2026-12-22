package codepreviews

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/codelogins"
	"app/services/identity"
	"app/services/workspaces"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[codelogins.CodeLogin]()
	if err != nil {
		return web.Fail(err)
	}
	if err := codelogins.Attempt(r); err != nil {
		return web.Fail(err)
	}
	code, err := identity.FindAccessCode(r, form.Code)
	if err := codelogins.Refusal(err); err != nil {
		return web.Fail(err)
	}
	if err := identity.ClearAccessCodeAttempts(r, r.IP()); err != nil {
		return web.Fail(err)
	}
	preview, err := workspaces.PreviewCode(r, code)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "preview", preview)

	return web.Back()
}
