package mails

import (
	"context"

	"go.laravel.com/mail"
)

type Code struct {
	Brand
	Code  string
	Login bool
}

func (m Code) Build(ctx context.Context) mail.Message {
	subject := m.T("Your verification code")
	if m.Login {
		subject = m.T("Your login code")
	}

	return mail.Message{Subject: subject, View: "mails.code", Data: m}
}

type AccountExists struct{ Brand }

func (m AccountExists) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: m.T("You already have an account"), View: "mails.account-exists", Data: m}
}

type ResetPassword struct {
	Brand
	Link string
}

func (m ResetPassword) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: m.T("Create a new password"), View: "mails.reset-password", Data: m}
}
