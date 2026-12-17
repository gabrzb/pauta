// Package uploads hands the browser a signed URL to send an attachment
// straight to the bucket.
package uploads

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/services/files"
)

type NewUpload struct {
	ConversationID int64  `json:"conversation_id"`
	Name           string `json:"name"`
	Size           int64  `json:"size"`
	Mime           string `json:"mime"`
}

func (f *NewUpload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ConversationID, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Size, rule.Required, rule.Min(1)),
		rule.Field(&f.Mime, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewUpload]()
	if err != nil {
		return web.Fail(err)
	}
	upload, err := files.Start(r, security.CurrentActor(r), form.ConversationID, form.Name, form.Size, form.Mime)
	tooLarge, ok := errors.AsType[*files.TooLargeError](err)
	switch {
	case ok:
		return web.Invalid("size", tooLarge.Error())
	case errors.Is(err, files.ErrFull):
		return web.Invalid("size", err.Error())
	case errors.Is(err, files.ErrForbidden):
		return web.Invalid("mime", err.Error())
	case err != nil:
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"id":      upload.Attachment.ID,
		"url":     upload.URL,
		"method":  upload.Method,
		"headers": upload.Header,
	})
}
