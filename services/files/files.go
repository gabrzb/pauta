// Package files holds attachments and avatars in the bucket: uploads straight
// from the browser, the check of what really arrived, and authorized downloads.
package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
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

	"app/models"
	"app/policies"
	"app/services/conversations"
	"app/services/platform"
)

// kinds are the types an attachment may have, by what the file holds, and
// how the screens show each.
var kinds = map[string]string{
	"application/pdf":          "pdf",
	"image/jpeg":               "imagem",
	"image/png":                "imagem",
	"image/gif":                "imagem",
	"image/webp":               "imagem",
	"image/heic":               "imagem",
	"text/csv":                 "planilha",
	"application/vnd.ms-excel": "planilha",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": "planilha",
	"application/vnd.oasis.opendocument.spreadsheet":                    "planilha",
	"text/plain":         "texto",
	"application/msword": "texto",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": "texto",
	"application/vnd.oasis.opendocument.text":                                 "texto",
}

var (
	// ErrFull is a file that no longer fits in the workspace's share of the disk.
	ErrFull      = errors.New("O workspace não tem mais espaço para este arquivo. Fale com quem administra.")
	ErrForbidden = errors.New("Esse tipo de arquivo não pode ser enviado. Envie PDF, imagem, planilha ou texto.")
	// ErrRejected is a file whose upload didn't match what was announced.
	ErrRejected = errors.New("O arquivo enviado não confere com o anunciado. Envie de novo.")
)

// TooLargeError is a file over the platform's limit.
type TooLargeError struct{ MaxMB int }

func (e *TooLargeError) Error() string {
	return fmt.Sprintf("O arquivo passa do limite de %d MB.", e.MaxMB)
}

// Kind is how the screens show a file of type mime: pdf, imagem, planilha or texto.
func Kind(mime string) string {
	mime, _, _ = strings.Cut(mime, ";")

	return kinds[strings.TrimSpace(mime)]
}

// Upload is where the browser sends a pending attachment's bytes.
type Upload struct {
	Attachment *models.Attachment
	storage.SignedRequest
}

// Start registers a file the actor is about to attach in conversation convID
// and returns where the browser uploads it, for the next 10 minutes.
func Start(ctx context.Context, actor *models.Actor, convID int64, name string, size int64, mime string) (*Upload, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Use(models.PermAttachments)); err != nil {
		return nil, err
	}
	conv, err := conversations.Member(ctx, actor, convID)
	if err != nil {
		return nil, err
	}
	if conv.ArchivedAt != nil {
		return nil, conversations.ErrArchived
	}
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
	signed, err := storage.TemporaryUploadURL(ctx, a.DiskPath, 10*time.Minute)
	if err != nil {
		return nil, err
	}

	return &Upload{Attachment: &a, SignedRequest: signed}, nil
}

// fits refuses a file over the platform's limits: its own size, or what the
// workspace already holds plus it.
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

// Check makes sure the actor's pending uploads ids, in conversation convID,
// hold what was announced: the size and an allowed type, read from the
// bytes. A file that fails is deleted, and so is its record. Another
// person's upload is not found.
func Check(ctx context.Context, actor *models.Actor, convID int64, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	list, err := model.Query[models.Attachment]().WhereIn("id", ids).
		WhereEq("workspace_id", actor.WorkspaceID).WhereEq("conversation_id", convID).
		WhereEq("uploader_id", actor.UserID).WhereEq("status", models.AttachmentPending).
		Get(ctx)
	if err != nil {
		return err
	}
	if len(list) != len(uniq(ids)) {
		return auth.DenyAsNotFound()
	}

	for _, a := range list {
		err := arrived(ctx, &a)
		if errors.Is(err, ErrForbidden) || errors.Is(err, ErrRejected) {
			if err := discard(ctx, &a); err != nil {
				return err
			}
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// Attach gives the checked uploads ids to message msg, in msg's transaction.
func Attach(ctx context.Context, actor *models.Actor, msg *models.Message, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	n, err := model.Query[models.Attachment]().WhereIn("id", ids).
		WhereEq("uploader_id", actor.UserID).WhereEq("conversation_id", msg.ConversationID).
		WhereEq("status", models.AttachmentPending).
		Update(ctx, db.Values{"status": models.AttachmentReady, "message_id": msg.ID})
	if err == nil && n != int64(len(uniq(ids))) {
		return auth.DenyAsNotFound()
	}

	return err
}

// DownloadURL returns a 5-minute link to attachment id, for an actor in its
// conversation. Anything else is not found.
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

// Forget queues the deletion of the files of message messageID and its
// thread, once they're deleted.
func Forget(ctx context.Context, messageID int64) error {
	thread := db.Table("messages").Select("id").WhereEq("id", messageID).OrWhereEq("parent_id", messageID)
	ids, err := db.Table("attachments").WhereIn("message_id", thread).Pluck[int64](ctx, "id")
	if err != nil || len(ids) == 0 {
		return err
	}
	_, err = queue.Dispatch(ctx, DeleteAttachments{IDs: ids})

	return err
}

// arrived compares the uploaded object with what the actor announced.
func arrived(ctx context.Context, a *models.Attachment) error {
	meta, err := storage.Stat(ctx, a.DiskPath)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrRejected
	}
	if err != nil {
		return err
	}
	if meta.Size != a.Size {
		return ErrRejected
	}

	file, err := storage.ReadStream(ctx, a.DiskPath)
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

// discard deletes a rejected upload's object and record.
func discard(ctx context.Context, a *models.Attachment) error {
	if err := storage.Delete(ctx, a.DiskPath); err != nil {
		return err
	}
	_, err := model.Query[models.Attachment]().WhereEq("id", a.ID).Delete(ctx)

	return err
}

var unsafe = regexp.MustCompile(`[^\p{L}\p{N}._-]+`)

// safeName keeps a file name to one path segment of letters, digits, dots,
// hyphens and underscores, so it can't leave the attachment's prefix.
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
