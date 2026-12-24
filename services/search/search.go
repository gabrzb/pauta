package search

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
	"app/services/conversations"
)

type Filters struct {
	Q     string
	From  int64
	In    int64
	Since string
	Type  string
	Zone  *time.Location
}

type Message struct {
	ID       string    `json:"id"`
	ConvID   string    `json:"convId"`
	ParentID *string   `json:"parentId"`
	UserID   string    `json:"userId"`
	Text     string    `json:"text"`
	TS       time.Time `json:"ts"`
}

type File struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	ConvID string `json:"convId"`
}

type Channel struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Members  int    `json:"members"`
	Archived bool   `json:"archived"`
}

type Person struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Title string `json:"title"`
}

type Results struct {
	Messages []Message `json:"mensagens"`
	Files    []File    `json:"arquivos"`
	Channels []Channel `json:"canais"`
	People   []Person  `json:"pessoas"`
}

func Search(ctx context.Context, actor *models.Actor, f Filters) (*Results, error) {
	f.Q = strings.TrimSpace(f.Q)
	res := &Results{Messages: []Message{}, Files: []File{}, Channels: []Channel{}, People: []Person{}}
	var err error
	filtered := f.Q != "" || f.From != 0 || f.In != 0 || f.Since != ""
	if wants(f, "mensagens") && filtered {
		if res.Messages, err = messages(ctx, actor, f); err != nil {
			return nil, err
		}
	}
	if wants(f, "arquivos") && (filtered || f.Type == "arquivos") {
		if res.Files, err = files(ctx, actor, f); err != nil {
			return nil, err
		}
	}
	if wants(f, "canais") && f.From == 0 && f.Since == "" {
		if res.Channels, err = channels(ctx, actor, f.Q); err != nil {
			return nil, err
		}
	}
	if wants(f, "pessoas") && f.In == 0 && f.Since == "" {
		if res.People, err = people(ctx, actor, f.Q); err != nil {
			return nil, err
		}
	}

	return res, nil
}

func wants(f Filters, kind string) bool {
	return f.Type == "" || f.Type == kind
}

func readable(actor *models.Actor) *db.Query {
	return db.Table("conversation_members").Select("conversation_members.conversation_id").
		Join("conversations", "conversations.id", "=", "conversation_members.conversation_id").
		WhereEq("conversations.workspace_id", actor.WorkspaceID).
		WhereEq("conversation_members.user_id", actor.UserID)
}

func messages(ctx context.Context, actor *models.Actor, f Filters) ([]Message, error) {
	type row struct {
		ID             int64
		ConversationID int64
		ParentID       *int64
		UserID         int64
		Body           string
		CreatedAt      time.Time
	}
	q := narrow(ctx, db.Table("messages").WhereNull("messages.deleted_at").
		WhereIn("messages.conversation_id", readable(actor)), "messages", "messages.user_id", f)
	if f.Q != "" {
		search := db.FullText{Columns: []string{"messages.body"}, Terms: f.Q, Mode: db.WebSearch, Language: "portuguese"}
		q = q.WhereFullText(search).OrderByRelevance(search)
	}
	rows, err := q.OrderByDesc("messages.id").Limit(20).
		Select("messages.id", "messages.conversation_id", "messages.parent_id", "messages.user_id", "messages.body", "messages.created_at").
		Get[row](ctx)
	list := make([]Message, len(rows))
	for i, r := range rows {
		list[i] = Message{ID: itoa(r.ID), ConvID: itoa(r.ConversationID), UserID: itoa(r.UserID), Text: r.Body, TS: r.CreatedAt}
		if r.ParentID != nil {
			list[i].ParentID = new(itoa(*r.ParentID))
		}
	}

	return list, err
}

type DMMatch struct {
	ID       string    `json:"id"`
	ConvID   string    `json:"convId"`
	ParentID string    `json:"parentId,omitempty"`
	Text     string    `json:"text"`
	TS       time.Time `json:"ts"`
}

func DMs(ctx context.Context, userID int64, term string) ([]DMMatch, error) {
	list := []DMMatch{}
	if term = strings.TrimSpace(term); term == "" {
		return list, nil
	}
	mine := db.Table("conversation_members").Select("conversation_members.conversation_id").
		Join("conversations", "conversations.id", "=", "conversation_members.conversation_id").
		WhereEq("conversation_members.user_id", userID).WhereNe("conversations.kind", models.KindChannel).
		WhereIn("conversations.workspace_id", models.EnterableWorkspaces(userID))
	rows, err := db.Table("messages").WhereNull("deleted_at").WhereIn("conversation_id", mine).
		WhereFullText(db.FullText{Columns: []string{"body"}, Terms: term, Mode: db.WebSearch, Language: "portuguese"}).
		SelectRaw("distinct on (conversation_id) id, conversation_id, parent_id, body, created_at").
		OrderBy("conversation_id").OrderByDesc("id").
		Get[struct {
		ID             int64
		ConversationID int64
		ParentID       *int64
		Body           string
		CreatedAt      time.Time
	}](ctx)
	for _, r := range rows {
		m := DMMatch{ID: itoa(r.ID), ConvID: itoa(r.ConversationID), Text: r.Body, TS: r.CreatedAt}
		if r.ParentID != nil {
			m.ParentID = itoa(*r.ParentID)
		}
		list = append(list, m)
	}

	return list, err
}

func files(ctx context.Context, actor *models.Actor, f Filters) ([]File, error) {
	type row struct {
		ID             int64
		Name           string
		Size           int64
		ConversationID int64
	}
	q := narrow(ctx, db.Table("attachments").Join("messages", "messages.id", "=", "attachments.message_id").
		WhereEq("attachments.workspace_id", actor.WorkspaceID).WhereEq("attachments.status", models.AttachmentReady).
		WhereNull("messages.deleted_at").WhereIn("attachments.conversation_id", readable(actor)),
		"attachments", "attachments.uploader_id", f)
	if f.Q != "" {
		q = q.WhereLike("attachments.name", "%"+escapeLike(f.Q)+"%", false)
	}
	rows, err := q.OrderByDesc("attachments.id").Limit(10).
		Select("attachments.id", "attachments.name", "attachments.size", "attachments.conversation_id").Get[row](ctx)
	list := make([]File, len(rows))
	for i, r := range rows {
		list[i] = File{ID: itoa(r.ID), Name: r.Name, Size: r.Size, ConvID: itoa(r.ConversationID)}
	}

	return list, err
}

func narrow(ctx context.Context, q *db.Query, table, author string, f Filters) *db.Query {
	if f.From != 0 {
		q = q.WhereEq(author, f.From)
	}
	if f.In != 0 {
		q = q.WhereEq(table+".conversation_id", f.In)
	}
	now := date.Now(ctx)
	switch f.Since {
	case "hoje":
		today := now.In(f.Zone)
		q = q.WhereGe(table+".created_at", time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, f.Zone))
	case "7d":
		q = q.WhereGe(table+".created_at", now.Add(-7*24*time.Hour))
	case "30d":
		q = q.WhereGe(table+".created_at", now.Add(-30*24*time.Hour))
	}

	return q
}

func channels(ctx context.Context, actor *models.Actor, term string) ([]Channel, error) {
	type row struct {
		ID         int64
		Name       string
		Members    int
		ArchivedAt *time.Time
	}
	q := db.Table("conversations").WhereEq("conversations.workspace_id", actor.WorkspaceID).
		WhereEq("conversations.kind", models.KindChannel)
	mine := db.Table("conversation_members").Select("conversation_id").WhereEq("user_id", actor.UserID)
	if conversations.Browses(actor) {
		q = q.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereEq("conversations.private", false).OrWhereGroup(func(q *db.Query) *db.Query {
				return q.WhereIn("conversations.id", mine)
			})
		})
	} else {
		q = q.WhereIn("conversations.id", mine)
	}
	if term != "" {
		q = q.WhereLike("conversations.name", "%"+escapeLike(term)+"%", false)
	}
	rows, err := q.Select("conversations.id", "conversations.name", "conversations.archived_at").
		SelectRaw("(select count(*) from conversation_members where conversation_members.conversation_id = conversations.id) as members").
		OrderBy("conversations.name").Limit(5).Get[row](ctx)
	list := make([]Channel, len(rows))
	for i, r := range rows {
		list[i] = Channel{ID: itoa(r.ID), Name: r.Name, Members: r.Members, Archived: r.ArchivedAt != nil}
	}

	return list, err
}

func people(ctx context.Context, actor *models.Actor, term string) ([]Person, error) {
	type row struct {
		UserID int64
		Name   string
		Title  string
	}
	q := db.Table("workspace_members").Join("users", "users.id", "=", "workspace_members.user_id").
		WhereEq("workspace_members.workspace_id", actor.WorkspaceID).WhereNull("workspace_members.removed_at").
		WhereEq("workspace_members.access_state", models.AccessActive)
	if !actor.Can(models.PermDirectory) {
		q = q.WhereIn("workspace_members.user_id", db.Table("conversation_members").Select("user_id").
			WhereIn("conversation_id", readable(actor)))
	}
	if term != "" {
		q = q.WhereLike("users.name", "%"+escapeLike(term)+"%", false)
	}
	rows, err := q.Select("workspace_members.user_id", "users.name", "workspace_members.title").
		OrderBy("users.name").Limit(5).Get[row](ctx)
	list := make([]Person, len(rows))
	for i, r := range rows {
		list[i] = Person{ID: itoa(r.UserID), Name: r.Name, Title: r.Title}
	}

	return list, err
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
