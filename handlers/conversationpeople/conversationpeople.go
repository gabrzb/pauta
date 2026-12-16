// Package conversationpeople lets someone in a channel add other people to it.
package conversationpeople

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/services/conversations"
)

type NewPeople struct {
	UserIDs []int64 `json:"user_ids"`
}

func (f *NewPeople) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.UserIDs, rule.Required, rule.Max(100)))
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewPeople]()
	if err != nil {
		return web.Fail(err)
	}
	if err := conversations.AddPeople(r, security.CurrentActor(r), id, form.UserIDs); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Pessoas adicionadas ao canal")

	return web.Back()
}
