// Package mailsettings is the superadmin's "E-mail" page: the server the
// platform's e-mails go out through.
package mailsettings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services/platform"
)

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
