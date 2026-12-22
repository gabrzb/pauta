package messaging

import (
	"context"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/conversations"
)

// ThreadItem is a thread on the Threads page, with how many replies it has.
type ThreadItem struct {
	Item
	Replies int `json:"replies"`
}

// DraftItem is an unsent message on the Rascunhos page.
type DraftItem struct {
	Key      string `json:"key"`
	ConvID   string `json:"convId"`
	ParentID string `json:"parentId,omitempty"`
	Text     string `json:"text"`
}

const listSize = 50

// readable is the conversations of the actor's workspace they are in: every
// personal list shows only messages from those.
func readable(actor *models.Actor) *db.Query {
	return db.Table("conversation_members").Select("conversation_members.conversation_id").
		Join("conversations", "conversations.id", "=", "conversation_members.conversation_id").
		WhereEq("conversations.workspace_id", actor.WorkspaceID).
		WhereEq("conversation_members.user_id", actor.UserID)
}

func visible(actor *models.Actor) *model.Builder[models.Message] {
	return model.Query[models.Message]().WhereNull("messages.deleted_at").WhereIn("messages.conversation_id", readable(actor))
}

// threadsOf is the threads userID started or answered.
func threadsOf(userID int64) *db.Query {
	return db.Table("messages").Select("id").WhereEq("user_id", userID).WhereNull("parent_id").
		WhereExists(db.Table("messages as replies").WhereColumn("replies.parent_id", "=", "messages.id")).
		Union(db.Table("messages").Select("parent_id").WhereEq("user_id", userID).WhereNotNull("parent_id"))
}

// Threads lists the threads the actor started or answered, newest first.
func Threads(ctx context.Context, actor *models.Actor) ([]ThreadItem, error) {
	roots, err := visible(actor).WhereIn("messages.id", threadsOf(actor.UserID)).OrderByDesc("messages.id").Limit(listSize).Get(ctx)
	if err != nil {
		return nil, err
	}
	type count struct {
		ParentID int64
		Replies  int
	}
	counts, err := db.Table("messages").WhereIn("parent_id", ids(roots)).WhereNull("deleted_at").
		Select("parent_id").SelectRaw("count(*) as replies").GroupBy("parent_id").Get[count](ctx)
	if err != nil {
		return nil, err
	}
	items, err := describe(ctx, roots)
	list := make([]ThreadItem, len(items))
	for i, item := range items {
		list[i] = ThreadItem{Item: item}
		for _, c := range counts {
			if c.ParentID == roots[i].ID {
				list[i].Replies = c.Replies
			}
		}
	}

	return list, err
}

// SavedItems lists the actor's saved messages they still may read, newest save first.
func SavedItems(ctx context.Context, actor *models.Actor) ([]Item, error) {
	order, err := db.Table("saved_messages").WhereEq("user_id", actor.UserID).
		OrderByDesc("created_at").Pluck[int64](ctx, "message_id")
	if err != nil {
		return nil, err
	}
	rows, err := visible(actor).WhereIn("messages.id", order).Get(ctx)
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]models.Message, len(rows))
	for _, m := range rows {
		byID[m.ID] = m
	}
	sorted := make([]models.Message, 0, len(rows))
	for _, id := range order {
		if m, ok := byID[id]; ok {
			sorted = append(sorted, m)
		}
	}

	return describe(ctx, sorted)
}

// DraftList lists the actor's drafts in conversations they are still in.
func DraftList(ctx context.Context, actor *models.Actor) ([]DraftItem, error) {
	rows, err := model.Query[models.Draft]().WhereEq("user_id", actor.UserID).
		WhereIn("conversation_id", readable(actor)).OrderByDesc("updated_at").Get(ctx)
	list := make([]DraftItem, len(rows))
	for i, d := range rows {
		list[i] = DraftItem{Key: strconv.FormatInt(d.ConversationID, 10), ConvID: strconv.FormatInt(d.ConversationID, 10), Text: d.Body}
		if d.ParentID != nil {
			list[i].ParentID = strconv.FormatInt(*d.ParentID, 10)
			list[i].Key = "thread:" + list[i].ParentID
		}
	}

	return list, err
}

// Pinned lists the pinned messages of a conversation the actor is in, newest pin first.
func Pinned(ctx context.Context, actor *models.Actor, convID int64) ([]Item, error) {
	if _, err := conversations.Member(ctx, actor, convID); err != nil {
		return nil, err
	}
	rows, err := visible(actor).WhereEq("messages.conversation_id", convID).WhereNotNull("messages.pinned_at").
		OrderByDesc("messages.pinned_at").Get(ctx)
	if err != nil {
		return nil, err
	}

	return describe(ctx, rows)
}

func ids(messages []models.Message) []int64 {
	out := make([]int64, len(messages))
	for i, m := range messages {
		out[i] = m.ID
	}

	return out
}
