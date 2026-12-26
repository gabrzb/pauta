package workspaceadmins

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/rules"
	"app/services/access"
	"app/services/workspaces"
)

type NewAdmin struct {
	Email string `json:"email"`
}

func (f *NewAdmin) Rules() validation.Rules {
	return validation.For(f, rules.AdminEmail(&f.Email))
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewAdmin]()
	if err != nil {
		return web.Fail(err)
	}
	ws, err := model.Find[models.Workspace](r, id)
	if err != nil {
		return web.Fail(err)
	}

	err = workspaces.InviteAdmin(r, &ws, models.CurrentUser(r), form.Email)
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); ok {
		return web.Invalid("email", elsewhere.Text(r))
	}
	if errors.Is(err, workspaces.ErrSuperadmin) || errors.Is(err, workspaces.ErrSuspended) {
		return web.Invalid("email", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Invite sent to %s", strings.ToLower(form.Email)))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewAdmin]()
	if err != nil {
		return web.Fail(err)
	}
	canceled, err := workspaces.CancelAdminInvite(r, models.CurrentUser(r), id, form.Email)
	if err != nil {
		return web.Fail(err)
	}
	if canceled {
		inertia.Flash(r, "success", lang.T(r, "Invite to %s canceled", strings.ToLower(form.Email)))
	} else {
		inertia.Flash(r, "toast", lang.T(r, "This invite was already accepted, was canceled or expired."))
	}

	return web.Back()
}
