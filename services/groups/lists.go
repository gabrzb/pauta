package groups

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/policies"
)

// Summary is a group as the admin screens show it.
type Summary struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Handle      string      `json:"handle"`
	Profile     models.Role `json:"profile"`
	Unit        string      `json:"unit"`
	Description string      `json:"description"`
	Color       string      `json:"color"`
	Owner       string      `json:"owner"`
	CreatedAt   time.Time   `json:"createdAt"`
	Members     []string    `json:"members"`
	Channels    []Channel   `json:"channels"`
}

// Channel is one of a group's automatic channels.
type Channel struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Topic   string `json:"topic"`
	Members int    `json:"members"`
}

// All returns the workspace's groups, by name.
func All(ctx context.Context, actor *models.Actor) ([]Summary, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	list, err := model.Query[models.Group]().WhereEq("workspace_id", actor.WorkspaceID).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	return summarize(ctx, list)
}

// Show returns group id as its page shows it.
func Show(ctx context.Context, actor *models.Actor, id int64) (*Summary, error) {
	group, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	list, err := summarize(ctx, []models.Group{*group})
	if err != nil {
		return nil, err
	}

	return &list[0], nil
}

// Ungrouped returns the workspace's people in no group, but its owner.
func Ungrouped(ctx context.Context, actor *models.Actor) ([]string, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	grouped := db.Table("group_members").Join("groups", "groups.id", "=", "group_members.group_id").
		WhereEq("groups.workspace_id", actor.WorkspaceID).Select("group_members.user_id")
	ids, err := models.ActiveMembers().WhereEq("workspace_id", actor.WorkspaceID).WhereNe("role", models.RoleOwner).
		WhereNotIn("user_id", grouped).Pluck[int64](ctx, "user_id")

	return idStrings(ids), err
}

func summarize(ctx context.Context, list []models.Group) ([]Summary, error) {
	ids := make([]int64, len(list))
	for i, g := range list {
		ids[i] = g.ID
	}
	members, err := db.Table("group_members").WhereIn("group_id", ids).
		Get[struct {
		GroupID int64
		UserID  int64
	}](ctx)
	if err != nil {
		return nil, err
	}
	channels, err := db.Table("group_channels").Join("conversations", "conversations.id", "=", "group_channels.conversation_id").
		WhereIn("group_channels.group_id", ids).OrderBy("conversations.name").
		Select("group_channels.group_id", "conversations.id", "conversations.name", "conversations.topic").
		SelectRaw("(select count(*) from conversation_members where conversation_id = conversations.id) as members").
		Get[struct {
		GroupID int64
		ID      int64
		Name    string
		Topic   string
		Members int
	}](ctx)
	if err != nil {
		return nil, err
	}

	out := make([]Summary, len(list))
	for i, g := range list {
		out[i] = Summary{
			ID: strconv.FormatInt(g.ID, 10), Name: g.Name, Handle: g.Handle, Profile: g.Profile, Unit: g.Unit,
			Description: g.Description, Color: g.Color, CreatedAt: g.CreatedAt, Members: []string{}, Channels: []Channel{},
		}
		if g.OwnerID != nil {
			out[i].Owner = strconv.FormatInt(*g.OwnerID, 10)
		}
		for _, m := range members {
			if m.GroupID == g.ID {
				out[i].Members = append(out[i].Members, strconv.FormatInt(m.UserID, 10))
			}
		}
		for _, c := range channels {
			if c.GroupID == g.ID {
				out[i].Channels = append(out[i].Channels, Channel{ID: strconv.FormatInt(c.ID, 10), Name: c.Name, Topic: c.Topic, Members: c.Members})
			}
		}
	}

	return out, nil
}

func idStrings(ids []int64) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = strconv.FormatInt(id, 10)
	}

	return out
}

// Handle is a group as the composer suggests it after an "@".
type Handle struct {
	Name   string `json:"name"`
	Handle string `json:"handle"`
}

// Handles lists the groups the actor may find: all of them with the directory
// permission, otherwise their own.
func Handles(ctx context.Context, actor *models.Actor) ([]Handle, error) {
	q := db.Table("groups").WhereEq("workspace_id", actor.WorkspaceID)
	if !actor.Can(models.PermDirectory) {
		q = q.WhereIn("id", db.Table("group_members").Select("group_id").WhereEq("user_id", actor.UserID))
	}

	return q.Select("name", "handle").OrderBy("name").Get[Handle](ctx)
}

// ChannelChoices returns the workspace's open channels a group may enter.
func ChannelChoices(ctx context.Context, actor *models.Actor) ([]Channel, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}

	rows, err := db.Table("conversations").WhereEq("workspace_id", actor.WorkspaceID).WhereEq("kind", models.KindChannel).
		WhereNull("archived_at").OrderBy("name").
		Select("id", "name", "topic").
		SelectRaw("(select count(*) from conversation_members where conversation_id = conversations.id) as members").
		Get[struct {
		ID      int64
		Name    string
		Topic   string
		Members int
	}](ctx)
	out := make([]Channel, len(rows))
	for i, c := range rows {
		out[i] = Channel{ID: strconv.FormatInt(c.ID, 10), Name: c.Name, Topic: c.Topic, Members: c.Members}
	}

	return out, err
}
