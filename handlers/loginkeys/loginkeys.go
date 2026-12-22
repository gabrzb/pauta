// Package loginkeys is the generated key the signed-in person may use as
// their second step.
package loginkeys

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/identity"
)

type Form struct {
	CurrentPassword string `json:"current_password"`
}

// Store shows the new key once; the one before stops working.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := security.ConfirmPassword(r, form.CurrentPassword); err != nil {
		return web.Fail(err)
	}
	key, err := identity.IssueLoginKey(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "key", key)
	inertia.Flash(r, "success", "Chave gerada")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := security.ConfirmPassword(r, form.CurrentPassword); err != nil {
		return web.Fail(err)
	}
	err = identity.TurnOff(r, models.CurrentUser(r).ID, identity.ByKey)
	if errors.Is(err, identity.ErrLastMethod) {
		return web.Invalid("method", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Chave removida")

	return web.Back()
}
