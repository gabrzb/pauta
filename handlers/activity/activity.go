// Package activity is the Atividade page: mentions and replies to the actor's threads.
package activity

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/security"
	"app/services/messaging"
)

func Index(r *web.Request) *web.Response {
	notes, err := messaging.Activity(r, security.CurrentActor(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Messaging/Activity", inertia.Props{"items": notes})
}
