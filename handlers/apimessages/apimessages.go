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
