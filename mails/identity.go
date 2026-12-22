package mails

import "go.laravel.com/mail"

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

type AccountExists struct{ Brand }

func (m AccountExists) Build() mail.Message {
	return mail.Message{Subject: "Você já tem conta", View: "mails.account-exists", Data: m}
}

type ResetPassword struct {
	Brand
	Link string
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{Subject: "Recuperar sua senha", View: "mails.reset-password", Data: m}
}
