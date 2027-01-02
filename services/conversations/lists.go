package conversations

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/lang"
	"app/models"
)

type Summary struct {
	ID          int64                   `json:"id,string"`
	Kind        models.ConversationKind `json:"kind"`
	Name        string                  `json:"name"`
	Topic       string                  `json:"topic"`
	Description string                  `json:"description"`
	Private     bool                    `json:"private"`
	Archived    bool                    `json:"archived"`
	Members     []string                `json:"members"`
	MemberCount int                     `json:"memberCount"`
	CreatedBy   int64                   `json:"createdBy,string"`
	CreatedAt   string                  `json:"createdAt"`
	Muted       bool                    `json:"muted"`
	Unread      int                     `json:"unread"`
	Mentions    int                     `json:"mentions"`
	Last        string                  `json:"last,omitempty"`
	LastAt      *time.Time              `json:"lastAt,omitempty"`
}

type Person struct {
	ID         int64       `json:"id,string"`
	Name       string      `json:"name"`
	Initials   string      `json:"initials"`
	Title      string      `json:"title"`
	Email      string      `json:"email"`
	Status     string      `json:"status"`
	Presence   string      `json:"presence"`
	LastSeenAt *time.Time  `json:"lastSeenAt"`
	Role       models.Role `json:"role"`
	AvatarPath *string     `json:"-"`
	Avatar     string      `json:"avatar"`
}

// ReadableBy selects the IDs of the conversations the actor is in.
func ReadableBy(actor *models.Actor) *db.Query {
	return db.Table("conversation_members").Select("conversation_members.conversation_id").
		Join("conversations", "conversations.id", "=", "conversation_members.conversation_id").
		WhereEq("conversations.workspace_id", actor.WorkspaceID).
		WhereEq("conversation_members.user_id", actor.UserID)
}

func open(actor *models.Actor) *model.Builder[models.Conversation] {
	return model.Query[models.Conversation]().WhereEq("workspace_id", actor.WorkspaceID).WhereNull("archived_at")
}

func Mine(ctx context.Context, actor *models.Actor) ([]Summary, error) {
	mine, err := open(actor).WhereIn("id", ReadableBy(actor)).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	return summaries(ctx, actor, mine)
}

func OtherChannels(ctx context.Context, actor *models.Actor) ([]Summary, error) {
	if !Browses(actor) {
		return []Summary{}, nil
	}
	others, err := open(actor).WhereEq("kind", models.KindChannel).WhereEq("private", false).
		WhereNotIn("id", ReadableBy(actor)).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	return summaries(ctx, actor, others)
}

// People are the actor and everyone in the same open conversations.
func People(ctx context.Context, actor *models.Actor) ([]Person, error) {
	ids, err := db.Table("conversation_members").Distinct().
		WhereIn("conversation_id", ReadableBy(actor).WhereNull("conversations.archived_at")).
		Pluck[int64](ctx, "user_id")
	if err != nil {
		return nil, err
	}

	return peopleByID(ctx, actor.WorkspaceID, append(ids, actor.UserID))
}

// seated are the seats of the active workspace members: a removed member keeps theirs.
func seated(workspaceID int64, convIDs []int64) *db.Query {
	return db.Table("conversation_members as cm").
		JoinOn("workspace_members as wm", func(q *db.Query) *db.Query {
			return q.WhereColumn("wm.user_id", "=", "cm.user_id").WhereEq("wm.workspace_id", workspaceID).WhereNull("wm.removed_at")
		}).
		WhereIn("cm.conversation_id", convIDs)
}

// summaries leaves Members empty for channels, which may have the whole workspace.
func summaries(ctx context.Context, actor *models.Actor, convs []models.Conversation) ([]Summary, error) {
	list := make([]Summary, len(convs))
	if len(convs) == 0 {
		return list, nil
	}
	var ids, dms []int64
	for _, c := range convs {
		ids = append(ids, c.ID)
		if c.Kind != models.KindChannel {
			dms = append(dms, c.ID)
		}
	}

	type total struct {
		ConversationID int64
		Members        int
		Muted          bool
	}
	totals, err := seated(actor.WorkspaceID, ids).
		SelectRaw("cm.conversation_id, count(*) as members, coalesce(bool_or(cm.muted) filter (where cm.user_id = ?), false) as muted", actor.UserID).
		GroupBy("cm.conversation_id").Get[total](ctx)
	if err != nil {
		return nil, err
	}
	of := map[int64]total{}
	for _, t := range totals {
		of[t.ConversationID] = t
	}
	members := map[int64][]int64{}
	nameOf := map[int64]string{}
	if len(dms) > 0 {
		seats, err := seated(actor.WorkspaceID, dms).Join("users", "users.id", "=", "cm.user_id").
			Select("cm.conversation_id", "cm.user_id", "users.name").OrderBy("cm.id").
			Get[struct {
			ConversationID int64
			UserID         int64
			Name           string
		}](ctx)
		if err != nil {
			return nil, err
		}
		for _, s := range seats {
			members[s.ConversationID] = append(members[s.ConversationID], s.UserID)
			nameOf[s.UserID] = s.Name
		}
	}
	unread, err := unreadCounts(ctx, actor.UserID, ids)
	if err != nil {
		return nil, err
	}
	last, err := lastMessages(ctx, dms)
	if err != nil {
		return nil, err
	}

	for i, c := range convs {
		s := Summary{
			ID: c.ID, Kind: c.Kind, Topic: c.Topic, Description: c.Description, Private: c.Private,
			Archived: c.ArchivedAt != nil, Members: []string{}, MemberCount: of[c.ID].Members, CreatedBy: c.CreatedBy,
			CreatedAt: c.CreatedAt.Format("2006-01-02"), Muted: of[c.ID].Muted, Unread: unread[c.ID].Count,
			Mentions: unread[c.ID].Mentions,
		}
		var others []string
		for _, id := range members[c.ID] {
			s.Members = append(s.Members, models.IDString(id))
			if id != actor.UserID {
				others = append(others, nameOf[id])
			}
		}
		if c.Name != nil {
			s.Name = *c.Name
		} else {
			s.Name = strings.Join(others, ", ")
		}
		if s.Muted {
			s.Unread = 0
		}
		if m, ok := last[c.ID]; ok {
			if m.Body == "" {
				m.Body = lang.T(ctx, "File")
			}
			s.Last = m.Body
			s.LastAt = &m.CreatedAt
			switch {
			case m.UserID == actor.UserID:
				s.Last = lang.T(ctx, "You: %s", m.Body)
			case c.Kind == models.KindGroupDM:
				s.Last = strings.Fields(nameOf[m.UserID] + " ?")[0] + ": " + m.Body
			}
		}
		list[i] = s
	}

	return list, nil
}

type lastMessage struct {
	ConversationID int64
	UserID         int64
	Body           string
	CreatedAt      time.Time
}

func lastMessages(ctx context.Context, dms []int64) (map[int64]lastMessage, error) {
	last := map[int64]lastMessage{}
	if len(dms) == 0 {
		return last, nil
	}
	rows, err := db.Table("messages").
		SelectRaw("distinct on (conversation_id) conversation_id, user_id, left(body, 120) as body, created_at").
		WhereIn("conversation_id", dms).WhereNull("parent_id").WhereNull("deleted_at").
		OrderBy("conversation_id").OrderByDesc("id").
		Get[lastMessage](ctx)
	for _, r := range rows {
		last[r.ConversationID] = r
	}

	return last, err
}

type unreadCount struct {
	ConversationID int64
	Count          int
	Mentions       int
}

// unread is counted for each conversation apart: joined, Postgres reads every message instead of the index.
const unread = `from messages m where m.conversation_id = cm.conversation_id and m.parent_id is null and m.deleted_at is null
	and m.user_id <> cm.user_id and m.id > coalesce(cm.last_read_message_id, 0)`

func unreadCounts(ctx context.Context, userID int64, ids []int64) (map[int64]unreadCount, error) {
	rows, err := db.Select[unreadCount](ctx, `select cm.conversation_id, u.count, u.mentions from conversation_members cm
		cross join lateral (select count(*) as count,
			count(*) filter (where exists (select 1 from message_mentions mm where mm.message_id = m.id
				and (mm.user_id = cm.user_id or mm.kind = ?
					or mm.group_id in (select group_id from group_members where user_id = cm.user_id)))) as mentions
			`+unread+`) u
		where cm.user_id = ? and cm.conversation_id in (?)`, models.MentionChannel, userID, db.In(ids))
	if err != nil {
		return nil, err
	}
	counts := map[int64]unreadCount{}
	for _, r := range rows {
		counts[r.ConversationID] = r
	}

	return counts, nil
}

func peopleByID(ctx context.Context, workspaceID int64, ids []int64) ([]Person, error) {
	people, err := db.Table("workspace_members").
		Join("users", "users.id", "=", "workspace_members.user_id").
		WhereEq("workspace_members.workspace_id", workspaceID).WhereNull("workspace_members.removed_at").
		WhereIn("workspace_members.user_id", uniqueIDs(ids)).
		Select("users.id", "users.name", "users.email", "workspace_members.title", "workspace_members.status", "workspace_members.role",
			"workspace_members.last_seen_at", "users.avatar_path").
		OrderBy("users.name").
		Get[Person](ctx)
	for i := range people {
		people[i].Initials = models.Initials(people[i].Name)
		people[i].Presence = "offline"
		people[i].Avatar = models.AvatarVersion(people[i].AvatarPath)
	}

	return people, err
}

func Directory(ctx context.Context, actor *models.Actor) ([]Person, error) {
	var ids []int64
	var err error
	if actor.Can(models.PermDirectory) {
		ids, err = models.AdmittedMembers().WhereEq("workspace_id", actor.WorkspaceID).Pluck[int64](ctx, "user_id")
	} else {
		ids, err = db.Table("conversation_members").Distinct().WhereIn("conversation_id", ReadableBy(actor)).
			Pluck[int64](ctx, "user_id")
	}
	if err != nil {
		return nil, err
	}

	return peopleByID(ctx, actor.WorkspaceID, append(ids, actor.UserID))
}
