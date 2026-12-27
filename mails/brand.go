package mails

import (
	"context"

	"go.laravel.com/mail"

	"app/lang"
)

type Brand struct {
	Name     string
	Logo     string
	Language string
}

// T puts text in the language of whoever gets the e-mail.
func (b Brand) T(text string, args ...any) string {
	return lang.In(b.Language, text, args...)
}

type Test struct {
	Brand
	To, From mail.Address
}

func (m Test) Build(ctx context.Context) mail.Message {
	return mail.Message{To: []mail.Address{m.To}, From: m.From, Subject: m.T("E-mail test"), View: "mails.test", Data: m}
}
