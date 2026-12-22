// Package conversations shows channels and DMs, creates channels and edits
// their settings.
package conversations

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/conversations"
	"app/services/files"
	"app/services/messaging"
	"app/services/workspaces"
)

type NewChannel struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Private     bool   `json:"private"`
}

func (f *NewChannel) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, channelName(r, 0)...),
		rule.Field(&f.Description, rule.Max(1000)),
	), nil
}

type ChannelSettings struct {
	Name        string `json:"name"`
	Topic       string `json:"topic"`
	Description string `json:"description"`
}

func (f *ChannelSettings) Rules(r *web.Request) (validation.Rules, error) {
	// Update has already refused a bad ID.
	id, _ := r.PathInt("id")

	return validation.For(f,
		rule.Field(&f.Name, channelName(r, id)...),
		rule.Field(&f.Topic, rule.Max(250)),
		rule.Field(&f.Description, rule.Max(1000)),
	), nil
}

// channelName checks a channel name, unique in the workspace but for channel ignore.
func channelName(r *web.Request, ignore int64) []validation.Rule {
	return []validation.Rule{
		rule.Required.Message("Letras minúsculas, números e hífen, de 2 a 40 caracteres."),
		rule.Bail,
		rule.Regex(`^[a-z0-9-]{2,40}$`).Message("Letras minúsculas, números e hífen, de 2 a 40 caracteres."),
		model.Unique[models.Conversation]("name").Where("workspace_id", security.CurrentActor(r).WorkspaceID).Ignore(ignore).
			Message("Já existe um canal com esse nome."),
	}
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	conv, access, err := conversations.Open(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}
	if access != conversations.AccessMember {
		return inertia.Render("Conversations/Show", inertia.Props{"conversation": conv, "access": access, "messages": []any{}})
	}
	unread, err := conversations.FirstUnread(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}
	if err := conversations.MarkRead(r, actor, id); err != nil {
		return web.Fail(err)
	}
	if thread, ok := strings.CutPrefix(r.URL.Query().Get("painel"), "thread:"); ok {
		if parentID, err := strconv.ParseInt(thread, 10, 64); err == nil {
			if err := messaging.ReadThread(r, actor.UserID, id, parentID); err != nil {
				return web.Fail(err)
			}
		}
	}
	from, _ := strconv.ParseInt(r.URL.Query().Get("desde"), 10, 64)
	window, err := messaging.Page(r, actor, id, from)
	if err != nil {
		return web.Fail(err)
	}
	pinned, err := messaging.Pinned(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"conversation": conv, "access": access, "pinned": pinned, "unread": unread,
		"messages": window.Messages, "older": window.Older, "newer": window.Newer,
	}
	if conv.Kind != models.KindChannel {
		// A DM is shown beside the DMs of every workspace, but to an employee, who has only theirs.
		if actor.Role != models.RoleMessagesOnly {
			props["dms"] = func(ctx context.Context) ([]conversations.WorkspaceDMs, error) {
				return conversations.AllDMs(ctx, actor.UserID)
			}
		}
		props["files"] = func(ctx context.Context) ([]files.Shared, error) {
			return files.InConversation(ctx, actor, id)
		}
		props["common"] = func(ctx context.Context) ([]string, error) {
			return workspaces.InCommon(ctx, id)
		}
	}

	return inertia.Render("Conversations/Show", props)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewChannel]()
	if err != nil {
		return web.Fail(err)
	}
	conv, err := conversations.Create(r, security.CurrentActor(r), conversations.Channel{
		Name: form.Name, Description: strings.TrimSpace(form.Description), Private: form.Private,
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/w/%s/c/%d", r.PathValue("ws"), conv.ID))
}

func Edit(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	conv, access, err := conversations.Open(r, security.CurrentActor(r), id)
	if err != nil {
		return web.Fail(err)
	}
	if access != conversations.AccessMember || conv.Kind != models.KindChannel {
		return web.Fail(auth.DenyAsNotFound())
	}

	return inertia.Render("Conversations/Settings", inertia.Props{"conversation": conv})
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ChannelSettings]()
	if err != nil {
		return web.Fail(err)
	}
	err = conversations.Update(r, security.CurrentActor(r), id, conversations.Channel{
		Name: form.Name, Topic: strings.TrimSpace(form.Topic), Description: strings.TrimSpace(form.Description),
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Canal atualizado")

	return web.Back()
}
