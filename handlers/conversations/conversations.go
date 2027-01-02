package conversations

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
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
	id, _ := r.PathInt("id")

	return validation.For(f,
		rule.Field(&f.Name, channelName(r, id)...),
		rule.Field(&f.Topic, rule.Max(250)),
		rule.Field(&f.Description, rule.Max(1000)),
	), nil
}

func channelName(r *web.Request, ignore int64) []validation.Rule {
	return []validation.Rule{
		rule.Required.Message("Lowercase letters, numbers and hyphens, from 2 to 40 characters."),
		rule.Bail,
		rule.Regex(`^[a-z0-9-]{2,40}$`).Message("Lowercase letters, numbers and hyphens, from 2 to 40 characters."),
		model.Unique[models.Conversation]("name").Where("workspace_id", security.CurrentActor(r).WorkspaceID).Ignore(ignore).
			Message("There is already a channel with this name."),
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
		var shown *conversations.Summary
		if conv != nil {
			if shown, err = conversations.Describe(r, actor, conv); err != nil {
				return web.Fail(err)
			}
		}

		return inertia.Render("Conversations/Show", inertia.Props{"conversation": shown, "access": access, "messages": []any{}})
	}
	unread, err := conversations.FirstUnread(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}
	if err := conversations.MarkRead(r, actor, id); err != nil {
		return web.Fail(err)
	}
	var parentID int64
	if thread, ok := strings.CutPrefix(r.URL.Query().Get("panel"), "thread:"); ok {
		parentID, _ = strconv.ParseInt(thread, 10, 64)
	}
	if parentID > 0 {
		if err := messaging.ReadThread(r, actor.UserID, id, parentID); err != nil {
			return web.Fail(err)
		}
	}
	page := sync.OnceValues(func() (*messaging.Window, error) {
		from, _ := strconv.ParseInt(r.URL.Query().Get("from"), 10, 64)

		return messaging.Page(r, actor, id, from)
	})
	replies := sync.OnceValues(func() (*messaging.Window, error) {
		if parentID <= 0 {
			return &messaging.Window{}, nil
		}
		from, _ := strconv.ParseInt(r.URL.Query().Get("reply"), 10, 64)

		return messaging.Replies(r, actor, id, parentID, from)
	})

	props := inertia.Props{
		"access": access, "unread": unread,
		"conversation": func(ctx context.Context) (*conversations.Summary, error) {
			return conversations.Describe(ctx, actor, conv)
		},
		"messages": func(context.Context) ([]messaging.Item, error) {
			roots, err := page()
			if err != nil {
				return nil, err
			}
			thread, err := replies()
			if err != nil {
				return nil, err
			}

			return slices.Concat([]messaging.Item{}, roots.Messages, thread.Messages), nil
		},
		"older": older(page), "newer": newer(page), "olderReplies": older(replies), "newerReplies": newer(replies),
		"pinned": func(ctx context.Context) (*pagination.Paginator[messaging.Item], error) {
			list, err := messaging.Pinned(ctx, actor, id, r.Page(20))
			if err != nil {
				return nil, err
			}

			return list.WithQueryString(), nil
		},
		"files": func(ctx context.Context) ([]files.Shared, error) {
			return files.InConversation(ctx, actor, id)
		},
	}
	if conv.Kind != models.KindChannel {
		if actor.Role != models.RoleMessagesOnly {
			props["dms"] = func(ctx context.Context) ([]conversations.WorkspaceDMs, error) {
				return conversations.AllDMs(ctx, actor.UserID)
			}
		}
		props["common"] = func(ctx context.Context) ([]string, error) {
			return workspaces.InCommon(ctx, id)
		}
	}

	return inertia.Render("Conversations/Show", props)
}

func older(window func() (*messaging.Window, error)) func(context.Context) (int64, error) {
	return func(context.Context) (int64, error) {
		w, err := window()
		if err != nil {
			return 0, err
		}

		return w.Older, nil
	}
}

func newer(window func() (*messaging.Window, error)) func(context.Context) (bool, error) {
	return func(context.Context) (bool, error) {
		w, err := window()
		if err != nil {
			return false, err
		}

		return w.Newer, nil
	}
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
	actor := security.CurrentActor(r)
	conv, access, err := conversations.Open(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}
	if access != conversations.AccessMember || conv.Kind != models.KindChannel {
		return web.Fail(auth.DenyAsNotFound())
	}

	shown, err := conversations.Describe(r, actor, conv)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Conversations/Settings", inertia.Props{"conversation": shown})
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
	inertia.Flash(r, "success", lang.T(r, "Channel updated"))

	return web.Back()
}
