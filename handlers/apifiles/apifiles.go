package apifiles

import (
	"go.laravel.com/web"

	"app/security"
	"app/services/files"
)

// Show answers with an address that opens the file for a few minutes.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	url, err := files.DownloadURL(r, security.CurrentActor(r), id)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"url": url})
}
