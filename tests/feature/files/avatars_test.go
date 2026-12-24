package files_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services/files"
	"app/tests"
)

func photo(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		img.Set(x, h/2, color.RGBA{200, 30, 60, 255})
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}

	return buf.Bytes()
}

func TestAFinishedAvatarJobMayRunAgain(t *testing.T) {
	r := newRoom(t)
	ctx := r.client.Context()
	job := files.ResizeAvatar{UserID: r.carla.ID, Original: "avatars/originals/eu.png"}
	if err := storage.Put(ctx, job.Original, photo(t, 300, 300)); err != nil {
		t.Fatal(err)
	}
	if err := job.Handle(ctx); err != nil {
		t.Fatal(err)
	}
	first, _ := model.Find[models.User](ctx, r.carla.ID)

	if err := job.Handle(ctx); err != nil {
		t.Fatal(err)
	}
	if again, _ := model.Find[models.User](ctx, r.carla.ID); *again.AvatarPath != *first.AvatarPath {
		t.Errorf("the avatar went from %s to %s", *first.AvatarPath, *again.AvatarPath)
	}
}

func TestChangingThePhotoMakesASquareAvatar(t *testing.T) {
	r := newRoom(t)

	r.client.ActingAs(&r.carla).From("/w/atlas/profile").
		Upload("/w/atlas/profile/avatar", nil, webtest.File{Field: "avatar", Name: "eu.png", Content: photo(t, 800, 500)}).
		AssertOK()

	carla, err := model.Find[models.User](r.client.Context(), r.carla.ID)
	if err != nil || carla.AvatarPath == nil {
		t.Fatalf("avatar path = %v (%v)", carla.AvatarPath, err)
	}
	raw, err := storage.Get(r.client.Context(), *carla.AvatarPath)
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil || img.Bounds().Dx() != 256 || img.Bounds().Dy() != 256 {
		t.Errorf("avatar is not a 256x256 JPEG: %v (%v)", img, err)
	}
	for path, err := range storage.Files(r.client.Context(), fmt.Sprintf("avatars/%d/originals", r.carla.ID)) {
		t.Errorf("the original stayed at %s (%v)", path, err)
	}
	r.client.ActingAs(&r.carla).Get("/w/atlas/profile").AssertProp("profile.avatar", models.AvatarVersion(carla.AvatarPath))
}

func TestAPhotoMustBeAPicture(t *testing.T) {
	r := newRoom(t)

	r.client.ActingAs(&r.carla).From("/w/atlas/profile").
		Upload("/w/atlas/profile/avatar", nil, webtest.File{Field: "avatar", Name: "eu.png", Content: pdf}).
		AssertInvalid("avatar")
}

func TestPhotosAreForPeopleOfTheSameWorkspace(t *testing.T) {
	r := newRoom(t)
	r.client.ActingAs(&r.carla).From("/w/atlas/profile").
		Upload("/w/atlas/profile/avatar", nil, webtest.File{Field: "avatar", Name: "eu.png", Content: photo(t, 40, 40)})
	bruno := r.client.Create(factories.User)
	tests.Workspace(t, r.client, &bruno, "Feira")
	path := fmt.Sprintf("/people/%d/avatar", r.carla.ID)

	r.client.ActingAs(&r.owner).WithoutRedirects().Get("/w/atlas" + path).AssertStatus(http.StatusFound)
	r.client.ActingAs(&bruno).Get("/w/feira" + path).AssertNotFound()
	r.client.ActingAs(&r.carla).Get(fmt.Sprintf("/w/atlas/people/%d/avatar", r.owner.ID)).AssertNotFound()
}
