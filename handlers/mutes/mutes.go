// Package mutes silences a conversation's unread count for the person in it.
package mutes

import (
	"go.laravel.com/web"

	"app/security"
	"app/services/conversations"
)

func Store(r *web.Request) *web.Response {
	return mute(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return mute(r, false)
}

func mute(r *web.Request, muted bool) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	if err := conversations.Mute(r, security.CurrentActor(r), id, muted); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
