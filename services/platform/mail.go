package platform

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
	"app/policies"
)

const testTimeout = 15 * time.Second

// ErrPasswordNeeded asks for the password again when the server or the user
// changed: the saved one belongs to the old ones and isn't sent elsewhere.
var ErrPasswordNeeded = errors.New("Enter the password again: the server or the user changed.")

type MailRefused struct{ Err error }

func (e *MailRefused) Error() string { return "mail server refused the test: " + e.Err.Error() }
func (e *MailRefused) Unwrap() error { return e.Err }

type Mailer struct{ Default mails.SMTP }

func (m Mailer) Send(ctx context.Context, email *mail.Email) error {
	settings, err := Settings(ctx)
	if err != nil {
		return err
	}
	sent := *email
	if settings.Name != nil {
		sent.From.Name = *settings.Name
	}
	if settings.MailHost == nil {
		return m.Default.Send(ctx, &sent)
	}
	server := mails.SMTP{Host: *settings.MailHost, Port: settings.MailPort}
	if settings.MailUsername != nil {
		server.Username = *settings.MailUsername
	}
	if server.Password, err = password(ctx, settings); err != nil {
		return err
	}
	if settings.MailFrom != nil {
		sent.From.Email = *settings.MailFrom
	}

	return server.Send(ctx, &sent)
}

type MailServer struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func SaveMailServer(ctx context.Context, user *models.User, server MailServer) error {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return err
	}
	settings, err := Settings(ctx)
	if err != nil {
		return err
	}
	if server.Username == "" {
		server.Password = ""
	} else if server.Password == "" {
		if settings.MailPassword == nil || settings.MailHost == nil || *settings.MailHost != server.Host ||
			settings.MailPort != server.Port || settings.MailUsername == nil || *settings.MailUsername != server.Username {
			return ErrPasswordNeeded
		}
		if server.Password, err = password(ctx, settings); err != nil {
			// APP_KEY changed, so the saved one can't be read anymore.
			return ErrPasswordNeeded
		}
	}
	if err := test(ctx, user, server); err != nil {
		return err
	}

	values := db.Values{"mail_host": server.Host, "mail_port": server.Port, "mail_from": server.From, "mail_username": nil, "mail_password": nil}
	if server.Username != "" {
		encrypted, err := crypt.EncryptString(ctx, server.Password)
		if err != nil {
			return err
		}
		values["mail_username"], values["mail_password"] = server.Username, encrypted
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, settings, values); err != nil {
			return err
		}

		return record(ctx, user.ID, "mail.updated", map[string]any{"host": server.Host})
	})
}

func test(ctx context.Context, user *models.User, server MailServer) error {
	brand, err := Brand(ctx, user)
	if err != nil {
		return err
	}
	email, err := mail.Render(ctx, mails.Test{Brand: brand, To: mail.Addr(user.Email, user.Name), From: mail.Addr(server.From, brand.Name)})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, testTimeout)
	defer cancel()
	if err := (mails.SMTP{Host: server.Host, Port: server.Port, Username: server.Username, Password: server.Password}).Send(ctx, email); err != nil {
		return &MailRefused{Err: err}
	}

	return nil
}

func ResetMail(ctx context.Context, userID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		n, err := model.Query[models.Settings]().WhereNotNull("mail_host").Update(ctx, db.Values{
			"mail_host": nil, "mail_port": 587, "mail_username": nil, "mail_password": nil, "mail_from": nil,
		})
		if err != nil || n == 0 {
			return err
		}

		return record(ctx, userID, "mail.reset", nil)
	})
}

func password(ctx context.Context, settings *models.Settings) (string, error) {
	if settings.MailPassword == nil {
		return "", nil
	}

	return crypt.DecryptString(ctx, *settings.MailPassword)
}
