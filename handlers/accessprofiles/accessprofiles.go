// Package accessprofiles lets an admin set what each configurable role may do.
package accessprofiles

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/access"
	"app/services/groups"
	"app/services/people"
)

type Profile struct {
	Permissions map[models.Permission]bool `json:"permissions"`
}

func Index(r *web.Request) *web.Response {
	actor := security.CurrentActor(r)
	profiles, err := access.Profiles(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	counts, err := people.RoleCounts(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	all, err := groups.All(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Access/Profiles", inertia.Props{
		"profiles": profiles,
		"counts":   counts,
		"groups":   all,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Profile]()
	if err != nil {
		return web.Fail(err)
	}
	role := models.Role(r.PathValue("role"))

	if err := access.SaveProfile(r, security.CurrentActor(r), role, form.Permissions); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Perfil "+role.Label()+" salvo")

	return web.Back()
}
