// Package mentionreads marks a person's mentions read, in every workspace.
package mentionreads

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services/messaging"
)

// Read is up to which message: one that arrives meanwhile stays new.
type Read struct {
	Until int64 `json:"until"`
}

func (f *Read) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Until, rule.Required))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Read]()
	if err != nil {
		return web.Fail(err)
	}
	if err := messaging.ReadMentions(r, models.CurrentUser(r).ID, form.Until); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
