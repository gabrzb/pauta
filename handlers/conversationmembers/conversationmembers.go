// Package conversationmembers lets a person join a public channel and leave one.
package conversationmembers

import (
	"fmt"

	"go.laravel.com/web"

	"app/security"
	"app/services/conversations"
	"app/services/workspaces"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	conv, err := conversations.Join(r, security.CurrentActor(r), id)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/w/%s/c/%d", r.PathValue("ws"), conv.ID))
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if _, err := conversations.Leave(r, security.CurrentActor(r), id); err != nil {
		return web.Fail(err)
	}

	return home(r)
}

// home is where someone lands after leaving a channel: #geral, or the
// workspace's start page when they left #geral too.
func home(r *web.Request) *web.Response {
	general, err := workspaces.GeneralChannelID(r, security.CurrentActor(r).WorkspaceID)
	if err != nil || general == 0 {
		return web.Redirect("/w/" + r.PathValue("ws"))
	}

	return web.Redirect(fmt.Sprintf("/w/%s/c/%d", r.PathValue("ws"), general))
}
