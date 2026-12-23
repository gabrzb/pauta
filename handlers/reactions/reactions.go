package reactions

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/services/messaging"
)

type Reaction struct {
	Emoji string `json:"emoji"`
}

func (f *Reaction) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Emoji, rule.Required, rule.Max(32)))
}

func Store(r *web.Request) *web.Response {
	if err := Toggle(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Toggle(r *web.Request) error {
	id, err := r.PathInt("message")
	if err != nil {
		return err
	}
	form, err := r.Validate[Reaction]()
	if err != nil {
		return err
	}

	return messaging.React(r, security.CurrentActor(r), id, form.Emoji)
}
