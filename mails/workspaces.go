package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

// Invite carries the link to join a workspace.
type Invite struct {
	Code      string
	Workspace string
	Inviter   string
}

func (m Invite) Build() mail.Message {
	return mail.Message{Subject: m.Inviter + " convidou você para " + m.Workspace + " na Pauta", View: "mails.invite", Data: m}
}

// AccessCode carries an employee's AT-XXXXX code, valid for 7 days, once.
type AccessCode struct {
	Code      string
	Workspace string
	Link      string
}

func (m AccessCode) Build() mail.Message {
	return mail.Message{Subject: "Seu código de acesso à " + m.Workspace + " na Pauta", View: "mails.access-code", Data: m}
}

// Digest lists the mentions a person hasn't read for an hour.
type Digest struct {
	Mentions []Mention
	// Total counts every mention, More those past the list.
	Total, More int
}

type Mention struct {
	Author string
	Where  string
	Body   string
	Link   string
}

func (m Digest) Build() mail.Message {
	subject := "Você tem 1 menção não lida na Pauta"
	if m.Total > 1 {
		subject = fmt.Sprintf("Você tem %d menções não lidas na Pauta", m.Total)
	}

	return mail.Message{Subject: subject, View: "mails.digest", Data: m}
}
