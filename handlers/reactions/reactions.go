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
	return react(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return react(r, false)
}

func react(r *web.Request, on bool) *web.Response {
	id, err := r.PathInt("message")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Reaction]()
	if err != nil {
		return web.Fail(err)
	}
	if err := messaging.React(r, security.CurrentActor(r), id, form.Emoji, on); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
