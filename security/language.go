package security

import (
	"errors"
	"slices"

	"go.laravel.com/cookie"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services/platform"
)

const languageCookie = "pauta_language"

// Language answers in the person's own language, or else in the platform's.
// Before the login, a cookie remembers what they picked.
type Language struct{}

func (Language) Handle(r *web.Request, next web.Next) *web.Response {
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	var own *string
	if user := models.CurrentUser(r); user != nil && user.Language != nil {
		own = user.Language
	} else if picked := r.CookieValue(languageCookie); slices.Contains(lang.All, picked) {
		own = &picked
	}
	r = r.WithContext(lang.With(r.Context(), own, settings.Language))

	return next(r)
}

// PickLanguage keeps the person's language, or makes them follow the platform's when it's empty.
func PickLanguage(r *web.Request, language string) (*web.Response, error) {
	var own *string
	if language != "" {
		own = &language
	}
	if user := models.CurrentUser(r); user != nil {
		if err := model.Update(r, user, db.Values{"language": own}); err != nil {
			return nil, err
		}
	}
	if own == nil {
		return web.Back().WithoutCookie(languageCookie), nil
	}

	return web.Back().WithCookie(cookie.Forever(languageCookie, language)), nil
}

// TranslateErrors translates a form's errors before the framework shows them.
func TranslateErrors(r *web.Request, err error) *web.Response {
	if invalid, ok := errors.AsType[*web.InputError](err); ok {
		invalid.Fields = lang.Validation(r, invalid.Fields)
	}

	return nil
}

// Titled gives a route's page a title in the person's language.
func Titled(title string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		head.Merge(r, head.Head{Title: lang.T(r, title)})

		return next(r)
	})
}
