package mails

import "go.laravel.com/mail"

type Brand struct {
	Name string
	Logo string
}

type Test struct {
	Brand
	To, From mail.Address
}

func (m Test) Build() mail.Message {
	return mail.Message{To: []mail.Address{m.To}, From: m.From, Subject: "Teste de envio de e-mail", View: "mails.test", Data: m}
}
