package employeecodes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/lang"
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
	inertia.Flash(r, "toast", lang.T(r, "New code sent to %s", user.Name))

	return web.Back()
}
