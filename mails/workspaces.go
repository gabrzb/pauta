package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

// Invite carries the link to join a workspace.
type Invite struct {
	Brand
	Code      string
	Workspace string
	Inviter   string
	// Days is how long the invite works.
	Days int
}

func (m Invite) Build() mail.Message {
	return mail.Message{Subject: m.Inviter + " convidou você para " + m.Workspace, View: "mails.invite", Data: m}
}

// AccessCode carries an employee's AT-XXXXX code, which works once.
type AccessCode struct {
	Brand
	Code      string
	Workspace string
	Link      string
	// Days is how long the code works.
	Days int
}

func (m AccessCode) Build() mail.Message {
	return mail.Message{Subject: "Seu código de acesso a " + m.Workspace, View: "mails.access-code", Data: m}
}

// Digest lists the mentions a person hasn't read for an hour.
type Digest struct {
	Brand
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
	subject := "Você tem 1 menção não lida"
	if m.Total > 1 {
		subject = fmt.Sprintf("Você tem %d menções não lidas", m.Total)
	}

	return mail.Message{Subject: subject, View: "mails.digest", Data: m}
}
