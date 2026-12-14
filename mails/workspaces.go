package mails

import "go.laravel.com/mail"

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
