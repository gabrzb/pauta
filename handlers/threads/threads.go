// Package threads is the Threads page: the threads the actor started or answered.
package threads

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/security"
	"app/services/messaging"
)

func Index(r *web.Request) *web.Response {
	list, err := messaging.Threads(r, security.CurrentActor(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Messaging/Threads", inertia.Props{"items": list})
}
