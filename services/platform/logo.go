package platform

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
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

const logoHeight = 64

var ErrBadLogo = errors.New("Não foi possível usar esta imagem. Envie um PNG ou JPG de até 4000 pixels de lado, no máximo 8 vezes mais largo que alto.")

func SetLogo(ctx context.Context, user *models.User, file io.ReadSeeker) error {
	if err := auth.AuthorizeFor(ctx, user, policies.ManageWorkspaces()); err != nil {
		return err
	}
	img, err := picture.Decode(file)
	if err != nil {
		return ErrBadLogo
	}
	size := img.Bounds().Size()
	if size.X > 4000 || size.Y > 4000 || size.X > 8*size.Y {
		return ErrBadLogo
	}
	height := min(logoHeight, size.Y)
	var out bytes.Buffer
	if err := png.Encode(&out, picture.Scale(img, img.Bounds(), max(1, size.X*height/size.Y), height)); err != nil {
		return err
	}
	path := "platform/" + rand.Text() + ".png"
	if err := storage.Put(ctx, path, out.Bytes()); err != nil {
		return err
	}

	return replaceLogo(ctx, user, &path, "logo.updated")
}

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
