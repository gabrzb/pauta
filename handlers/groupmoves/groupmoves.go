// Package groupmoves moves people from one group to another.
package groupmoves

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/services/access"
	"app/services/groups"
)

type Move struct {
	UserIDs []int64 `json:"user_ids"`
	To      int64   `json:"to"`
}

func (f *Move) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserIDs, rule.Required, rule.Max(500)),
		rule.Field(&f.To, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("gid")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Move]()
	if err != nil {
		return web.Fail(err)
	}
	dest, err := groups.Move(r, security.CurrentActor(r), id, form.To, form.UserIDs)
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); ok {
		inertia.Flash(r, "toast", elsewhere.Error())

		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d movido(s) para %s", len(form.UserIDs), dest.Name))

	return web.Back()
}
