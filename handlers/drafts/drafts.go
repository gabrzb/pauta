// Package drafts keeps what a person is writing, per conversation and thread.
package drafts

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/services/messaging"
)

type Draft struct {
	ConversationID int64  `json:"conversation_id"`
	ParentID       *int64 `json:"parent_id"`
	Body           string `json:"body"`
}

func (f *Draft) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ConversationID, rule.Required),
		rule.Field(&f.Body, rule.Max(4000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Draft]()
	if err != nil {
		return web.Fail(err)
	}
	if err := messaging.SaveDraft(r, security.CurrentActor(r), form.ConversationID, form.ParentID, form.Body); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
