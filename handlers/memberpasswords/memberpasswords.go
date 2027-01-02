package memberpasswords

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/lang"
	"app/policies"
	"app/security"
	"app/services/access"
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
	if err := access.Audit(r, actor, "password_link.sent", "workspace_member", member.ID, nil); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.T(r, "Link for %s to create a new password sent by e-mail", user.Name))

	return web.Back()
}
