// Package employees is the Funcionários page: Só mensagens members who log in
// with an AT-XXXXX code.
package employees

import (
	"errors"
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/services/access"
	"app/services/groups"
	"app/services/people"
)

type NewEmployees struct {
	GroupID int64                `json:"group_id"`
	Lines   []people.NewEmployee `json:"lines"`
}

func (f *NewEmployees) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Lines, rule.Required.Message("Adicione ao menos uma pessoa."), rule.Max(500)))
}

func Index(r *web.Request) *web.Response {
	actor := security.CurrentActor(r)
	list, err := people.Employees(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	all, err := groups.All(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("People/Employees", inertia.Props{"employees": list, "groups": all})
}

// Store adds the lines it can and reports the others. The codes go only to
// each person's e-mail: whoever reads a code can take the account.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewEmployees]()
	if err != nil {
		return web.Fail(err)
	}
	added, failed, err := people.AddEmployees(r, security.CurrentActor(r), form.GroupID, form.Lines)
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); ok {
		return web.Invalid("group_id", elsewhere.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "added", added)
	inertia.Flash(r, "lineErrors", failed)
	switch len(added) {
	case 0:
	case 1:
		inertia.Flash(r, "success", "Código de acesso enviado para "+added[0])
	default:
		inertia.Flash(r, "success", fmt.Sprintf("%d códigos de acesso enviados por e-mail", len(added)))
	}

	return web.Back()
}
