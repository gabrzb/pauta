// Package messages sends, edits and deletes messages.
package messages

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/services/messaging"
)

type NewMessage struct {
	Body     string  `json:"body"`
	ParentID *int64  `json:"parent_id"`
	ClientID *string `json:"client_id"`
}

func (f *NewMessage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(4000)),
		rule.Field(&f.ClientID, rule.Max(64)),
	)
}

type EditedMessage struct {
	Body string `json:"body"`
}

func (f *EditedMessage) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(4000)))
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewMessage]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = messaging.Send(r, security.CurrentActor(r), id, messaging.Post{
		Body: strings.TrimSpace(form.Body), ParentID: form.ParentID, ClientID: form.ClientID,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("message")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[EditedMessage]()
	if err != nil {
		return web.Fail(err)
	}
	if err := messaging.Edit(r, security.CurrentActor(r), id, strings.TrimSpace(form.Body)); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("message")
	if err != nil {
		return web.Fail(err)
	}
	if err := messaging.Delete(r, security.CurrentActor(r), id); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
