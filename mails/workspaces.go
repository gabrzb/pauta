package mails

import (
	"context"

	"go.laravel.com/mail"
)

type Invite struct {
	Brand
	Code      string
	Workspace string
	Inviter   string
	Days      int
}

func (m Invite) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: m.T("%s invited you to %s", m.Inviter, m.Workspace), View: "mails.invite", Data: m}
}

type AccessCode struct {
	Brand
	Code      string
	Workspace string
	Link      string
	Days      int
}

func (m AccessCode) Build(ctx context.Context) mail.Message {
	return mail.Message{Subject: m.T("Your access code for %s", m.Workspace), View: "mails.access-code", Data: m}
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

func (m Digest) Build(ctx context.Context) mail.Message {
	subject := m.T("You have 1 unread mention")
	if m.Total > 1 {
		subject = m.T("You have %d unread mentions", m.Total)
	}

	return mail.Message{Subject: subject, View: "mails.digest", Data: m}
}
