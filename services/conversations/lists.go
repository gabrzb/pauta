package conversations

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Summary is a conversation as the sidebar, the channel list and its page
// show it. IDs go out as strings, the frontend's keys.
type Summary struct {
	ID          int64                   `json:"id,string"`
	Kind        models.ConversationKind `json:"kind"`
	Name        string                  `json:"name"`
	Topic       string                  `json:"topic"`
	Description string                  `json:"description"`
	Private     bool                    `json:"private"`
	Archived    bool                    `json:"archived"`
	Members     []string                `json:"members"`
	CreatedBy   int64                   `json:"createdBy,string"`
	CreatedAt   string                  `json:"createdAt"`
	Muted       bool                    `json:"muted"`
	Unread      int                     `json:"unread"`
	// Mentions counts the unread messages that mention the actor, @canal or a group of theirs.
	Mentions int `json:"mentions"`
	// Last previews a DM's latest message, prefixed by its author in a group DM and by "Você" when it's the actor's.
	Last   string     `json:"last,omitempty"`
	LastAt *time.Time `json:"lastAt,omitempty"`
}

// Person is someone the actor shares a conversation with.
type Person struct {
	ID       int64  `json:"id,string"`
	Name     string `json:"name"`
	Initials string `json:"initials"`
	Title    string `json:"title"`
	Email    string `json:"email"`
	Status   string `json:"status"`
	// Presence is offline here: the browser marks who is online from the
	// workspace's presence channel.
	Presence   string      `json:"presence"`
	LastSeenAt *time.Time  `json:"lastSeenAt"`
	Role       models.Role `json:"role"`
	AvatarPath *string     `json:"-"`
	// Avatar names the person's photo, empty when they have none.
	Avatar string `json:"avatar"`
}

// Sidebar is what every workspace page lists: the actor's conversations, the
// public channels they may join, and the people in them.
type Sidebar struct {
	Conversations []Summary
	OtherChannels []Summary
	People        []Person
}

// ForSidebar lists the actor's conversations that aren't archived, the public
// channels they could join, and the people of the former.
func ForSidebar(ctx context.Context, actor *models.Actor) (*Sidebar, error) {
	mine, err := model.Query[models.Conversation]().
		WhereEq("workspace_id", actor.WorkspaceID).WhereNull("archived_at").
		WhereIn("id", db.Table("conversation_members").Select("conversation_id").WhereEq("user_id", actor.UserID)).
		OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	conversations, people, err := summaries(ctx, actor, mine)
	if err != nil {
		return nil, err
	}

	side := &Sidebar{Conversations: conversations, OtherChannels: []Summary{}}
	if Browses(actor) {
		others, err := model.Query[models.Conversation]().
			WhereEq("workspace_id", actor.WorkspaceID).WhereEq("kind", models.KindChannel).
			WhereEq("private", false).WhereNull("archived_at").
			WhereNotIn("id", db.Table("conversation_members").Select("conversation_id").WhereEq("user_id", actor.UserID)).
			OrderBy("name").Get(ctx)
		if err != nil {
			return nil, err
		}
		if side.OtherChannels, _, err = summaries(ctx, actor, others); err != nil {
			return nil, err
		}
	}
	side.People, err = peopleByID(ctx, actor.WorkspaceID, append(people, actor.UserID))

	return side, err
}

// summaries describes convs as the actor sees them, and returns who is in them.
func summaries(ctx context.Context, actor *models.Actor, convs []models.Conversation) ([]Summary, []int64, error) {
	list := make([]Summary, len(convs))
	if len(convs) == 0 {
		return list, nil, nil
	}
	ids := make([]int64, len(convs))
	for i, c := range convs {
		ids[i] = c.ID
	}

	type seat struct {
		ConversationID int64
		UserID         int64
		Muted          bool
	}
	// Only active workspace members: a removed member keeps their seats.
	seats, err := db.Table("conversation_members as cm").
		JoinOn("workspace_members as wm", func(q *db.Query) *db.Query {
			return q.WhereColumn("wm.user_id", "=", "cm.user_id").WhereEq("wm.workspace_id", actor.WorkspaceID).WhereNull("wm.removed_at")
		}).
		WhereIn("cm.conversation_id", ids).
		Select("cm.conversation_id", "cm.user_id", "cm.muted").OrderBy("cm.id").
		Get[seat](ctx)
	if err != nil {
		return nil, nil, err
	}
	unread, err := unreadCounts(ctx, actor.UserID, ids)
	if err != nil {
		return nil, nil, err
	}

	last, err := lastMessages(ctx, convs)
	if err != nil {
		return nil, nil, err
	}

	members := map[int64][]int64{}
	muted := map[int64]bool{}
	var everyone []int64
	for _, s := range seats {
		members[s.ConversationID] = append(members[s.ConversationID], s.UserID)
		everyone = append(everyone, s.UserID)
		if s.UserID == actor.UserID {
			muted[s.ConversationID] = s.Muted
		}
	}
	names, err := db.Table("users").WhereIn("id", uniqueIDs(everyone)).Select("id", "name").Get[struct {
		ID   int64
		Name string
	}](ctx)
	if err != nil {
		return nil, nil, err
	}
	nameOf := map[int64]string{}
	for _, n := range names {
		nameOf[n.ID] = n.Name
	}

	for i, c := range convs {
		s := Summary{
			ID: c.ID, Kind: c.Kind, Topic: c.Topic, Description: c.Description, Private: c.Private,
			Archived: c.ArchivedAt != nil, Members: []string{}, CreatedBy: c.CreatedBy,
			CreatedAt: c.CreatedAt.Format("2006-01-02"), Muted: muted[c.ID], Unread: unread[c.ID].Count,
			Mentions: unread[c.ID].Mentions,
		}
		var others []string
		for _, id := range members[c.ID] {
			s.Members = append(s.Members, idString(id))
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
			// A message without text carries only files.
			if m.Body == "" {
				m.Body = "Arquivo"
			}
			s.Last = m.Body
			s.LastAt = &m.CreatedAt
			switch {
			case m.UserID == actor.UserID:
				s.Last = "Você: " + m.Body
			case c.Kind == models.KindGroupDM:
				s.Last = strings.Fields(nameOf[m.UserID] + " ?")[0] + ": " + m.Body
			}
		}
		list[i] = s
	}

	return list, everyone, nil
}

type lastMessage struct {
	ConversationID int64
	UserID         int64
	Body           string
	CreatedAt      time.Time
}

// lastMessages finds the latest message of each DM among convs.
func lastMessages(ctx context.Context, convs []models.Conversation) (map[int64]lastMessage, error) {
	var dms []int64
	for _, c := range convs {
		if c.Kind != models.KindChannel {
			dms = append(dms, c.ID)
		}
	}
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

// unreadBy joins, as m, the messages the member cm hasn't read: those of others
// after the last one they read, leaving out thread replies.
func unreadBy(q *db.Query) *db.Query {
	return q.WhereColumn("m.conversation_id", "=", "cm.conversation_id").
		WhereNull("m.parent_id").WhereNull("m.deleted_at").
		WhereColumn("m.user_id", "<>", "cm.user_id").
		WhereRaw("m.id > coalesce(cm.last_read_message_id, 0)")
}

// unreadCounts counts, in each conversation, the messages after the last one
// userID read, leaving out their own and thread replies, and those of them
// that mention userID.
func unreadCounts(ctx context.Context, userID int64, ids []int64) (map[int64]unreadCount, error) {
	rows, err := db.Table("conversation_members as cm").
		JoinOn("messages as m", unreadBy).
		WhereEq("cm.user_id", userID).WhereIn("cm.conversation_id", ids).
		Select("cm.conversation_id").SelectRaw("count(*) as count").
		SelectRaw(`count(*) filter (where exists (select 1 from message_mentions mm where mm.message_id = m.id
			and (mm.user_id = cm.user_id or mm.kind = ?
				or mm.group_id in (select group_id from group_members where user_id = cm.user_id)))) as mentions`, models.MentionChannel).
		GroupBy("cm.conversation_id").
		Get[unreadCount](ctx)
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

// Directory is who the Pessoas page lists: the workspace's members for whom
// has the directory permission, otherwise the people the actor shares a
// conversation with.
func Directory(ctx context.Context, actor *models.Actor) ([]Person, error) {
	var ids []int64
	var err error
	if actor.Can(models.PermDirectory) {
		ids, err = models.AdmittedMembers().WhereEq("workspace_id", actor.WorkspaceID).Pluck[int64](ctx, "user_id")
	} else {
		ids, err = db.Table("conversation_members").
			WhereIn("conversation_id", db.Table("conversation_members").Select("conversation_members.conversation_id").
				Join("conversations", "conversations.id", "=", "conversation_members.conversation_id").
				WhereEq("conversations.workspace_id", actor.WorkspaceID).WhereEq("conversation_members.user_id", actor.UserID)).
			Pluck[int64](ctx, "user_id")
	}
	if err != nil {
		return nil, err
	}

	return peopleByID(ctx, actor.WorkspaceID, append(ids, actor.UserID))
}
