// Package workspaceadmins invites people to run a workspace and cancels the invites.
package workspaceadmins

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/access"
	"app/services/workspaces"
)

type NewAdmin struct {
	Email string `json:"email"`
}

func (f *NewAdmin) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email,
		rule.Required.Message("Informe o e-mail do administrador."), rule.Email.Message("E-mail inválido."), rule.Max(255)))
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
		return web.Invalid("email", elsewhere.Error())
	}
	if errors.Is(err, workspaces.ErrSuperadmin) || errors.Is(err, workspaces.ErrSuspended) {
		return web.Invalid("email", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Convite enviado a "+strings.ToLower(form.Email))

	return web.Back()
}

// Destroy cancels the invites of an e-mail that hasn't accepted yet.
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
		inertia.Flash(r, "success", "Convite de "+strings.ToLower(form.Email)+" cancelado")
	} else {
		inertia.Flash(r, "toast", "Este convite já foi aceito, cancelado ou venceu.")
	}

	return web.Back()
}
