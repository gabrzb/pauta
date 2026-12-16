// Package groups is the admin's list of groups, the new group form and a
// group's page.
package groups

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/security"
	"app/services/access"
	"app/services/groups"
	"app/services/people"
)

type NewGroup struct {
	Name        string      `json:"name"`
	Handle      string      `json:"handle"`
	Description string      `json:"description"`
	Unit        string      `json:"unit"`
	OwnerID     *int64      `json:"owner_id"`
	Profile     models.Role `json:"profile"`
	UserIDs     []int64     `json:"user_ids"`
	ChannelIDs  []int64     `json:"channel_ids"`
	OwnChannel  bool        `json:"own_channel"`
}

func (f *NewGroup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Dê um nome ao grupo."), rule.Min(3), rule.Max(80)),
		rule.Field(&f.Handle,
			rule.Regex(`^[a-z0-9]+(-[a-z0-9]+)*$`).Message("Letras minúsculas, números e hífen."), rule.Min(2), rule.Max(40)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.Unit, rule.Max(80)),
		rule.Field(&f.Profile, rule.Required, rule.In(models.GroupProfiles...)),
		rule.Field(&f.UserIDs, rule.Required.Message("Selecione ao menos uma pessoa."), rule.Max(500)),
		rule.Field(&f.ChannelIDs, rule.Max(50)),
	)
}

func Index(r *web.Request) *web.Response {
	actor := security.CurrentActor(r)
	all, err := groups.All(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	ungrouped, err := groups.Ungrouped(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	everyone, err := people.List(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Groups/Index", inertia.Props{"groups": all, "ungrouped": ungrouped, "people": everyone})
}

func Create(r *web.Request) *web.Response {
	actor := security.CurrentActor(r)
	all, err := groups.All(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	everyone, err := people.List(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	channels, err := groups.ChannelChoices(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Groups/Create", inertia.Props{"groups": all, "people": everyone, "channels": channels})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewGroup]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.Join(strings.Fields(form.Name), " ")
	handle := form.Handle
	if handle == "" {
		handle = str.Slug(str.ASCII(name))
		handle = strings.Trim(handle[:min(len(handle), 40)], "-")
	}
	if len(handle) < 2 {
		return web.Invalid("handle", "Escolha um identificador com ao menos 2 letras ou números.")
	}
	group, err := groups.Create(r, security.CurrentActor(r), groups.NewGroup{
		Name: name, Handle: handle, Description: strings.TrimSpace(form.Description), Unit: strings.TrimSpace(form.Unit),
		OwnerID: form.OwnerID, Profile: form.Profile, UserIDs: form.UserIDs, ChannelIDs: form.ChannelIDs, OwnChannel: form.OwnChannel,
	})
	if errors.Is(err, groups.ErrHandleTaken) {
		return web.Invalid("handle", err.Error())
	}
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); ok {
		return web.Invalid("user_ids", elsewhere.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	err = jobs.SendDirectMessages(r, actor, form.UserIDs, fmt.Sprintf("Você entrou no grupo %s. Use @%s para falar com todo o grupo.", group.Name, group.Handle))
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", fmt.Sprintf("Grupo %s criado com %d pessoas", group.Name, len(form.UserIDs)))

	return web.Redirect(fmt.Sprintf("/w/%s/admin/groups/%d", r.PathValue("ws"), group.ID))
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("gid")
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	group, err := groups.Show(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}
	all, err := groups.All(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	everyone, err := people.List(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Groups/Show", inertia.Props{"group": group, "groups": all, "people": everyone})
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("gid")
	if err != nil {
		return web.Fail(err)
	}
	group, err := groups.Delete(r, security.CurrentActor(r), id)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", fmt.Sprintf("Grupo %s excluído", group.Name))

	return web.Redirect(fmt.Sprintf("/w/%s/admin/groups", r.PathValue("ws")))
}
