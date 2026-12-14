// Package employees is the Funcionários page: Só mensagens members who log in
// with an AT-XXXXX code.
package employees

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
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

// Store adds the lines it can and reports the others; the codes reach the
// page once, as flash, and are never readable again.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewEmployees]()
	if err != nil {
		return web.Fail(err)
	}
	issued, failed, err := people.AddEmployees(r, security.CurrentActor(r), form.GroupID, form.Lines)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "codes", issued)
	inertia.Flash(r, "lineErrors", failed)
	if len(issued) > 0 {
		inertia.Flash(r, "toast", fmt.Sprintf("%d %s de acesso", len(issued), plural(len(issued), "código gerado", "códigos gerados")))
	}

	return web.Back()
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}

	return many
}
