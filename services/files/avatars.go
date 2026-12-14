package files

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"

	"app/models"
)

// AvatarSize is the side, in pixels, of the square photo people see.
const AvatarSize = 256

// AvatarsDir is where userID's photos live. A person keeps one photo across
// their workspaces, so it sits outside any workspace's prefix.
func AvatarsDir(userID int64) string {
	return fmt.Sprintf("avatars/%d", userID)
}

// QueueAvatar turns the photo the actor uploaded, at original, into their
// avatar in the background.
func QueueAvatar(ctx context.Context, actor *models.Actor, original string) error {
	_, err := queue.Dispatch(ctx, ResizeAvatar{UserID: actor.UserID, Original: original})

	return err
}

// AvatarURL returns a 5-minute link to the photo of userID, for someone in
// the same workspace. Anyone else, or someone without a photo, is not found.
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

// ResizeAvatar crops a person's uploaded photo to a square, scales it to
// AvatarSize and makes it their avatar, deleting the upload and the old photo.
type ResizeAvatar struct {
	UserID   int64
	Original string
}

func (j ResizeAvatar) Handle(ctx context.Context) error {
	raw, err := storage.Get(ctx, j.Original)
	if err != nil {
		return err
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		// Not a picture after all: there's nothing to retry.
		return storage.Delete(ctx, j.Original)
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, square(img, AvatarSize), &jpeg.Options{Quality: 85}); err != nil {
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

// square crops the middle of img to a square and scales it to side pixels,
// averaging the source pixels each one covers.
func square(img image.Image, side int) image.Image {
	b := img.Bounds()
	crop := min(b.Dx(), b.Dy())
	x0, y0 := b.Min.X+(b.Dx()-crop)/2, b.Min.Y+(b.Dy()-crop)/2

	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	for y := range side {
		sy0, sy1 := y0+y*crop/side, max(y0+(y+1)*crop/side, y0+y*crop/side+1)
		for x := range side {
			sx0, sx1 := x0+x*crop/side, max(x0+(x+1)*crop/side, x0+x*crop/side+1)
			var r, g, bl, a, n uint32
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					cr, cg, cb, ca := img.At(sx, sy).RGBA()
					r, g, bl, a, n = r+cr, g+cg, bl+cb, a+ca, n+1
				}
			}
			dst.Set(x, y, color.RGBA64{uint16(r / n), uint16(g / n), uint16(bl / n), uint16(a / n)})
		}
	}

	return dst
}
