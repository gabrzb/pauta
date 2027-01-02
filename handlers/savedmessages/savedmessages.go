package savedmessages

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/security"
	"app/services/messaging"
)

func Index(r *web.Request) *web.Response {
	items, err := messaging.SavedItems(r, security.CurrentActor(r), r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Messaging/Saved", inertia.Props{"items": items})
}

func Store(r *web.Request) *web.Response {
	return save(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return save(r, false)
}

func save(r *web.Request, saved bool) *web.Response {
	id, err := r.PathInt("message")
	if err != nil {
		return web.Fail(err)
	}
	if err := messaging.Save(r, security.CurrentActor(r), id, saved); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
