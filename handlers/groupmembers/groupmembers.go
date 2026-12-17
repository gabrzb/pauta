// Package groupmembers puts people in a group and takes them out.
package groupmembers

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/security"
	"app/services/access"
	"app/services/groups"
)

type Selection struct {
	UserIDs []int64 `json:"user_ids"`
	// Notify sends each person taken out a DM ("Avisar por mensagem direta").
	Notify bool `json:"notify"`
}

func (f *Selection) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserIDs, rule.Required, rule.Max(500)))
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("gid")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Selection]()
	if err != nil {
		return web.Fail(err)
	}
	group, err := groups.AddMembers(r, security.CurrentActor(r), id, form.UserIDs)
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); ok {
		inertia.Flash(r, "toast", elsewhere.Error())

		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d adicionada(s) a %s", len(form.UserIDs), group.Name))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("gid")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Selection]()
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	members, err := groups.Members(r, actor, id, form.UserIDs)
	if err != nil {
		return web.Fail(err)
	}
	group, err := groups.RemoveMembers(r, actor, id, members)
	if err != nil {
		return web.Fail(err)
	}
	if form.Notify && len(members) > 0 {
		err := jobs.SendDirectMessages(r, actor, members, fmt.Sprintf("Você saiu do grupo %s.", group.Name))
		if err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "toast", fmt.Sprintf("%d removido(s) do grupo", len(members)))

	return web.Back()
}
