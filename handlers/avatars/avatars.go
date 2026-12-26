package avatars

import (
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/security"
	"app/services/files"
	"app/support/picture"
)

type NewAvatar struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *NewAvatar) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Avatar,
		rule.Required.Message("Choose a photo."),
		rule.Mimes("jpg", "png", "gif").Message("Send a photo in JPG, PNG or GIF."),
		rule.Max(5120).Message("Photos can have up to 5 MB."),
	))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewAvatar]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := form.Avatar.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	if err := picture.Check(file); err != nil {
		return web.Invalid("avatar", "We couldn't use this photo. Send a smaller image.")
	}
	actor := security.CurrentActor(r)
	original, err := form.Avatar.Store(r, storage.From(r), files.AvatarsDir(actor.UserID)+"/originals")
	if err != nil {
		return web.Fail(err)
	}
	if err := files.QueueAvatar(r, actor, original); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Photo sent"))

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("user")
	if err != nil {
		return web.Fail(err)
	}
	url, err := files.AvatarURL(r, security.CurrentActor(r), id)
	if err != nil {
		return web.Fail(err)
	}
	res := web.Redirect(url)
	res.Header.Set("Cache-Control", "private, max-age=240")

	return res
}
