package messaging

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/conversations"
	"app/services/files"
)

// PageSize is how many messages a conversation shows at a time.
const PageSize = 50

// Item is a message as the frontend shows it. The body goes out raw, never
// as HTML: the frontend renders the restricted Markdown itself.
type Item struct {
	ID          string       `json:"id"`
	ConvID      string       `json:"convId"`
	UserID      string       `json:"userId"`
	ParentID    string       `json:"parentId,omitempty"`
	TS          time.Time    `json:"ts"`
	Text        string       `json:"text"`
	Edited      bool         `json:"edited"`
	Pinned      bool         `json:"pinned"`
	Reactions   []Reaction   `json:"reactions"`
	Attachments []files.File `json:"attachments"`
}

type Reaction struct {
	Emoji string   `json:"emoji"`
	Users []string `json:"users"`
}

// Page returns up to PageSize messages of conversation convID before the
// message before (the newest when 0), oldest first, followed by their thread
// replies. Older is the cursor for the page before it, 0 when there's none.
func Page(ctx context.Context, actor *models.Actor, convID, before int64) (items []Item, older int64, err error) {
	conv, err := conversations.Member(ctx, actor, convID)
	if err != nil {
		return nil, 0, err
	}
	q := model.Query[models.Message]().WhereEq("conversation_id", conv.ID).WhereNull("parent_id").WhereNull("deleted_at")
	if before > 0 {
		q = q.WhereLt("id", before)
	}
	top, err := q.OrderByDesc("id").Limit(PageSize + 1).Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	if len(top) > PageSize {
		top = top[:PageSize]
		older = top[PageSize-1].ID
	}
	ids := make([]int64, len(top))
	for i, m := range top {
		ids[i] = m.ID
	}
	replies, err := model.Query[models.Message]().WhereIn("parent_id", ids).WhereNull("deleted_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, 0, err
	}

	messages := make([]models.Message, 0, len(top)+len(replies))
	for i := len(top) - 1; i >= 0; i-- {
		messages = append(messages, top[i])
	}
	messages = append(messages, replies...)
	items, err = describe(ctx, messages)

	return items, older, err
}

// Saved returns the IDs of the messages the actor saved in their workspace.
func Saved(ctx context.Context, actor *models.Actor) ([]string, error) {
	ids, err := db.Table("saved_messages").Join("messages", "messages.id", "=", "saved_messages.message_id").
		Join("conversations", "conversations.id", "=", "messages.conversation_id").
		WhereEq("saved_messages.user_id", actor.UserID).WhereEq("conversations.workspace_id", actor.WorkspaceID).
		WhereNull("messages.deleted_at").
		OrderBy("saved_messages.created_at").
		Pluck[int64](ctx, "saved_messages.message_id")
	saved := make([]string, len(ids))
	for i, id := range ids {
		saved[i] = strconv.FormatInt(id, 10)
	}

	return saved, err
}

func describe(ctx context.Context, messages []models.Message) ([]Item, error) {
	items := make([]Item, len(messages))
	if len(messages) == 0 {
		return items, nil
	}
	ids := make([]int64, len(messages))
	for i, m := range messages {
		ids[i] = m.ID
	}
	rows, err := db.Table("reactions").WhereIn("message_id", ids).OrderBy("created_at").
		Get[struct {
		MessageID int64
		UserID    int64
		Emoji     string
	}](ctx)
	if err != nil {
		return nil, err
	}
	attachments, err := files.ForMessages(ctx, ids)
	if err != nil {
		return nil, err
	}
	reactions := map[int64][]Reaction{}
	for _, r := range rows {
		list := reactions[r.MessageID]
		i := 0
		for i < len(list) && list[i].Emoji != r.Emoji {
			i++
		}
		if i == len(list) {
			list = append(list, Reaction{Emoji: r.Emoji})
		}
		list[i].Users = append(list[i].Users, strconv.FormatInt(r.UserID, 10))
		reactions[r.MessageID] = list
	}

	for i, m := range messages {
		items[i] = Item{
			ID: strconv.FormatInt(m.ID, 10), ConvID: strconv.FormatInt(m.ConversationID, 10), UserID: strconv.FormatInt(m.UserID, 10),
			TS: m.CreatedAt, Text: m.Body, Edited: m.EditedAt != nil, Pinned: m.PinnedAt != nil,
			Reactions: reactions[m.ID], Attachments: attachments[m.ID],
		}
		if items[i].Reactions == nil {
			items[i].Reactions = []Reaction{}
		}
		if items[i].Attachments == nil {
			items[i].Attachments = []files.File{}
		}
		if m.ParentID != nil {
			items[i].ParentID = strconv.FormatInt(*m.ParentID, 10)
		}
	}

	return items, nil
}
