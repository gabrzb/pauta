package mails

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/smtp"
	"strconv"
	"time"

	"go.laravel.com/mail"
)

// ErrNoSTARTTLS is a server that would take the password in the clear.
var ErrNoSTARTTLS = errors.New("mails: the SMTP server doesn't offer STARTTLS, so the password isn't sent")

// SMTP delivers e-mail to an SMTP server: Mailpit in development (no auth,
// no TLS), or a provider in production, with STARTTLS and PLAIN auth when
// Username is set.
type SMTP struct {
	Host     string
	Port     int
	Username string
	Password string
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", net.JoinHostPort(s.Host, strconv.Itoa(s.Port)))
	if err != nil {
		return err
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	client, err := smtp.NewClient(conn, s.Host)
	if err != nil {
		conn.Close()
		return err
	}
	defer client.Close()

	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: s.Host}); err != nil {
			return err
		}
	} else if s.Username != "" {
		return ErrNoSTARTTLS
	}
	if s.Username != "" {
		if err := client.Auth(smtp.PlainAuth("", s.Username, s.Password, s.Host)); err != nil {
			return err
		}
	}

	if err := client.Mail(email.From.Email); err != nil {
		return err
	}
	for _, list := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, to := range list {
			if err := client.Rcpt(to.Email); err != nil {
				return err
			}
		}
	}
	w, err := client.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(message); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}

	return client.Quit()
}
