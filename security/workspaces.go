package security

import (
	"context"
	"net/http"
	"slices"
	"sync"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services/access"
	"app/services/conversations"
	"app/services/groups"
	"app/services/messaging"
	"app/services/platform"
	"app/services/workspaces"
)

type actorKey struct{}

type WorkspaceSwitcher struct {
	models.Workspace
	Initials string `json:"initials"`
	conversations.WorkspaceUnread
}

type ResolveWorkspace struct{}

func (ResolveWorkspace) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	ws, member, err := workspaces.Membership(r, r.PathValue("ws"), user.ID)
	if db.IsNotFound(err) {
		suspended, err := workspaces.SuspendedFor(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		if slices.ContainsFunc(suspended, func(ws models.Workspace) bool { return ws.Slug == r.PathValue("ws") }) {
			return web.Redirect(HomePath)
		}

		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := workspaces.Touch(r, member); err != nil {
		return web.Fail(err)
	}
	actor, err := access.LoadActor(r, member)
	if err != nil {
		return web.Fail(err)
	}

	can := make(map[models.Permission]bool, len(models.Permissions))
	for _, perm := range models.Permissions {
		can[perm] = actor.Can(perm)
	}
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: platform.Name(r, settings), TitleTemplate: "%s"})
	inertia.Share(r, "workspace", WorkspaceSwitcher{Workspace: *ws, Initials: ws.Initials()})
	// Lazy, so only a page pays for them, and the conversation it opens is already read when they count.
	inertia.Share(r, "workspaces", inertia.Lazy(func(ctx context.Context) ([]WorkspaceSwitcher, error) {
		all, err := workspaces.ForUser(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		unread, err := conversations.UnreadByWorkspace(ctx, user.ID)
		switcher := make([]WorkspaceSwitcher, len(all))
		for i, w := range all {
			switcher[i] = WorkspaceSwitcher{Workspace: w, Initials: w.Initials(), WorkspaceUnread: unread[w.ID]}
		}

		return switcher, err
	}))
	inertia.Share(r, "newMentions", inertia.Lazy(func(ctx context.Context) (int, error) {
		return messaging.NewMentions(ctx, user.ID)
	}))
	inertia.Share(r, "mentions", inertia.Optional(func(ctx context.Context) ([]messaging.Note, error) {
		return messaging.Activity(ctx, user.ID, messaging.KindMention, messaging.InboxSize)
	}))
	inertia.Share(r, "role", actor.Role)
	inertia.Share(r, "can", can)
	side := sync.OnceValues(func() (*conversations.Sidebar, error) { return conversations.ForSidebar(r, actor) })
	inertia.Share(r, "conversations", inertia.Lazy(func(context.Context) ([]conversations.Summary, error) {
		s, err := side()
		if err != nil {
			return nil, err
		}

		return s.Conversations, nil
	}))
	inertia.Share(r, "otherChannels", inertia.Lazy(func(context.Context) ([]conversations.Summary, error) {
		s, err := side()
		if err != nil {
			return nil, err
		}

		return s.OtherChannels, nil
	}))
	inertia.Share(r, "members", inertia.Lazy(func(context.Context) ([]conversations.Person, error) {
		s, err := side()
		if err != nil {
			return nil, err
		}

		return s.People, nil
	}))
	inertia.Share(r, "drafts", inertia.Lazy(func(ctx context.Context) (map[string]string, error) {
		return messaging.Drafts(ctx, actor)
	}))
	inertia.Share(r, "saved", inertia.Lazy(func(ctx context.Context) ([]string, error) {
		return messaging.Saved(ctx, actor)
	}))
	inertia.Share(r, "groupHandles", inertia.Lazy(func(ctx context.Context) ([]groups.Handle, error) {
		return groups.Handles(ctx, actor)
	}))
	inertia.Share(r, "findable", inertia.Optional(func(ctx context.Context) ([]conversations.Person, error) {
		return conversations.Directory(ctx, actor)
	}))
	prefs := user.Prefs()
	inertia.Share(r, "prefs", prefs)
	inertia.ViewData(r, "theme", prefs.Theme)
	inertia.ViewData(r, "density", prefs.Density)

	return next(r.WithContext(context.WithValue(r.Context(), actorKey{}, actor)))
}

func CurrentActor(ctx context.Context) *models.Actor {
	actor, _ := ctx.Value(actorKey{}).(*models.Actor)

	return actor
}

type RequireAdmin struct{}

func (RequireAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.AuthorizeFor(r, CurrentActor(r), policies.Administer()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
