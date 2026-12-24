package files

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io/fs"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"

	"app/models"
	"app/support/picture"
)

const AvatarSize = 256

func AvatarsDir(userID int64) string {
	return fmt.Sprintf("avatars/%d", userID)
}

func QueueAvatar(ctx context.Context, actor *models.Actor, original string) error {
	_, err := queue.Dispatch(ctx, ResizeAvatar{UserID: actor.UserID, Original: original})

	return err
}

func AvatarURL(ctx context.Context, actor *models.Actor, userID int64) (string, error) {
	if _, err := models.ActiveMembers().WhereEq("workspace_id", actor.WorkspaceID).WhereEq("user_id", userID).First(ctx); err != nil {
		return "", err
	}
	user, err := model.Find[models.User](ctx, userID)
	if err != nil {
		return "", err
	}
	if user.AvatarPath == nil {
		return "", &db.NotFoundError{}
	}

	return storage.TemporaryURL(ctx, *user.AvatarPath, 5*time.Minute)
}

type ResizeAvatar struct {
	UserID   int64
	Original string
}

func (j ResizeAvatar) Handle(ctx context.Context) error {
	raw, err := storage.Get(ctx, j.Original)
	// An earlier run already finished the picture.
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	img, err := picture.Decode(bytes.NewReader(raw))
	if err != nil {
		return storage.Delete(ctx, j.Original)
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, picture.Scale(img, middle(img.Bounds()), AvatarSize, AvatarSize), &jpeg.Options{Quality: 85}); err != nil {
		return err
	}

	user, err := model.Find[models.User](ctx, j.UserID)
	if err != nil {
		return err
	}
	dest := fmt.Sprintf("%s/%s.jpg", AvatarsDir(j.UserID), rand.Text())
	if err := storage.Put(ctx, dest, out.Bytes()); err != nil {
		return err
	}
	old := user.AvatarPath
	if err := model.Update(ctx, &user, db.Values{"avatar_path": dest}); err != nil {
		return err
	}
	if old != nil {
		if err := storage.Delete(ctx, *old); err != nil {
			return err
		}
	}

	return storage.Delete(ctx, j.Original)
}

func middle(b image.Rectangle) image.Rectangle {
	side := min(b.Dx(), b.Dy())
	corner := b.Min.Add(image.Pt((b.Dx()-side)/2, (b.Dy()-side)/2))

	return image.Rectangle{Min: corner, Max: corner.Add(image.Pt(side, side))}
}
