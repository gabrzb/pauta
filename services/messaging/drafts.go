package messaging

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/conversations"
)

// SaveDraft keeps what the actor is writing in a conversation, or in the
// thread of parentID. An empty body drops the draft.
func SaveDraft(ctx context.Context, actor *models.Actor, convID int64, parentID *int64, body string) error {
	conv, err := conversations.Member(ctx, actor, convID)
	if err != nil {
		return err
	}
	if parentID != nil {
		if _, err := model.Query[models.Message]().WhereEq("conversation_id", conv.ID).WhereNull("parent_id").Find(ctx, *parentID); err != nil {
			return err
		}
	}

	if strings.TrimSpace(body) == "" {
		q := db.Table("drafts").WhereEq("user_id", actor.UserID).WhereEq("conversation_id", conv.ID)
		if parentID == nil {
			q = q.WhereNull("parent_id")
		} else {
			q = q.WhereEq("parent_id", *parentID)
		}
		_, err := q.Delete(ctx)
		return err
	}
	_, err = db.Table("drafts").Upsert(ctx,
		[]db.Values{{"user_id": actor.UserID, "conversation_id": conv.ID, "parent_id": parentID, "body": body, "updated_at": date.Now(ctx)}},
		[]string{"user_id", "conversation_id", "parent_id"},
		[]string{"body", "updated_at"},
	)

	return err
}

// Drafts returns the actor's drafts in their workspace, keyed as the
// composer keys them: the conversation's ID, or "thread:" and the message's.
func Drafts(ctx context.Context, actor *models.Actor) (map[string]string, error) {
	rows, err := model.Query[models.Draft]().WhereEq("user_id", actor.UserID).
		WhereIn("conversation_id", db.Table("conversations").Select("id").WhereEq("workspace_id", actor.WorkspaceID)).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	drafts := make(map[string]string, len(rows))
	for _, d := range rows {
		key := fmt.Sprint(d.ConversationID)
		if d.ParentID != nil {
			key = fmt.Sprintf("thread:%d", *d.ParentID)
		}
		drafts[key] = d.Body
	}

	return drafts, nil
}
