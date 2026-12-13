package mails

import "go.laravel.com/mail"

// Code carries a 6-digit code: e-mail verification or a new device.
type Code struct {
	Code      string
	NewDevice bool
}

func (m Code) Build() mail.Message {
	subject := "Seu código de verificação da Pauta"
	if m.NewDevice {
		subject = "Código para entrar num dispositivo novo"
	}

	return mail.Message{Subject: subject, View: "mails.code", Data: m}
}

// AccountExists answers a sign-up with an e-mail that already has an account,
// so the sign-up form never reveals who has one.
type AccountExists struct{}

func (m AccountExists) Build() mail.Message {
	return mail.Message{Subject: "Você já tem conta na Pauta", View: "mails.account-exists", Data: m}
}

// ResetPassword carries the password reset link, valid for 1 hour.
type ResetPassword struct {
	Link string
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{Subject: "Recuperar sua senha da Pauta", View: "mails.reset-password", Data: m}
}
