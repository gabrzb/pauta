package platform

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/policies"
	"app/support/picture"
)

// logoHeight is twice what the screens and e-mails show, for dense displays.
const logoHeight = 64

// ErrBadLogo refuses a file that isn't a picture the platform can use.
var ErrBadLogo = errors.New("Não foi possível usar esta imagem. Envie um PNG ou JPG de até 4000 pixels de lado, no máximo 8 vezes mais largo que alto.")

// SetLogo makes the picture in file the platform's logo.
func SetLogo(ctx context.Context, user *models.User, file io.ReadSeeker) error {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return err
	}
	// The size is checked before decoding: a small file can unfold into gigabytes.
	size, _, err := image.DecodeConfig(file)
	if err != nil || size.Width < 1 || size.Height < 1 || size.Width > 4000 || size.Height > 4000 || size.Width > 8*size.Height {
		return ErrBadLogo
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	img, _, err := image.Decode(file)
	if err != nil {
		return ErrBadLogo
	}
	height := min(logoHeight, size.Height)
	var out bytes.Buffer
	if err := png.Encode(&out, picture.Scale(img, img.Bounds(), max(1, size.Width*height/size.Height), height)); err != nil {
		return err
	}
	path := "platform/" + rand.Text() + ".png"
	if err := storage.Put(ctx, path, out.Bytes()); err != nil {
		return err
	}

	return replaceLogo(ctx, user, &path, "logo.updated")
}

// RemoveLogo brings the built-in logo back.
func RemoveLogo(ctx context.Context, user *models.User) error {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return err
	}

	return replaceLogo(ctx, user, nil, "logo.removed")
}

func replaceLogo(ctx context.Context, user *models.User, path *string, action string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		settings, err := model.Query[models.Settings]().LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		old := settings.LogoPath
		if old == nil && path == nil {
			return nil
		}
		if err := model.Update(ctx, &settings, db.Values{"logo_path": path}); err != nil {
			return err
		}
		if err := record(ctx, user.ID, action, nil); err != nil || old == nil {
			return err
		}

		return db.AfterCommit(ctx, func(ctx context.Context) error { return storage.Delete(ctx, *old) })
	})
}
