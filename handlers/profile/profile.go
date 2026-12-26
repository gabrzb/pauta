package profile

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/security"
	"app/services/people"
)

type ProfileForm struct {
	Name   string `json:"name"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

func (f *ProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Enter your name."), rule.Max(80)),
		rule.Field(&f.Title, rule.Max(80)),
		rule.Field(&f.Status, rule.Max(100)),
	)
}

func Edit(r *web.Request) *web.Response {
	profile, err := people.ProfileOf(r, security.CurrentActor(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("People/Profile", inertia.Props{"profile": profile})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = people.UpdateProfile(r, security.CurrentActor(r),
		strings.Join(strings.Fields(form.Name), " "), strings.TrimSpace(form.Title), strings.TrimSpace(form.Status))
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Profile saved"))

	return web.Back()
}
