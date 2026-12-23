package apiconversations

import (
	"strconv"

	"go.laravel.com/web"

	"app/security"
	"app/services/conversations"
	"app/services/messaging"
)

// Show returns the last messages, or with ?from= everything since that one.
// It marks nothing as read: an app also loads conversations nobody is looking at.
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
		return web.JSON(map[string]any{"conversation": conv, "access": access, "messages": []any{}})
	}
	unread, err := conversations.FirstUnread(r, actor, id)
	if err != nil {
		return web.Fail(err)
	}
	from, _ := strconv.ParseInt(r.URL.Query().Get("from"), 10, 64)
	window, err := messaging.Page(r, actor, id, from)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"conversation": conv, "access": access, "first_unread": strconv.FormatInt(unread, 10),
		"messages": window.Messages, "older": strconv.FormatInt(window.Older, 10), "newer": window.Newer,
	})
}
