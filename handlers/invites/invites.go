package invites

import (
	"errors"
	"fmt"
	"net/url"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/workspaces"
)

type NewInvites struct {
	Emails []string `json:"emails"`
}

func (f *NewInvites) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Emails, rule.Required, rule.Max(50), rule.Each(
		rule.Email.Message("E-mail inválido."), rule.Max(255), rule.Distinct,
	)))
}

func Show(r *web.Request) *web.Response {
	code := r.PathValue("code")
	user := models.CurrentUser(r)
	preview, err := workspaces.Find(r, code, user)
	if errors.Is(err, workspaces.ErrInvalidInvite) {
		return inertia.Render("Workspaces/Invite", inertia.Props{"invite": nil})
	}
	if err != nil {
		return web.Fail(err)
	}

	invite := inertia.Props{
		"code":      code,
		"workspace": preview.Workspace,
		"initials":  preview.Workspace.Initials(),
		"inviter":   preview.Inviter,
		"members":   preview.Members,
		"channels":  preview.Channels,
	}
	if user == nil {
		security.Intend(r, "/convite/"+url.PathEscape(code))
	} else {
		invite["role"] = workspaces.RoleFor(&preview.Workspace, user)
	}

	return inertia.Render("Workspaces/Invite", inertia.Props{"invite": invite})
}

// Store e-mails an invite to each address, from the workspace's admin area.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewInvites]()
	if err != nil {
		return web.Fail(err)
	}
	ws, err := model.Find[models.Workspace](r, security.CurrentActor(r).WorkspaceID)
	if err != nil {
		return web.Fail(err)
	}

	for _, email := range form.Emails {
		if err := workspaces.InviteByEmail(r, &ws, models.CurrentUser(r), email); err != nil {
			return web.Fail(err)
		}
	}
	sent := "1 convite enviado"
	if len(form.Emails) > 1 {
		sent = fmt.Sprintf("%d convites enviados", len(form.Emails))
	}
	inertia.Flash(r, "success", sent)

	return web.Back()
}
