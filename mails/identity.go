package mails

import "go.laravel.com/mail"

// Code carries a 6-digit code: e-mail verification or the second step of a login.
type Code struct {
	Brand
	Code  string
	Login bool
}

func (m Code) Build() mail.Message {
	subject := "Seu código de verificação"
	if m.Login {
		subject = "Seu código para entrar"
	}

	return mail.Message{Subject: subject, View: "mails.code", Data: m}
}

// AccountExists answers a sign-up with an e-mail that already has an account,
// so the sign-up form never reveals who has one.
type AccountExists struct{ Brand }

func (m AccountExists) Build() mail.Message {
	return mail.Message{Subject: "Você já tem conta", View: "mails.account-exists", Data: m}
}

// ResetPassword carries the password reset link, valid for 1 hour.
type ResetPassword struct {
	Brand
	Link string
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{Subject: "Recuperar sua senha", View: "mails.reset-password", Data: m}
}
