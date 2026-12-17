// Package mailsettings is the superadmin's "E-mail" page: the server the
// platform's e-mails go out through.
package mailsettings

import (
	"errors"
	"net"
	"net/textproto"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/services/platform"
)

type Form struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	// Password is empty to keep the saved one.
	Password string `json:"password"`
	From     string `json:"from"`
}

func (f *Form) Rules() validation.Rules {
	const port = "Use uma porta de 1 a 65535."

	return validation.For(f,
		rule.Field(&f.Host, rule.Required.Message("Informe o servidor."), rule.Max(255),
			rule.Regex(`^[A-Za-z0-9.:-]+$`).Message("Informe só o endereço, como smtp.exemplo.com.br.")),
		rule.Field(&f.Port, rule.Required.Message(port), rule.Between(1, 65535).Message(port),
			rule.NotIn(465).Message("A porta 465 não funciona aqui. Use a 587.")),
		rule.Field(&f.Username, rule.Max(255)),
		rule.Field(&f.Password, rule.Max(1000)),
		rule.Field(&f.From, rule.Required.Message("Informe o e-mail do remetente."), rule.Email.Message("E-mail inválido."), rule.Max(255)),
	)
}

// Edit shows the server in use. Its password never leaves the server: the
// page only learns whether there is one.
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
		return web.Invalid(explain(refused.Err))
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Servidor salvo. Enviamos um teste para "+user.Email)

	return web.Back()
}

// Destroy goes back to the server in .env.
func Destroy(r *web.Request) *web.Response {
	if err := platform.ResetMail(r, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Os e-mails voltaram a sair pelo servidor da instalação")

	return web.Back()
}

// explain names the field to fix, and how, from what the server answered.
func explain(err error) (field, message string) {
	if reply, ok := errors.AsType[*textproto.Error](err); ok {
		switch reply.Code {
		case 530, 534, 535:
			return "password", "O servidor recusou o usuário ou a senha."
		case 550, 553, 554:
			return "from", "O servidor recusou o remetente: " + reply.Msg
		}

		return "host", "O servidor recusou o envio: " + reply.Error()
	}
	if errors.Is(err, mails.ErrNoSTARTTLS) {
		return "host", "Este servidor não oferece STARTTLS, então a senha não foi enviada."
	}
	if network, ok := errors.AsType[net.Error](err); ok && network.Timeout() {
		return "host", "O servidor não respondeu. Confira o endereço e a porta."
	}

	return "host", "Não foi possível conectar: " + err.Error()
}
