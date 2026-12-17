// Package groups holds teams of people: their access profile, the channels
// they enter automatically and the @handle that reaches all of them.
package groups

import (
	"context"
	"errors"
	"regexp"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/policies"
	"app/services/access"
	"app/services/conversations"
)

var colors = []string{"#5B6B5A", "#7C6A4A", "#4F6A80", "#6E5A7E", "#9A6B4F", "#57534E"}

var ErrHandleTaken = errors.New("Já existe um grupo com esse identificador.")

// NewGroup is what the "Novo grupo" form sends.
type NewGroup struct {
	Name        string
	Handle      string
	Description string
	Unit        string
	OwnerID     *int64
	Profile     models.Role
	UserIDs     []int64
	ChannelIDs  []int64
	// OwnChannel also creates #handle, just for the group.
	OwnChannel bool
}

// Create makes a group and puts its people in its channels.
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
		if err := join(ctx, &group, g.UserIDs); err != nil {
			return nil, err
		}

		return &group, access.Audit(ctx, actor, "group.created", "group", group.ID, map[string]any{"handle": group.Handle})
	})
}

// AddMembers puts people of the workspace in group id and in its channels.
func AddMembers(ctx context.Context, actor *models.Actor, id int64, userIDs []int64) (*models.Group, error) {
	group, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := activeMembers(ctx, actor, userIDs); err != nil {
		return nil, err
	}

	return group, db.Transaction(ctx, func(ctx context.Context) error {
		return join(ctx, group, userIDs)
	})
}

// RemoveMembers takes people out of group id and out of the channels they
// were in only through it. Their profile falls back on their next request.
func RemoveMembers(ctx context.Context, actor *models.Actor, id int64, userIDs []int64) (*models.Group, error) {
	group, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}

	return group, db.Transaction(ctx, func(ctx context.Context) error {
		return leave(ctx, group, userIDs)
	})
}

// Move takes people from group id to group to.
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
		if err := join(ctx, dest, inFrom); err != nil {
			return err
		}

		return leave(ctx, from, inFrom)
	})
}

// Delete removes group id: @handle stops working and its people stay in the
// workspace and its channels, without the group's profile.
func Delete(ctx context.Context, actor *models.Actor, id int64) (*models.Group, error) {
	group, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}

	return group, db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Group]().WhereEq("id", group.ID).Delete(ctx); err != nil {
			return err
		}

		return access.Audit(ctx, actor, "group.deleted", "group", group.ID, map[string]any{"handle": group.Handle, "name": group.Name})
	})
}

// Find returns group id of the actor's workspace, for an admin. Another
// workspace's group is not found.
func Find(ctx context.Context, actor *models.Actor, id int64) (*models.Group, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	group, err := model.Query[models.Group]().WhereEq("workspace_id", actor.WorkspaceID).Find(ctx, id)

	return &group, err
}

// Members returns those of userIDs who are in group id.
func Members(ctx context.Context, actor *models.Actor, id int64, userIDs []int64) ([]int64, error) {
	group, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}

	return db.Table("group_members").WhereEq("group_id", group.ID).WhereIn("user_id", userIDs).Pluck[int64](ctx, "user_id")
}

var handleMention = regexp.MustCompile(`(?:^|[^\p{L}\p{N}_])@([a-z0-9][a-z0-9-]*[a-z0-9])`)

// Mentioned returns the groups of the workspace whose @handle body mentions.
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

// MemberIDs returns the people in groups ids now.
func MemberIDs(ctx context.Context, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	return db.Table("group_members").WhereIn("group_id", ids).Distinct().Pluck[int64](ctx, "user_id")
}

// join puts userIDs in group and in its channels.
func join(ctx context.Context, group *models.Group, userIDs []int64) error {
	if group.Profile.Administers() {
		if err := access.MayAdminister(ctx, group.WorkspaceID, userIDs); err != nil {
			return err
		}
	}
	for _, id := range userIDs {
		if _, err := db.Table("group_members").InsertOrIgnore(ctx, db.Values{"group_id": group.ID, "user_id": id}); err != nil {
			return err
		}
	}
	channels, err := model.Query[models.Conversation]().
		WhereIn("id", db.Table("group_channels").Select("conversation_id").WhereEq("group_id", group.ID)).Get(ctx)
	if err != nil {
		return err
	}
	for _, c := range channels {
		if err := conversations.Enroll(ctx, &c, userIDs); err != nil {
			return err
		}
	}

	return nil
}

// leave takes userIDs out of group, and out of each of its channels that no
// other group of theirs keeps them in.
func leave(ctx context.Context, group *models.Group, userIDs []int64) error {
	if _, err := db.Table("group_members").WhereEq("group_id", group.ID).WhereIn("user_id", userIDs).Delete(ctx); err != nil {
		return err
	}
	channels, err := db.Table("group_channels").WhereEq("group_id", group.ID).Pluck[int64](ctx, "conversation_id")
	if err != nil || len(channels) == 0 {
		return err
	}
	for _, user := range userIDs {
		kept, err := db.Table("group_channels").Join("group_members", "group_members.group_id", "=", "group_channels.group_id").
			WhereEq("group_members.user_id", user).WhereIn("group_channels.conversation_id", channels).
			Pluck[int64](ctx, "group_channels.conversation_id")
		if err != nil {
			return err
		}
		gone := slices.DeleteFunc(slices.Clone(channels), func(c int64) bool { return slices.Contains(kept, c) })
		if err := conversations.Unenroll(ctx, gone, []int64{user}); err != nil {
			return err
		}
	}

	return nil
}

// ownChannel is #handle for the group: the existing channel of that name, or
// a new one.
func ownChannel(ctx context.Context, actor *models.Actor, group *models.Group) (*models.Conversation, error) {
	existing, err := model.Query[models.Conversation]().WhereEq("workspace_id", actor.WorkspaceID).
		WhereEq("kind", models.KindChannel).WhereEq("name", group.Handle).First(ctx)
	if err == nil {
		return &existing, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	return conversations.Create(ctx, actor, conversations.Channel{Name: group.Handle, Description: "Canal do grupo " + group.Name + "."})
}

// activeMembers fails unless every one of userIDs is an active member of the
// actor's workspace.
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
