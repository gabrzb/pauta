package workspaces

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/rules"
	"app/services/access"
	"app/services/workspaces"
)

type NewWorkspace struct {
	Name       string `json:"name"`
	AdminEmail string `json:"admin_email"`
}

func (f *NewWorkspace) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Give the workspace a name."), rule.Min(2), rule.Max(80)),
		rules.AdminEmail(&f.AdminEmail),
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
		return web.Invalid("name", "Use at least one letter or number in the name.")
	}

	ws, err := workspaces.Create(r, models.CurrentUser(r), strings.Join(strings.Fields(form.Name), " "), form.AdminEmail)
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); ok {
		return web.Invalid("admin_email", elsewhere.Text(r))
	}
	if errors.Is(err, workspaces.ErrSuperadmin) {
		return web.Invalid("admin_email", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Workspace %s created. Invite sent to %s", ws.Name, strings.ToLower(form.AdminEmail)))

	return web.Back()
}
