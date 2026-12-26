package emailconfirmations

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/security"
	"app/services/identity"
)

type Form struct {
	Enabled bool `json:"enabled"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := security.ConfirmPassword(r); err != nil {
		return web.Fail(err)
	}
	user, message := models.CurrentUser(r), "Codes by e-mail turned off"
	if form.Enabled {
		message = "Codes by e-mail turned on"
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
	inertia.Flash(r, "success", lang.T(r, message))

	return web.Back()
}
