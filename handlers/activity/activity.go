// Package activity is the Atividade page: mentions and replies to the
// person's threads, in every workspace of theirs.
package activity

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services/messaging"
)

func Index(r *web.Request) *web.Response {
	notes, err := messaging.Activity(r, models.CurrentUser(r).ID, r.URL.Query().Get("tipo"), messaging.ActivitySize)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Messaging/Activity", inertia.Props{"items": notes})
}
