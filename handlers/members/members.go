package members

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/security"
	"app/services/access"
	"app/services/people"
	"app/services/workspaces"
)

type RoleChange struct {
	Role models.Role `json:"role"`
}

func (f *RoleChange) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Role, rule.Required,
		rule.In(models.RoleAdmin, models.RoleMember, models.RoleGuest, models.RoleMessagesOnly)))
}

func Index(r *web.Request) *web.Response {
	actor := security.CurrentActor(r)
	var filters people.Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	page, err := people.Members(r, actor, filters, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	total, err := people.Count(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	pending, err := workspaces.PendingInvites(r, actor.WorkspaceID)
	if err != nil {
		return web.Fail(err)
	}
	code, err := workspaces.LinkCode(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("People/Members", inertia.Props{
		"people":         page.WithQueryString(),
		"filters":        filters,
		"total":          total,
		"pendingInvites": pending,
		"inviteLink":     urls.To(r, "/invite/"+code),
	})
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("member")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[RoleChange]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := people.ChangeRole(r, security.CurrentActor(r), id, form.Role)
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); ok {
		inertia.Flash(r, "toast", elsewhere.Text(r))

		return web.Back()
	}
	if errors.Is(err, people.ErrCannotEnter) {
		inertia.Flash(r, "toast", lang.T(r, err.Error()))

		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.T(r, "%s is now %s", user.Name, strings.ToLower(lang.T(r, form.Role.Label()))))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("member")
	if err != nil {
		return web.Fail(err)
	}

	user, err := people.Remove(r, security.CurrentActor(r), id)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", lang.T(r, "%s removed", user.Name))

	return web.Back()
}
