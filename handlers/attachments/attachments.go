// Package attachments lists the files sent in a person's conversations and
// downloads them.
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

// Show sends the browser to a 5-minute link to the file, after checking the
// person is in its conversation.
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
