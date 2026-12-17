package mails

import "go.laravel.com/mail"

// Brand is the platform's name and logo, at the top of every e-mail. Logo is
// an absolute URL, or empty to show the name.
type Brand struct {
	Name string
	Logo string
}

// Test proves a mail server works before the platform starts using it.
type Test struct {
	Brand
	To, From mail.Address
}

func (m Test) Build() mail.Message {
	return mail.Message{To: []mail.Address{m.To}, From: m.From, Subject: "Teste de envio de e-mail", View: "mails.test", Data: m}
}
