package messaging

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/pagination"

	"app/models"
	"app/services/conversations"
)

type ThreadItem struct {
	Item
	Replies int `json:"replies"`
}

type DraftItem struct {
	Key      string `json:"key"`
	ConvID   string `json:"convId"`
	ParentID string `json:"parentId,omitempty"`
	Text     string `json:"text"`
}

const listSize = 50

func visible(actor *models.Actor) *model.Builder[models.Message] {
	return model.Query[models.Message]().WhereNull("messages.deleted_at").WhereIn("messages.conversation_id", conversations.ReadableBy(actor))
}

func threadsOf(userID int64) *db.Query {
	return db.Table("messages").Select("id").WhereEq("user_id", userID).WhereNull("parent_id").
		WhereExists(db.Table("messages as replies").WhereColumn("replies.parent_id", "=", "messages.id")).
		Union(db.Table("messages").Select("parent_id").WhereEq("user_id", userID).WhereNotNull("parent_id"))
}

func Threads(ctx context.Context, actor *models.Actor) ([]ThreadItem, error) {
	roots, err := visible(actor).WhereIn("messages.id", threadsOf(actor.UserID)).
		OrderByRaw("(select max(id) from messages as replies where replies.parent_id = messages.id and replies.deleted_at is null) desc nulls last").
		OrderByDesc("messages.id").Limit(listSize).Get(ctx)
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

func SavedItems(ctx context.Context, actor *models.Actor, page pagination.Page) (*pagination.Paginator[Item], error) {
	return paged(ctx, visible(actor).Join("saved_messages", "saved_messages.message_id", "=", "messages.id").
		WhereEq("saved_messages.user_id", actor.UserID).
		OrderByDesc("saved_messages.created_at").OrderByDesc("messages.id"), page)
}

func paged(ctx context.Context, query *model.Builder[models.Message], page pagination.Page) (*pagination.Paginator[Item], error) {
	list, err := query.Paginate(ctx, page)
	if err != nil {
		return nil, err
	}
	items, err := describe(ctx, list.Items())
	if err != nil {
		return nil, err
	}

	return pagination.New(items, list.Total(), page), nil
}

func DraftList(ctx context.Context, actor *models.Actor) ([]DraftItem, error) {
	rows, err := model.Query[models.Draft]().WhereEq("user_id", actor.UserID).
		WhereIn("conversation_id", conversations.ReadableBy(actor)).OrderByDesc("updated_at").Get(ctx)
	list := make([]DraftItem, len(rows))
	for i, d := range rows {
		list[i] = DraftItem{Key: models.IDString(d.ConversationID), ConvID: models.IDString(d.ConversationID), Text: d.Body}
		if d.ParentID != nil {
			list[i].ParentID = models.IDString(*d.ParentID)
			list[i].Key = "thread:" + list[i].ParentID
		}
	}

	return list, err
}

func Pinned(ctx context.Context, actor *models.Actor, convID int64, page pagination.Page) (*pagination.Paginator[Item], error) {
	if _, err := conversations.Member(ctx, actor, convID); err != nil {
		return nil, err
	}

	return paged(ctx, visible(actor).WhereEq("messages.conversation_id", convID).WhereNotNull("messages.pinned_at").
		OrderByDesc("messages.pinned_at").OrderByDesc("messages.id"), page)
}

func ids(messages []models.Message) []int64 {
	out := make([]int64, len(messages))
	for i, m := range messages {
		out[i] = m.ID
	}

	return out
}
