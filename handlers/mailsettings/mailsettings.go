package mailsettings

import (
	"context"
	"errors"
	"net"
	"net/textproto"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/mails"
	"app/models"
	"app/services/platform"
)

type Form struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
}

func (f *Form) Rules() validation.Rules {
	const port = "Use a port from 1 to 65535."

	return validation.For(f,
		rule.Field(&f.Host, rule.Required.Message("Enter the server."), rule.Max(255),
			rule.Regex(`^[A-Za-z0-9.:-]+$`).Message("Enter only the address, like smtp.example.com.")),
		rule.Field(&f.Port, rule.Required.Message(port), rule.Between(1, 65535).Message(port),
			rule.NotIn(465).Message("Port 465 doesn't work here. Use 587.")),
		rule.Field(&f.Username, rule.Max(255)),
		rule.Field(&f.Password, rule.Max(1000)),
		rule.Field(&f.From, rule.Required.Message("Enter the sender's e-mail."), rule.Email.Message("Invalid e-mail."), rule.Max(255)),
	)
}

func Edit(r *web.Request) *web.Response {
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Superadmin/Mail", inertia.Props{"mail": inertia.Props{
		"host":         settings.MailHost,
		"port":         settings.MailPort,
		"username":     settings.MailUsername,
		"from":         settings.MailFrom,
		"has_password": settings.MailPassword != nil,
	}})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	err = platform.SaveMailServer(r, user, platform.MailServer(form))
	if errors.Is(err, platform.ErrPasswordNeeded) {
		return web.Invalid("password", err.Error())
	}
	if refused, ok := errors.AsType[*platform.MailRefused](err); ok {
		return web.Invalid(explain(r, refused.Err))
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Server saved. We sent a test to %s", user.Email))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := platform.ResetMail(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "E-mails go out through the installation's server again"))

	return web.Back()
}

func explain(ctx context.Context, err error) (field, message string) {
	if reply, ok := errors.AsType[*textproto.Error](err); ok {
		switch reply.Code {
		case 530, 534, 535:
			return "password", "The server refused the user or the password."
		case 550, 553, 554:
			return "from", lang.T(ctx, "The server refused the sender: %s", reply.Msg)
		}

		return "host", lang.T(ctx, "The server refused the e-mail: %s", reply.Error())
	}
	if errors.Is(err, mails.ErrNoSTARTTLS) {
		return "host", "This server doesn't offer STARTTLS, so the password wasn't sent."
	}
	if network, ok := errors.AsType[net.Error](err); ok && network.Timeout() {
		return "host", "The server didn't answer. Check the address and the port."
	}

	return "host", lang.T(ctx, "Couldn't connect: %s", err.Error())
}
