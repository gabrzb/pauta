package files

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/db"

	"app/models"
)

// File is an attachment as a message shows it.
type File struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	Kind string `json:"kind"`
}

// Shared is a file as the Arquivos page lists it, with where it was sent.
type Shared struct {
	File
	UserID string    `json:"userId"`
	ConvID string    `json:"convId"`
	TS     time.Time `json:"ts"`
}

type row struct {
	ID             int64
	MessageID      int64
	Name           string
	Size           int64
	Mime           string
	UploaderID     int64
	ConversationID int64
	CreatedAt      time.Time
}

func (r row) file() File {
	return File{ID: strconv.FormatInt(r.ID, 10), Name: r.Name, Size: r.Size, Kind: Kind(r.Mime)}
}

// ForMessages returns the files of messages ids, by message.
func ForMessages(ctx context.Context, ids []int64) (map[int64][]File, error) {
	rows, err := db.Table("attachments").WhereIn("message_id", ids).WhereEq("status", models.AttachmentReady).
		OrderBy("id").Get[row](ctx)
	if err != nil {
		return nil, err
	}
	byMessage := map[int64][]File{}
	for _, r := range rows {
		byMessage[r.MessageID] = append(byMessage[r.MessageID], r.file())
	}

	return byMessage, nil
}

// SharedWith returns the newest 500 files sent in the conversations the
// actor is in.
func SharedWith(ctx context.Context, actor *models.Actor) ([]Shared, error) {
	return shared(ctx, actor, func(q *db.Query) *db.Query { return q.Limit(500) })
}

// InConversation returns the newest 5 files sent in conversation convID, none
// when the actor isn't in it.
func InConversation(ctx context.Context, actor *models.Actor, convID int64) ([]Shared, error) {
	return shared(ctx, actor, func(q *db.Query) *db.Query {
		return q.WhereEq("attachments.conversation_id", convID).Limit(5)
	})
}

func shared(ctx context.Context, actor *models.Actor, narrow func(*db.Query) *db.Query) ([]Shared, error) {
	rows, err := narrow(db.Table("attachments").
		Join("messages", "messages.id", "=", "attachments.message_id").
		WhereEq("attachments.workspace_id", actor.WorkspaceID).WhereEq("attachments.status", models.AttachmentReady).
		WhereNull("messages.deleted_at").
		WhereIn("attachments.conversation_id", db.Table("conversation_members").Select("conversation_id").WhereEq("user_id", actor.UserID)).
		Select("attachments.id", "attachments.message_id", "attachments.name", "attachments.size", "attachments.mime",
			"attachments.uploader_id", "attachments.conversation_id", "attachments.created_at").
		OrderByDesc("attachments.id")).
		Get[row](ctx)
	list := make([]Shared, len(rows))
	for i, r := range rows {
		list[i] = Shared{
			File: r.file(), UserID: strconv.FormatInt(r.UploaderID, 10),
			ConvID: strconv.FormatInt(r.ConversationID, 10), TS: r.CreatedAt,
		}
	}

	return list, err
}
