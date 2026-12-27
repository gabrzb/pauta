package codelogins

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/security"
	"app/services/identity"
)

const (
	ExpiredMessage = "This code expired. Ask your manager for a new one."
	InvalidMessage = "Invalid code. Check it with your manager."
	tooManyMessage = "Too many tries. Try again in :seconds s."
)

type CodeLogin struct {
	Code string `json:"code"`
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/CodeLogin", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CodeLogin]()
	if err != nil {
		return web.Fail(err)
	}
	if err := Attempt(r); err != nil {
		return web.Fail(err)
	}
	code, err := identity.RedeemAccessCode(r, form.Code)
	if err := Refusal(err); err != nil {
		return web.Fail(err)
	}
	if err := identity.ClearAccessCodeAttempts(r, r.IPNetwork()); err != nil {
		return web.Fail(err)
	}
	user, err := model.Find[models.User](r, code.UserID)
	if err != nil {
		return web.Fail(err)
	}
	ws, err := model.Find[models.Workspace](r, code.WorkspaceID)
	if err != nil {
		return web.Fail(err)
	}
	if user.Password == nil {
		security.StartPasswordSetup(r, security.PasswordSetup{UserID: user.ID, Workspace: ws.Slug})

		return web.Redirect("/login/code/password")
	}
	security.Intend(r, "/w/"+ws.Slug)

	return security.FinishLogin(r, &user, false, true)
}

func Attempt(r *web.Request) error {
	err := identity.AttemptAccessCode(r, r.IPNetwork())
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return tooMany.On("code", lang.T(r, tooManyMessage))
	}

	return err
}

func Refusal(err error) error {
	switch {
	case errors.Is(err, identity.ErrCodeExpired):
		return codeError(ExpiredMessage)
	case errors.Is(err, identity.ErrInvalidCode):
		return codeError(InvalidMessage)
	}

	return err
}

func codeError(message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: "code", Messages: []string{message}}}}
}
