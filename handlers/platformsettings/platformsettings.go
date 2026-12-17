// Package platformsettings is the superadmin's "Geral" page: the platform's
// name, who may sign up and the limits every workspace follows.
package platformsettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/platform"
)

type Form struct {
	Name       string `json:"name"`
	InviteOnly bool   `json:"invite_only"`
	MaxFileMB  int    `json:"max_file_mb"`
	InviteDays int    `json:"invite_days"`
	CodeDays   int    `json:"code_days"`
	// StorageGB is empty for no limit.
	StorageGB *int `json:"storage_gb"`
}

func (f *Form) Rules() validation.Rules {
	const size, days, space = "Use um número de 1 a 100.", "Use um número de 1 a 30.", "Use um número a partir de 1, ou deixe vazio."

	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Dê um nome à plataforma."), rule.Max(40).Message("Use até 40 caracteres.")),
		rule.Field(&f.MaxFileMB, rule.Required.Message(size), rule.Between(1, 100).Message(size)),
		rule.Field(&f.InviteDays, rule.Required.Message(days), rule.Between(1, 30).Message(days)),
		rule.Field(&f.CodeDays, rule.Required.Message(days), rule.Between(1, 30).Message(days)),
		rule.Field(&f.StorageGB, rule.Between(1, 1_000_000).Message(space)),
	)
}

func Edit(r *web.Request) *web.Response {
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	settings.Name = new(platform.Name(r, settings))

	return inertia.Render("Superadmin/Settings", inertia.Props{"settings": settings})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := platform.SaveGeneral(r, models.CurrentUser(r), platform.General(form)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Alterações salvas")

	return web.Back()
}
