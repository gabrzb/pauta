// Package groupmessages sends one message to people of a group, each in
// their own DM.
package groupmessages

import (
	"crypto/rand"
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/security"
	"app/services/groups"
)

type Broadcast struct {
	UserIDs []int64 `json:"user_ids"`
	Body    string  `json:"body"`
}

func (f *Broadcast) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserIDs, rule.Required, rule.Max(500)),
		rule.Field(&f.Body, rule.Required.Message("Escreva a mensagem."), rule.Max(4000)),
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
	_, err = queue.Dispatch(r, jobs.DirectMessages{
		WorkspaceID: actor.WorkspaceID, SenderID: actor.UserID, UserIDs: members,
		Body: strings.TrimSpace(form.Body), Key: rand.Text(),
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", fmt.Sprintf("Mensagem enviada para %d pessoas", len(members)))

	return web.Back()
}
