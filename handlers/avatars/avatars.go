package avatars

import (
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/security"
	"app/services/files"
	"app/support/picture"
)

type NewAvatar struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *NewAvatar) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Avatar,
		rule.Required.Message("Escolha uma foto."),
		rule.Mimes("jpg", "png", "gif").Message("Envie uma foto em JPG, PNG ou GIF."),
		rule.Max(5120).Message("A foto pode ter até 5 MB."),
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
		return web.Invalid("avatar", "Não foi possível usar esta foto. Envie uma imagem menor.")
	}
	actor := security.CurrentActor(r)
	original, err := form.Avatar.Store(r, storage.From(r), files.AvatarsDir(actor.UserID)+"/originals")
	if err != nil {
		return web.Fail(err)
	}
	if err := files.QueueAvatar(r, actor, original); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", "Foto enviada")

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
