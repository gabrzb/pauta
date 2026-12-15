// Package employeecodes e-mails an employee a new AT-XXXXX code.
package employeecodes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/security"
	"app/services/people"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("member")
	if err != nil {
		return web.Fail(err)
	}
	user, err := people.NewCode(r, security.CurrentActor(r), id)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Novo código enviado para "+user.Name)

	return web.Back()
}
