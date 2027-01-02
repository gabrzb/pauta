package groups

import (
	"context"
	"errors"
	"regexp"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/lang"
	"app/models"
	"app/policies"
	"app/services/access"
	"app/services/conversations"
)

var colors = []string{"#5B6B5A", "#7C6A4A", "#4F6A80", "#6E5A7E", "#9A6B4F", "#57534E"}

var ErrHandleTaken = errors.New("There is already a group with this handle.")

type NewGroup struct {
	Name        string
	Handle      string
	Description string
	Unit        string
	OwnerID     *int64
	Profile     models.Role
	UserIDs     []int64
	ChannelIDs  []int64
	OwnChannel  bool
}

func Create(ctx context.Context, actor *models.Actor, g NewGroup) (*models.Group, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	if err := activeMembers(ctx, actor, g.UserIDs); err != nil {
		return nil, err
	}
	if g.OwnerID != nil {
		if err := activeMembers(ctx, actor, []int64{*g.OwnerID}); err != nil {
			return nil, err
		}
	}
	channels, err := model.Query[models.Conversation]().WhereEq("workspace_id", actor.WorkspaceID).
		WhereEq("kind", models.KindChannel).WhereNull("archived_at").WhereIn("id", g.ChannelIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(channels) != len(slices.Compact(slices.Sorted(slices.Values(g.ChannelIDs)))) {
		return nil, auth.DenyAsNotFound()
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Group, error) {
		count, err := model.Query[models.Group]().WhereEq("workspace_id", actor.WorkspaceID).Count(ctx)
		if err != nil {
			return nil, err
		}
		group := models.Group{
			WorkspaceID: actor.WorkspaceID, Name: g.Name, Handle: g.Handle, Profile: g.Profile, Unit: g.Unit,
			OwnerID: g.OwnerID, Description: g.Description, Color: colors[count%len(colors)],
		}
		if err := model.Create(ctx, &group); db.IsUniqueViolation(err) {
			return nil, ErrHandleTaken
		} else if err != nil {
			return nil, err
		}
		if g.OwnChannel {
			own, err := ownChannel(ctx, actor, &group)
			if err != nil {
				return nil, err
			}
			channels = append(channels, *own)
		}
		for _, c := range channels {
			if _, err := db.Table("group_channels").InsertOrIgnore(ctx, db.Values{"group_id": group.ID, "conversation_id": c.ID}); err != nil {
				return nil, err
			}
		}
		if err := join(ctx, actor, &group, g.UserIDs); err != nil {
			return nil, err
		}

		return &group, access.Audit(ctx, actor, "group.created", "group", group.ID, map[string]any{"handle": group.Handle})
	})
}

func AddMembers(ctx context.Context, actor *models.Actor, id int64, userIDs []int64) (*models.Group, error) {
	group, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := activeMembers(ctx, actor, userIDs); err != nil {
		return nil, err
	}

	return group, db.Transaction(ctx, func(ctx context.Context) error {
		return join(ctx, actor, group, userIDs)
	})
}

func RemoveMembers(ctx context.Context, actor *models.Actor, id int64, userIDs []int64) (*models.Group, error) {
	group, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}

	return group, db.Transaction(ctx, func(ctx context.Context) error {
		return leave(ctx, actor, group, userIDs)
	})
}

func Move(ctx context.Context, actor *models.Actor, id, to int64, userIDs []int64) (*models.Group, error) {
	from, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	dest, err := Find(ctx, actor, to)
	if err != nil {
		return nil, err
	}
	inFrom, err := Members(ctx, actor, from.ID, userIDs)
	if err != nil {
		return nil, err
	}

	return dest, db.Transaction(ctx, func(ctx context.Context) error {
		if err := join(ctx, actor, dest, inFrom); err != nil {
			return err
		}

		return leave(ctx, actor, from, inFrom)
	})
}

func Delete(ctx context.Context, actor *models.Actor, id int64) (*models.Group, error) {
	group, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}

	return group, db.Transaction(ctx, func(ctx context.Context) error {
		if n, err := model.Query[models.Group]().WhereEq("id", group.ID).Delete(ctx); err != nil || n == 0 {
			return err
		}

		return access.Audit(ctx, actor, "group.deleted", "group", group.ID, map[string]any{"handle": group.Handle, "name": group.Name})
	})
}

func Find(ctx context.Context, actor *models.Actor, id int64) (*models.Group, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	group, err := model.Query[models.Group]().WhereEq("workspace_id", actor.WorkspaceID).Find(ctx, id)

	return &group, err
}

func Members(ctx context.Context, actor *models.Actor, id int64, userIDs []int64) ([]int64, error) {
	group, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}

	return db.Table("group_members").WhereEq("group_id", group.ID).WhereIn("user_id", userIDs).Pluck[int64](ctx, "user_id")
}

var handleMention = regexp.MustCompile(`(?:^|[^\p{L}\p{N}_])@([a-z0-9][a-z0-9-]*[a-z0-9])`)

func Mentioned(ctx context.Context, workspaceID int64, body string) ([]models.Group, error) {
	var handles []string
	for _, m := range handleMention.FindAllStringSubmatch(body, -1) {
		handles = append(handles, m[1])
	}
	if len(handles) == 0 {
		return nil, nil
	}

	return model.Query[models.Group]().WhereEq("workspace_id", workspaceID).WhereIn("handle", handles).Get(ctx)
}

func MemberIDs(ctx context.Context, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	return db.Table("group_members").WhereIn("group_id", ids).Distinct().Pluck[int64](ctx, "user_id")
}

func join(ctx context.Context, actor *models.Actor, group *models.Group, userIDs []int64) error {
	if group.Profile.Administers() {
		if err := access.MayAdminister(ctx, group.WorkspaceID, userIDs); err != nil {
			return err
		}
	}
	if len(userIDs) == 0 {
		return nil
	}
	already, err := db.Table("group_members").WhereEq("group_id", group.ID).WhereIn("user_id", userIDs).Pluck[int64](ctx, "user_id")
	if err != nil {
		return err
	}
	rows := make([]db.Values, len(userIDs))
	for i, id := range userIDs {
		rows[i] = db.Values{"group_id": group.ID, "user_id": id}
	}
	if _, err := db.Table("group_members").InsertOrIgnore(ctx, rows...); err != nil {
		return err
	}
	channels, err := model.Query[models.Conversation]().
		WhereIn("id", db.Table("group_channels").Select("conversation_id").WhereEq("group_id", group.ID)).Get(ctx)
	if err != nil {
		return err
	}
	for _, c := range channels {
		if err := conversations.Enroll(ctx, &c, userIDs...); err != nil {
			return err
		}
	}

	return auditAdmins(ctx, actor, group, "admin_group.joined", userIDs, already)
}

func auditAdmins(ctx context.Context, actor *models.Actor, group *models.Group, action string, userIDs, except []int64) error {
	if !group.Profile.Administers() {
		return nil
	}
	members, err := models.ActiveMembers().WhereEq("workspace_id", group.WorkspaceID).
		WhereIn("user_id", userIDs).WhereNotIn("user_id", except).OrderBy("id").Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, id := range members {
		if err := access.Audit(ctx, actor, action, "workspace_member", id, map[string]any{"handle": group.Handle}); err != nil {
			return err
		}
	}

	return nil
}

func leave(ctx context.Context, actor *models.Actor, group *models.Group, userIDs []int64) error {
	inGroup, err := db.Table("group_members").WhereEq("group_id", group.ID).WhereIn("user_id", userIDs).Pluck[int64](ctx, "user_id")
	if err != nil {
		return err
	}
	if err := auditAdmins(ctx, actor, group, "admin_group.left", inGroup, nil); err != nil {
		return err
	}
	if _, err := db.Table("group_members").WhereEq("group_id", group.ID).WhereIn("user_id", userIDs).Delete(ctx); err != nil {
		return err
	}
	// Another group of theirs may keep them in the channel.
	_, err = db.Table("conversation_members").WhereIn("user_id", userIDs).
		WhereIn("conversation_id", db.Table("group_channels").Select("conversation_id").WhereEq("group_id", group.ID)).
		WhereNotExists(db.Table("group_channels").Join("group_members", "group_members.group_id", "=", "group_channels.group_id").
			WhereColumn("group_channels.conversation_id", "=", "conversation_members.conversation_id").
			WhereColumn("group_members.user_id", "=", "conversation_members.user_id")).
		Delete(ctx)

	return err
}

func ownChannel(ctx context.Context, actor *models.Actor, group *models.Group) (*models.Conversation, error) {
	existing, err := model.Query[models.Conversation]().WhereEq("workspace_id", actor.WorkspaceID).
		WhereEq("kind", models.KindChannel).WhereEq("name", group.Handle).First(ctx)
	if err == nil {
		return &existing, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	return conversations.Create(ctx, actor, conversations.Channel{Name: group.Handle, Description: lang.In(lang.General(ctx), "Channel of the group %s", group.Name) + "."})
}

func activeMembers(ctx context.Context, actor *models.Actor, userIDs []int64) error {
	unique := slices.Compact(slices.Sorted(slices.Values(userIDs)))
	n, err := models.ActiveMembers().WhereEq("workspace_id", actor.WorkspaceID).WhereIn("user_id", unique).Count(ctx)
	if err != nil {
		return err
	}
	if n != len(unique) {
		return auth.DenyAsNotFound()
	}

	return nil
}
