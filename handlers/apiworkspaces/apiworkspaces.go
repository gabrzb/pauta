package apiworkspaces

import (
	"strconv"

	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/conversations"
	"app/services/workspaces"
)

type Workspace struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Initials string `json:"initials"`
	conversations.WorkspaceUnread
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	mine, err := workspaces.ForUser(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	unread, err := conversations.UnreadByWorkspace(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	list := make([]Workspace, len(mine))
	for i, ws := range mine {
		list[i] = Workspace{Slug: ws.Slug, Name: ws.Name, Initials: ws.Initials(), WorkspaceUnread: unread[ws.ID]}
	}

	return web.JSON(map[string]any{
		"user":       map[string]string{"id": strconv.FormatInt(user.ID, 10), "name": user.Name, "email": user.Email},
		"workspaces": list,
	})
}

func Show(r *web.Request) *web.Response {
	actor := security.CurrentActor(r)
	side, err := conversations.ForSidebar(r, actor)
	if err != nil {
		return web.Fail(err)
	}
	can := make(map[models.Permission]bool, len(models.Permissions))
	for _, perm := range models.Permissions {
		can[perm] = actor.Can(perm)
	}

	return web.JSON(map[string]any{
		"role": actor.Role, "can": can,
		"conversations": side.Conversations, "other_channels": side.OtherChannels, "people": side.People,
	})
}
