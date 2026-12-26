package logos

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services/platform"
)

type NewLogo struct {
	Logo *web.Upload `json:"logo"`
}

func (f *NewLogo) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Logo,
		rule.Required.Message("Choose an image."),
		rule.Mimes("jpg", "png").Message("Send the logo in PNG or JPG."),
		rule.Max(2048).Message("The logo can have up to 2 MB."),
	))
}

func Show(r *web.Request) *web.Response {
	settings, err := platform.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	if platform.LogoPath(settings) != "/logo/"+r.PathValue("file") {
		return web.Abort(404)
	}

	return web.DiskFile(storage.From(r), *settings.LogoPath).WithHeader("Cache-Control", "public, max-age=31536000, immutable")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewLogo]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := form.Logo.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	err = platform.SetLogo(r, models.CurrentUser(r), file)
	if errors.Is(err, platform.ErrBadLogo) {
		return web.Invalid("logo", err.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Logo changed"))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := platform.RemoveLogo(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "success", lang.T(r, "Logo removed"))

	return web.Back()
}
