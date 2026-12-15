// Package people is the Pessoas page, the workspace's directory.
package people

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/conversations"
)

// Index lists the people the actor may find. They replace the shared
// "members" on this page, so the profile panel knows each of them.
func Index(r *web.Request) *web.Response {
	actor := security.CurrentActor(r)
	list, err := conversations.Directory(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("People/Index", inertia.Props{"members": list, "directory": actor.Can(models.PermDirectory)})
}
