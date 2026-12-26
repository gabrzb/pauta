package files

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/gabriel-vasile/mimetype"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"

	"app/lang"
	"app/models"
	"app/policies"
	"app/services/conversations"
	"app/services/platform"
)

var kinds = map[string]string{
	"application/pdf":          "pdf",
	"image/jpeg":               "image",
	"image/png":                "image",
	"image/gif":                "image",
	"image/webp":               "image",
	"image/heic":               "image",
	"text/csv":                 "spreadsheet",
	"application/vnd.ms-excel": "spreadsheet",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": "spreadsheet",
	"application/vnd.oasis.opendocument.spreadsheet":                    "spreadsheet",
	"text/plain":         "text",
	"application/msword": "text",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": "text",
	"application/vnd.oasis.opendocument.text":                                 "text",
}

var (
	ErrFull      = errors.New("The workspace has no more room for this file. Talk to an administrator.")
	ErrForbidden = errors.New("This kind of file can't be sent. Send a PDF, image, spreadsheet or text.")
	ErrRejected  = errors.New("The file doesn't match what was announced. Send it again.")
)

type TooLargeError struct{ MaxMB int }

func (e *TooLargeError) Error() string {
	return fmt.Sprintf("files: over the limit of %d MB", e.MaxMB)
}

func (e *TooLargeError) Text(ctx context.Context) string {
	return lang.T(ctx, "The file is over the limit of %d MB.", e.MaxMB)
}

func Kind(mime string) string {
	return kinds[baseType(mime)]
}

func baseType(mime string) string {
	mime, _, _ = strings.Cut(mime, ";")

	return strings.TrimSpace(mime)
}

type Upload struct {
	Attachment *models.Attachment
	storage.SignedRequest
}

func Start(ctx context.Context, actor *models.Actor, convID int64, name string, size int64, mime string) (*Upload, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Use(models.PermAttachments)); err != nil {
		return nil, err
	}
	conv, err := conversations.Member(ctx, actor, convID)
	if err != nil {
		return nil, err
	}
	if conv.ArchivedAt != nil {
		return nil, conversations.Archived(ctx)
	}
	mime = baseType(mime)
	if Kind(mime) == "" {
		return nil, ErrForbidden
	}
	if err := fits(ctx, actor.WorkspaceID, size); err != nil {
		return nil, err
	}

	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name))
	a := models.Attachment{
		WorkspaceID: actor.WorkspaceID, ConversationID: conv.ID, UploaderID: actor.UserID,
		Name: name, Size: size, Mime: mime, Status: models.AttachmentPending,
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &a); err != nil {
			return err
		}
		path := fmt.Sprintf("workspaces/%d/attachments/%d/%s", a.WorkspaceID, a.ID, safeName(name))

		return model.Update(ctx, &a, db.Values{"disk_path": path})
	})
	if err != nil {
		return nil, err
	}
	signed, err := storage.TemporaryUploadURLWithType(ctx, a.DiskPath, 10*time.Minute, mime)
	if err != nil {
		return nil, err
	}

	return &Upload{Attachment: &a, SignedRequest: signed}, nil
}

func fits(ctx context.Context, workspaceID, size int64) error {
	settings, err := platform.Settings(ctx)
	if err != nil {
		return err
	}
	if size > int64(settings.MaxFileMB)<<20 {
		return &TooLargeError{MaxMB: settings.MaxFileMB}
	}
	if settings.StorageGB == nil {
		return nil
	}
	// shortcut: uploads started at the same moment can go over by a file each, lock the workspace if that matters.
	used, err := db.Table("attachments").WhereEq("workspace_id", workspaceID).Sum[int64](ctx, "size")
	if err != nil {
		return err
	}
	if used+size > int64(*settings.StorageGB)<<30 {
		return ErrFull
	}

	return nil
}

// Kept is a checked copy of an upload, at a path no signed URL can write to.
type Kept struct {
	ID     int64
	Upload string
	Path   string
}

func Keep(ctx context.Context, actor *models.Actor, convID int64, ids []int64) ([]Kept, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	list, err := model.Query[models.Attachment]().WhereIn("id", ids).
		WhereEq("workspace_id", actor.WorkspaceID).WhereEq("conversation_id", convID).
		WhereEq("uploader_id", actor.UserID).WhereEq("status", models.AttachmentPending).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(list) != len(uniq(ids)) {
		return nil, auth.DenyAsNotFound()
	}

	var kept []Kept
	for _, a := range list {
		path, err := keep(ctx, &a)
		if err != nil {
			Drop(ctx, kept)
		}
		if errors.Is(err, ErrForbidden) || errors.Is(err, ErrRejected) {
			if err := discard(ctx, &a); err != nil {
				return nil, err
			}
			if err := deleteUploadLater(ctx, a.DiskPath); err != nil {
				return nil, err
			}
		}
		if err != nil {
			return nil, err
		}
		kept = append(kept, Kept{ID: a.ID, Upload: a.DiskPath, Path: path})
	}

	return kept, nil
}

// Drop deletes copies whose message didn't go out, even if the person has left.
func Drop(ctx context.Context, kept []Kept) {
	for _, k := range kept {
		_ = storage.Delete(context.WithoutCancel(ctx), k.Path)
	}
}

func Attach(ctx context.Context, actor *models.Actor, msg *models.Message, kept []Kept) error {
	for _, k := range kept {
		n, err := model.Query[models.Attachment]().WhereEq("id", k.ID).
			WhereEq("uploader_id", actor.UserID).WhereEq("conversation_id", msg.ConversationID).
			WhereEq("status", models.AttachmentPending).
			Update(ctx, db.Values{"status": models.AttachmentReady, "message_id": msg.ID, "disk_path": k.Path})
		if err != nil {
			return err
		}
		if n == 0 {
			return auth.DenyAsNotFound()
		}
		if err := deleteUploadLater(ctx, k.Upload); err != nil {
			return err
		}
	}

	return nil
}

// deleteUploadLater waits until the signed URL can't write the upload again.
func deleteUploadLater(ctx context.Context, path string) error {
	_, err := queue.Delay(time.Hour).Dispatch(ctx, DeleteUpload{Path: path})

	return err
}

func DownloadURL(ctx context.Context, actor *models.Actor, id int64) (string, error) {
	a, err := model.Query[models.Attachment]().WhereEq("workspace_id", actor.WorkspaceID).
		WhereEq("status", models.AttachmentReady).
		WhereIn("message_id", db.Table("messages").Select("id").WhereNull("deleted_at")).
		Find(ctx, id)
	if err != nil {
		return "", err
	}
	if _, err := conversations.Member(ctx, actor, a.ConversationID); err != nil {
		return "", err
	}

	return storage.TemporaryURL(ctx, a.DiskPath, 5*time.Minute)
}

func Forget(ctx context.Context, messageID int64) error {
	thread := db.Table("messages").Select("id").WhereEq("id", messageID).OrWhereEq("parent_id", messageID)
	ids, err := db.Table("attachments").WhereIn("message_id", thread).Pluck[int64](ctx, "id")
	if err != nil || len(ids) == 0 {
		return err
	}
	_, err = queue.Dispatch(ctx, DeleteAttachments{IDs: ids})

	return err
}

func keep(ctx context.Context, a *models.Attachment) (string, error) {
	// Before the copy too, so an oversized upload isn't copied.
	if err := hasSize(ctx, a.DiskPath, a.Size); err != nil {
		return "", err
	}
	dir, name := path.Split(a.DiskPath)
	dest := dir + rand.Text() + "/" + name
	err := storage.Copy(ctx, a.DiskPath, dest)
	if err == nil {
		err = hasSize(ctx, dest, a.Size)
	}
	if err == nil {
		err = hasAllowedType(ctx, dest)
	}
	if err != nil {
		Drop(ctx, []Kept{{Path: dest}})
	}

	return dest, err
}

func hasSize(ctx context.Context, path string, size int64) error {
	meta, err := storage.Stat(ctx, path)
	if errors.Is(err, fs.ErrNotExist) || err == nil && meta.Size != size {
		return ErrRejected
	}

	return err
}

func hasAllowedType(ctx context.Context, path string) error {
	file, err := storage.ReadStream(ctx, path)
	if err != nil {
		return err
	}
	defer file.Close()
	head := make([]byte, 3072)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return err
	}
	// Only the detected type itself: HTML and SVG descend from text/plain.
	if Kind(mimetype.Detect(head[:n]).String()) == "" {
		return ErrForbidden
	}

	return nil
}

func discard(ctx context.Context, a *models.Attachment) error {
	if err := storage.Delete(ctx, a.DiskPath); err != nil {
		return err
	}
	_, err := model.Query[models.Attachment]().WhereEq("id", a.ID).Delete(ctx)

	return err
}

var unsafe = regexp.MustCompile(`[^\p{L}\p{N}._-]+`)

func safeName(name string) string {
	name = strings.Trim(unsafe.ReplaceAllString(name, "-"), ".-")
	if r := []rune(name); len(r) > 100 {
		name = string(r[len(r)-100:])
	}
	if name == "" {
		return "arquivo"
	}

	return name
}

func uniq(ids []int64) map[int64]bool {
	set := make(map[int64]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}

	return set
}
