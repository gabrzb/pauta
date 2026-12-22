package people

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/services/conversations"
)

func Index(r *web.Request) *web.Response {
	actor := security.CurrentActor(r)
	list, err := conversations.Directory(r, actor)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("People/Index", inertia.Props{"members": list, "directory": actor.Can(models.PermDirectory)})
}
