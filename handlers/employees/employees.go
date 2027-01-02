package employees

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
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
	return validation.For(f, rule.Field(&f.Lines, rule.Required.Message("Add at least one person."), rule.Max(500)))
}

func Index(r *web.Request) *web.Response {
	actor := security.CurrentActor(r)
	var filters people.EmployeeFilters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	page, err := people.Employees(r, actor, filters, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	counts, err := people.EmployeeCounts(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	all, err := groups.All(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("People/Employees", inertia.Props{
		"employees": page.WithQueryString(), "filters": filters, "counts": counts, "groups": all,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewEmployees]()
	if err != nil {
		return web.Fail(err)
	}
	added, failed, err := people.AddEmployees(r, security.CurrentActor(r), form.GroupID, form.Lines)
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); ok {
		return web.Invalid("group_id", elsewhere.Text(r))
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "added", added)
	inertia.Flash(r, "lineErrors", failed)
	switch len(added) {
	case 0:
	case 1:
		inertia.Flash(r, "success", lang.T(r, "Access code sent to %s", added[0]))
	default:
		inertia.Flash(r, "success", lang.T(r, "%d access codes sent by e-mail", len(added)))
	}

	return web.Back()
}
