package search

import (
	"context"
	"strings"
	"time"
	"unicode"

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
	Messages []Message `json:"messages"`
	Files    []File    `json:"files"`
	Channels []Channel `json:"channels"`
	People   []Person  `json:"people"`
}

func Search(ctx context.Context, actor *models.Actor, f Filters) (*Results, error) {
	f.Q = strings.TrimSpace(f.Q)
	res := &Results{Messages: []Message{}, Files: []File{}, Channels: []Channel{}, People: []Person{}}
	var err error
	filtered := f.Q != "" || f.From != 0 || f.In != 0 || f.Since != ""
	if wants(f, "messages") && filtered {
		if res.Messages, err = messages(ctx, actor, f); err != nil {
			return nil, err
		}
	}
	if wants(f, "files") && (filtered || f.Type == "files") {
		if res.Files, err = files(ctx, actor, f); err != nil {
			return nil, err
		}
	}
	if wants(f, "channels") && f.From == 0 && f.Since == "" {
		if res.Channels, err = channels(ctx, actor, f.Q); err != nil {
			return nil, err
		}
	}
	if wants(f, "people") && f.In == 0 && f.Since == "" {
		if res.People, err = people(ctx, actor, f.Q); err != nil {
			return nil, err
		}
	}

	return res, nil
}

func wants(f Filters, kind string) bool {
	return f.Type == "" || f.Type == kind
}

// A message can be in any language, so every language's rules apply to the term, as they do to body_words.
const termWords = "(websearch_to_tsquery('portuguese', ?) || websearch_to_tsquery('english', ?) || websearch_to_tsquery('spanish', ?))"

func matching(q *db.Query, term string) (matches *db.Query, wanted string) {
	wanted, unwanted := splitTerm(term)
	if unwanted != "" {
		q = q.WhereRaw("not (messages.body_words @@ "+termWords+")", unwanted, unwanted, unwanted)
	}
	if wanted != "" || unwanted == "" {
		q = q.WhereRaw("messages.body_words @@ "+termWords, wanted, wanted, wanted)
	}

	return q, wanted
}

// The exclusions leave the term because, inside it, each language would negate only its own variations.
func splitTerm(term string) (wanted, unwanted string) {
	var search, exclude []string
	or := false
	for term = strings.TrimLeftFunc(term, separates); term != ""; term = strings.TrimLeftFunc(term, separates) {
		rest := strings.TrimLeft(term, "-")
		excluded := rest != term
		var word string
		if quoted, ok := strings.CutPrefix(rest, `"`); ok {
			word, term, _ = strings.Cut(quoted, `"`)
			word = `"` + word + `"`
		} else {
			end := strings.IndexFunc(rest, func(r rune) bool { return r == '"' || separates(r) })
			if end < 0 {
				end = len(rest)
			}
			word, term = rest[:end], rest[end:]
		}
		switch {
		case !strings.ContainsFunc(word, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }):
		case excluded:
			exclude = append(exclude, word)
		case strings.EqualFold(word, "or"):
			or = true
		default:
			if or && len(search) > 0 {
				search = append(search, "or")
			}
			or = false
			search = append(search, word)
		}
	}

	return strings.Join(search, " "), strings.Join(exclude, " or ")
}

// websearch_to_tsquery skips these operators, so a hyphen right after one still excludes.
func separates(r rune) bool {
	return unicode.IsSpace(r) || strings.ContainsRune("!&|()<", r)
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
		WhereIn("messages.conversation_id", conversations.ReadableBy(actor)), "messages", "messages.user_id", f)
	if f.Q != "" {
		var wanted string
		if q, wanted = matching(q, f.Q); wanted != "" {
			q = q.OrderByRaw("ts_rank(messages.body_words, "+termWords+") desc", wanted, wanted, wanted)
		}
	}
	rows, err := q.OrderByDesc("messages.id").Limit(20).
		Select("messages.id", "messages.conversation_id", "messages.parent_id", "messages.user_id", "messages.body", "messages.created_at").
		Get[row](ctx)
	list := make([]Message, len(rows))
	for i, r := range rows {
		list[i] = Message{ID: models.IDString(r.ID), ConvID: models.IDString(r.ConversationID), UserID: models.IDString(r.UserID), Text: r.Body, TS: r.CreatedAt}
		if r.ParentID != nil {
			list[i].ParentID = new(models.IDString(*r.ParentID))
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
	q, _ := matching(db.Table("messages").WhereNull("deleted_at").WhereIn("conversation_id", mine), term)
	rows, err := q.SelectRaw("distinct on (conversation_id) id, conversation_id, parent_id, body, created_at").
		OrderBy("conversation_id").OrderByDesc("id").
		Get[struct {
		ID             int64
		ConversationID int64
		ParentID       *int64
		Body           string
		CreatedAt      time.Time
	}](ctx)
	for _, r := range rows {
		m := DMMatch{ID: models.IDString(r.ID), ConvID: models.IDString(r.ConversationID), Text: r.Body, TS: r.CreatedAt}
		if r.ParentID != nil {
			m.ParentID = models.IDString(*r.ParentID)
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
		WhereNull("messages.deleted_at").WhereIn("attachments.conversation_id", conversations.ReadableBy(actor)),
		"attachments", "attachments.uploader_id", f)
	if f.Q != "" {
		q = q.WhereLike("attachments.name", "%"+escapeLike(f.Q)+"%", false)
	}
	rows, err := q.OrderByDesc("attachments.id").Limit(10).
		Select("attachments.id", "attachments.name", "attachments.size", "attachments.conversation_id").Get[row](ctx)
	list := make([]File, len(rows))
	for i, r := range rows {
		list[i] = File{ID: models.IDString(r.ID), Name: r.Name, Size: r.Size, ConvID: models.IDString(r.ConversationID)}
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
	case "today":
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
		list[i] = Channel{ID: models.IDString(r.ID), Name: r.Name, Members: r.Members, Archived: r.ArchivedAt != nil}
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
			WhereIn("conversation_id", conversations.ReadableBy(actor)))
	}
	if term != "" {
		q = q.WhereLike("users.name", "%"+escapeLike(term)+"%", false)
	}
	rows, err := q.Select("workspace_members.user_id", "users.name", "workspace_members.title").
		OrderBy("users.name").Limit(5).Get[row](ctx)
	list := make([]Person, len(rows))
	for i, r := range rows {
		list[i] = Person{ID: models.IDString(r.UserID), Name: r.Name, Title: r.Title}
	}

	return list, err
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
