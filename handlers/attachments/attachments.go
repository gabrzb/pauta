package attachments

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/security"
	"app/services/files"
)

func Index(r *web.Request) *web.Response {
	shared, err := files.SharedWith(r, security.CurrentActor(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Files/Index", inertia.Props{"files": shared})
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	url, err := files.DownloadURL(r, security.CurrentActor(r), id)
	if err != nil {
		return web.Fail(err)
	}
	res := web.Redirect(url)
	res.Header.Set("Cache-Control", "no-store")

	return res
}
