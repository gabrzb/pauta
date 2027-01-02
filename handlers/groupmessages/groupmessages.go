package groupmessages

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/lang"
	"app/rules"
	"app/security"
	"app/services/groups"
)

type Broadcast struct {
	UserIDs []int64 `json:"user_ids"`
	Body    string  `json:"body"`
	Key     string  `json:"key"`
}

func (f *Broadcast) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserIDs, rule.Required, rule.Max(500)),
		rules.MessageBody(&f.Body, rule.Required.Message("Write the message.")),
		rule.Field(&f.Key, rule.Required, rule.Max(40)),
	)
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("gid")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Broadcast]()
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	members, err := groups.Members(r, actor, id, form.UserIDs)
	if err != nil {
		return web.Fail(err)
	}
	err = jobs.SendDirectMessages(r, actor, members, strings.TrimSpace(form.Body), form.Key)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Sending the message to %d people", len(members)))

	return web.Back()
}
