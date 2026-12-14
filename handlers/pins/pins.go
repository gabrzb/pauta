// Package pins pins a message to its conversation and unpins it.
package pins

import (
	"go.laravel.com/web"

	"app/security"
	"app/services/messaging"
)

func Store(r *web.Request) *web.Response {
	return pin(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return pin(r, false)
}

func pin(r *web.Request, pinned bool) *web.Response {
	id, err := r.PathInt("message")
	if err != nil {
		return web.Fail(err)
	}
	if err := messaging.Pin(r, security.CurrentActor(r), id, pinned); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
