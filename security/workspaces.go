package security

import (
	"context"
	"net/http"
	"slices"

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

	all, err := workspaces.ForUser(r, user.ID)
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
	// Lazy, so the conversation the page opens is already read when they count.
	inertia.Share(r, "workspaces", inertia.Lazy(func(ctx context.Context) ([]WorkspaceSwitcher, error) {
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
	side, err := conversations.ForSidebar(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Share(r, "conversations", side.Conversations)
	inertia.Share(r, "otherChannels", side.OtherChannels)
	inertia.Share(r, "members", side.People)
	drafts, err := messaging.Drafts(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	saved, err := messaging.Saved(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Share(r, "drafts", drafts)
	inertia.Share(r, "saved", saved)
	handles, err := groups.Handles(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Share(r, "groupHandles", handles)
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
