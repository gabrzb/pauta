package memberpasswords

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/policies"
	"app/security"
	"app/services/people"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("member")
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	member, user, err := people.Find(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.AuthorizeFor(r, actor, policies.ManageMember(member)); err != nil {
		return web.Fail(err)
	}

	err = security.SendPasswordLink(r, user.Email)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Link para "+user.Name+" criar uma senha nova enviado por e-mail")

	return web.Back()
}
