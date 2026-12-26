package languages

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/security"
)

type Choice struct {
	Language string `json:"language"`
}

func (f *Choice) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Language, rule.In(lang.All...)))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Choice]()
	if err != nil {
		return web.Fail(err)
	}
	res, err := security.PickLanguage(r, form.Language)
	if err != nil {
		return web.Fail(err)
	}

	return res
}
