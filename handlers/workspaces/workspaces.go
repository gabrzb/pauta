// Package workspaces is the superadmin's page: every workspace, who runs it,
// and the form that creates one.
package workspaces

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/access"
	"app/services/workspaces"
)

type NewWorkspace struct {
	Name       string `json:"name"`
	AdminEmail string `json:"admin_email"`
}

func (f *NewWorkspace) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Dê um nome ao workspace."), rule.Min(2), rule.Max(80)),
		rule.Field(&f.AdminEmail, rule.Required.Message("Informe o e-mail do administrador."), rule.Email.Message("E-mail inválido."), rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	var filters workspaces.OverviewFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	page, err := workspaces.Overview(r, models.CurrentUser(r), filters, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Superadmin/Workspaces", inertia.Props{"workspaces": page.WithQueryString(), "filters": filters})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewWorkspace]()
	if err != nil {
		return web.Fail(err)
	}
	if workspaces.Slug(form.Name) == "" {
		return web.Invalid("name", "Use ao menos uma letra ou número no nome.")
	}

	ws, err := workspaces.Create(r, models.CurrentUser(r), strings.Join(strings.Fields(form.Name), " "), form.AdminEmail)
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); ok {
		return web.Invalid("admin_email", elsewhere.Error())
	}
	if errors.Is(err, workspaces.ErrSuperadmin) {
		return web.Invalid("admin_email", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", fmt.Sprintf("Workspace %s criado. Convite enviado a %s", ws.Name, strings.ToLower(form.AdminEmail)))

	return web.Back()
}
