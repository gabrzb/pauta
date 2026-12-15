package workspaces

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/workspaces"
)

type NewWorkspace struct {
	Name     string   `json:"name"`
	Channels []string `json:"channels"`
	Emails   []string `json:"emails"`
}

func (f *NewWorkspace) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Dê um nome ao workspace."), rule.Min(2), rule.Max(80)),
		rule.Field(&f.Channels, rule.Max(20), rule.Each(
			rule.Regex(`^[a-z0-9-]{2,40}$`).Message("Use de 2 a 40 letras minúsculas, números ou hífens."),
			rule.Distinct.Message("Esse canal já está na lista."),
		)),
		rule.Field(&f.Emails, rule.Max(50), rule.Each(rule.Email.Message("E-mail inválido."), rule.Max(255))),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewWorkspace]()
	if err != nil {
		return web.Fail(err)
	}
	if workspaces.Slug(form.Name) == "" {
		return web.Invalid("name", "Use ao menos uma letra ou número no nome.")
	}

	ws, err := workspaces.Create(r, models.CurrentUser(r), strings.Join(strings.Fields(form.Name), " "), form.Channels, form.Emails)
	if err != nil {
		return web.Fail(err)
	}

	path, err := workspaces.GeneralPath(r, ws)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(path)
}
