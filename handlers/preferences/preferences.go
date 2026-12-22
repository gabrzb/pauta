// Package preferences is the signed-in person's own settings, the same in every workspace.
package preferences

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/identity"
	"app/services/notifications"
)

type PreferencesForm struct {
	models.Preferences
}

func (f *PreferencesForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Theme, rule.Required, rule.In("claro", "escuro", "sistema")),
		rule.Field(&f.Density, rule.Required, rule.In("compacta", "confortavel")),
		rule.Field(&f.Notify, rule.Required, rule.In("tudo", "mencoes", "nada")),
		rule.Field(&f.QuietFrom, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&f.QuietTo, rule.Required, rule.DateFormat("15:04")),
		rule.Field(&f.Timezone, rule.Required, rule.Timezone),
	)
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Notifications/Preferences", inertia.Props{"security": identity.SecurityOf(models.CurrentUser(r))})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[PreferencesForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := notifications.Save(r, models.CurrentUser(r), form.Preferences); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
