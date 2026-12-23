package apimessages

import (
	"strconv"

	"go.laravel.com/web"

	"app/handlers/messages"
)

func Store(r *web.Request) *web.Response {
	msg, err := messages.Send(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"id": strconv.FormatInt(msg.ID, 10)})
}

func Update(r *web.Request) *web.Response {
	if err := messages.Edit(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func Destroy(r *web.Request) *web.Response {
	if err := messages.Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
