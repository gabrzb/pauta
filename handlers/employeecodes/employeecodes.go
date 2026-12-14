// Package employeecodes gives an employee a new AT-XXXXX code.
package employeecodes

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/security"
	"app/services/people"
)

type NewCode struct {
	// Send e-mails the code ("Reenviar código"); otherwise the admin sees it ("Gerar novo código").
	Send bool `json:"send"`
}

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("member")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewCode]()
	if err != nil {
		return web.Fail(err)
	}
	code, err := people.NewCode(r, security.CurrentActor(r), id, form.Send)
	if err != nil {
		return web.Fail(err)
	}
	if code.Emailed {
		inertia.Flash(r, "toast", "Novo código enviado para "+code.Name)
	} else {
		inertia.Flash(r, "codes", []people.IssuedCode{code})
	}

	return web.Back()
}
