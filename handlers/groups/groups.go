package groups

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/lang"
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
		rule.Field(&f.Name, rule.Required.Message("Give the group a name."), rule.Min(3), rule.Max(80)),
		rule.Field(&f.Handle,
			rule.Regex(`^[a-z0-9]+(-[a-z0-9]+)*$`).Message("Lowercase letters, numbers and hyphens."), rule.Min(2), rule.Max(40)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.Unit, rule.Max(80)),
		rule.Field(&f.Profile, rule.Required, rule.In(models.GroupProfiles...)),
		rule.Field(&f.UserIDs, rule.Required.Message("Select at least one person."), rule.Max(500)),
		rule.Field(&f.ChannelIDs, rule.Max(50)),
	)
}

func Index(r *web.Request) *web.Response {
	actor := security.CurrentActor(r)
	all, err := groups.All(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	ungrouped, err := people.Ungrouped(r, actor, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	var shown []int64
	for _, g := range all {
		for _, id := range g.Members[:min(len(g.Members), 4)] {
			userID, _ := strconv.ParseInt(id, 10, 64)
			shown = append(shown, userID)
		}
	}
	faces, err := people.ByIDs(r, actor, shown)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Groups/Index", inertia.Props{"groups": all, "ungrouped": ungrouped, "people": faces})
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
		return web.Invalid("handle", "Choose a handle with at least 2 letters or numbers.")
	}
	group, err := groups.Create(r, security.CurrentActor(r), groups.NewGroup{
		Name: name, Handle: handle, Description: strings.TrimSpace(form.Description), Unit: strings.TrimSpace(form.Unit),
		OwnerID: form.OwnerID, Profile: form.Profile, UserIDs: form.UserIDs, ChannelIDs: form.ChannelIDs, OwnChannel: form.OwnChannel,
	})
	if errors.Is(err, groups.ErrHandleTaken) {
		return web.Invalid("handle", err.Error())
	}
	if elsewhere, ok := errors.AsType[*access.AdministersElsewhere](err); ok {
		return web.Invalid("user_ids", elsewhere.Text(r))
	}
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	err = jobs.SendDirectMessages(r, actor, form.UserIDs, lang.In(lang.General(r), "You joined the group %s. Use @%s to talk to the whole group.", group.Name, group.Handle), rand.Text())
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Group %s created with %d people", group.Name, len(form.UserIDs)))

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
	inertia.Flash(r, "toast", lang.T(r, "Group %s deleted", group.Name))

	return web.Redirect(fmt.Sprintf("/w/%s/admin/groups", r.PathValue("ws")))
}
