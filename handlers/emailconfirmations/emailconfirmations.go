// Package emailconfirmations turns the code by e-mail on and off as the
// signed-in person's second step.
package emailconfirmations

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/identity"
)

type Form struct {
	Enabled         bool   `json:"enabled"`
	CurrentPassword string `json:"current_password"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := security.ConfirmPassword(r, form.CurrentPassword); err != nil {
		return web.Fail(err)
	}
	user, message := models.CurrentUser(r), "Código por e-mail desativado"
	if form.Enabled {
		message = "Código por e-mail ativado"
		err = identity.TurnOnEmail(r, user.ID)
	} else {
		err = identity.TurnOff(r, user.ID, identity.ByEmail)
	}
	if errors.Is(err, identity.ErrLastMethod) {
		return web.Invalid("method", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", message)

	return web.Back()
}
