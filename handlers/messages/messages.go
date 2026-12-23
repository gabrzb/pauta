package messages

import (
	"errors"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/files"
	"app/services/messaging"
)

type NewMessage struct {
	Body          string  `json:"body"`
	ParentID      *int64  `json:"parent_id"`
	ReplyToID     *int64  `json:"reply_to_id"`
	ClientID      *string `json:"client_id"`
	AttachmentIDs []int64 `json:"attachment_ids"`
}

func (f *NewMessage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.When(len(f.AttachmentIDs) == 0, rule.Required), rule.Max(4000)),
		rule.Field(&f.ClientID, rule.Max(64)),
		rule.Field(&f.AttachmentIDs, rule.Max(10)),
	)
}

type EditedMessage struct {
	Body string `json:"body"`
}

func (f *EditedMessage) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(4000)))
}

func Store(r *web.Request) *web.Response {
	if _, err := Send(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Send(r *web.Request) (*models.Message, error) {
	id, err := r.PathInt("id")
	if err != nil {
		return nil, err
	}
	form, err := r.Validate[NewMessage]()
	if err != nil {
		return nil, err
	}
	msg, err := messaging.Send(r, security.CurrentActor(r), id, messaging.Post{
		Body: strings.TrimSpace(form.Body), ParentID: form.ParentID, ReplyToID: form.ReplyToID, ClientID: form.ClientID, AttachmentIDs: form.AttachmentIDs,
	})
	if errors.Is(err, files.ErrForbidden) || errors.Is(err, files.ErrRejected) {
		return nil, &web.InputError{Fields: validation.Errors{{Field: "attachment_ids", Messages: []string{err.Error()}}}}
	}

	return msg, err
}

func Update(r *web.Request) *web.Response {
	if err := Edit(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Edit(r *web.Request) error {
	id, err := r.PathInt("message")
	if err != nil {
		return err
	}
	form, err := r.Validate[EditedMessage]()
	if err != nil {
		return err
	}

	return messaging.Edit(r, security.CurrentActor(r), id, strings.TrimSpace(form.Body))
}

func Destroy(r *web.Request) *web.Response {
	if err := Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Delete(r *web.Request) error {
	id, err := r.PathInt("message")
	if err != nil {
		return err
	}

	return messaging.Delete(r, security.CurrentActor(r), id)
}
