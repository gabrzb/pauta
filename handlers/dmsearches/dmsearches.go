// Package dmsearches finds a text in the DMs of every workspace of a person.
package dmsearches

import (
	"go.laravel.com/web"

	"app/models"
	"app/services/search"
)

func Index(r *web.Request) *web.Response {
	term := []rune(r.URL.Query().Get("q"))
	matches, err := search.DMs(r, models.CurrentUser(r).ID, string(term[:min(len(term), 200)]))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(matches)
}
