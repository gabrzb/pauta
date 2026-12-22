package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

type Invite struct {
	Brand
	Code      string
	Workspace string
	Inviter   string
	Days      int
}

func (m Invite) Build() mail.Message {
	return mail.Message{Subject: m.Inviter + " convidou você para " + m.Workspace, View: "mails.invite", Data: m}
}

type AccessCode struct {
	Brand
	Code      string
	Workspace string
	Link      string
	Days      int
}

func (m AccessCode) Build() mail.Message {
	return mail.Message{Subject: "Seu código de acesso a " + m.Workspace, View: "mails.access-code", Data: m}
}

type Digest struct {
	Brand
	Mentions    []Mention
	Total, More int
}

type Mention struct {
	Author string
	Where  string
	Body   string
	Link   string
}

func (m Digest) Build() mail.Message {
	subject := "Você tem 1 menção não lida"
	if m.Total > 1 {
		subject = fmt.Sprintf("Você tem %d menções não lidas", m.Total)
	}

	return mail.Message{Subject: subject, View: "mails.digest", Data: m}
}
