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
