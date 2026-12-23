package codelogins

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/identity"
)

const (
	ExpiredMessage = "Este código expirou. Peça um novo ao seu responsável."
	InvalidMessage = "Código inválido. Confira com o seu responsável."
	tooManyMessage = "Muitas tentativas. Tente de novo em :seconds s."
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
	if err := identity.ClearAccessCodeAttempts(r, r.IP()); err != nil {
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
	err := identity.AttemptAccessCode(r, r.IP())
	if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return tooMany.On("code", tooManyMessage)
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
