package apireads

import (
	"go.laravel.com/web"

	"app/security"
	"app/services/conversations"
)

func Store(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	actor := security.CurrentActor(r)
	if _, err := conversations.Member(r, actor, id); err != nil {
		return web.Fail(err)
	}
	if err := conversations.MarkRead(r, actor, id); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
