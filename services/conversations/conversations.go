package conversations

import (
	"context"
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
	"app/policies"
)

const (
	AccessMember  = "member"
	AccessOutside = "outside"
	AccessDenied  = "denied"
)

var (
	ErrArchived = auth.Deny("Este canal está arquivado.")
	ErrNoBrowse = auth.Deny("Seu perfil só permite os canais do seu grupo. Peça acesso ao responsável.")
	ErrNoDM     = auth.Deny("Seu perfil só abre conversa com quem está nos seus canais.")
)

type Channel struct {
	Name        string
	Topic       string
	Description string
	Private     bool
}

func Find(ctx context.Context, actor *models.Actor, id int64) (*models.Conversation, error) {
	conv, err := model.Query[models.Conversation]().WhereEq("workspace_id", actor.WorkspaceID).Find(ctx, id)

	return &conv, err
}

func Open(ctx context.Context, actor *models.Actor, id int64) (*Summary, string, error) {
	conv, err := Find(ctx, actor, id)
	if err != nil {
		return nil, "", err
	}
	member, err := membership(ctx, conv.ID, actor.UserID)
	if err != nil {
		return nil, "", err
	}

	access := AccessMember
	switch {
	case member != nil:
	case conv.Kind != models.KindChannel || conv.Private:
		return nil, "", &db.NotFoundError{}
	case !Browses(actor):
		return nil, AccessDenied, nil
	default:
		access = AccessOutside
	}

	list, _, err := summaries(ctx, actor, []models.Conversation{*conv})
	if err != nil {
		return nil, "", err
	}

	return &list[0], access, nil
}

func Create(ctx context.Context, actor *models.Actor, ch Channel) (*models.Conversation, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Use(models.PermCreateChannels)); err != nil {
		return nil, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (*models.Conversation, error) {
		conv := models.Conversation{
			WorkspaceID: actor.WorkspaceID, Kind: models.KindChannel, Name: &ch.Name,
			Topic: ch.Description, Description: ch.Description, Private: ch.Private, CreatedBy: actor.UserID,
		}
		if err := model.Create(ctx, &conv); err != nil {
			return nil, err
		}

		return &conv, addMember(ctx, &conv, actor.UserID)
	})
}

func Update(ctx context.Context, actor *models.Actor, id int64, ch Channel) error {
	conv, err := memberChannel(ctx, actor, id)
	if err != nil {
		return err
	}
	if err := auth.AuthorizeFor(ctx, actor, policies.ConfigureChannel()); err != nil {
		return err
	}

	return model.Update(ctx, conv, db.Values{"name": ch.Name, "topic": ch.Topic, "description": ch.Description})
}

func Join(ctx context.Context, actor *models.Actor, id int64) (*models.Conversation, error) {
	conv, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	member, err := membership(ctx, conv.ID, actor.UserID)
	switch {
	case err != nil:
		return nil, err
	case member != nil:
		return conv, nil
	case conv.Kind != models.KindChannel || conv.Private:
		return nil, auth.DenyAsNotFound()
	case !Browses(actor):
		return nil, ErrNoBrowse
	case conv.ArchivedAt != nil:
		return nil, ErrArchived
	}

	return conv, addMember(ctx, conv, actor.UserID)
}

func AddPeople(ctx context.Context, actor *models.Actor, id int64, userIDs []int64) error {
	conv, err := memberChannel(ctx, actor, id)
	if err != nil {
		return err
	}
	if err := auth.AuthorizeFor(ctx, actor, policies.AddToChannel()); err != nil {
		return err
	}
	if conv.ArchivedAt != nil {
		return ErrArchived
	}
	found, err := Directory(ctx, actor)
	if err != nil {
		return err
	}
	for _, id := range userIDs {
		if !slices.ContainsFunc(found, func(p Person) bool { return p.ID == id && p.Role != models.RoleMessagesOnly }) {
			return auth.DenyAsNotFound()
		}
	}
	in, err := db.Table("conversation_members").WhereEq("conversation_id", conv.ID).Pluck[int64](ctx, "user_id")
	if err != nil {
		return err
	}
	added := slices.DeleteFunc(uniqueIDs(userIDs), func(id int64) bool { return slices.Contains(in, id) })
	if len(added) == 0 {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := Enroll(ctx, conv, added); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.InboxChanged{UserIDs: added, ConversationID: conv.ID, Mentioned: []string{}, Joined: true})
	})
}

func Leave(ctx context.Context, actor *models.Actor, id int64) (*models.Conversation, error) {
	conv, err := memberChannel(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	_, err = model.Query[models.ConversationMember]().WhereEq("conversation_id", conv.ID).WhereEq("user_id", actor.UserID).Delete(ctx)

	return conv, err
}

func Mute(ctx context.Context, actor *models.Actor, id int64, muted bool) error {
	conv, err := Find(ctx, actor, id)
	if err != nil {
		return err
	}
	n, err := model.Query[models.ConversationMember]().WhereEq("conversation_id", conv.ID).WhereEq("user_id", actor.UserID).
		Update(ctx, db.Values{"muted": muted})
	if err == nil && n == 0 {
		return auth.DenyAsNotFound()
	}

	return err
}

func Archive(ctx context.Context, actor *models.Actor, id int64) (*models.Conversation, error) {
	conv, err := memberChannel(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if err := auth.AuthorizeFor(ctx, actor, policies.ConfigureChannel()); err != nil {
		return nil, err
	}
	if err := auth.AuthorizeFor(ctx, actor, policies.ArchiveChannel(conv)); err != nil {
		return nil, err
	}

	return conv, model.Update(ctx, conv, db.Values{"archived_at": date.Now(ctx)})
}

func Restore(ctx context.Context, actor *models.Actor, id int64) (*models.Conversation, error) {
	if err := auth.AuthorizeFor(ctx, actor, policies.Administer()); err != nil {
		return nil, err
	}
	conv, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if conv.Kind != models.KindChannel {
		return nil, auth.DenyAsNotFound()
	}

	return conv, model.Update(ctx, conv, db.Values{"archived_at": nil})
}

func Browses(actor *models.Actor) bool {
	return actor.Role != models.RoleGuest && actor.Role != models.RoleMessagesOnly && actor.Can(models.PermBrowseChannels)
}

func memberChannel(ctx context.Context, actor *models.Actor, id int64) (*models.Conversation, error) {
	conv, err := Member(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	if conv.Kind != models.KindChannel {
		return nil, auth.DenyAsNotFound()
	}

	return conv, nil
}

func membership(ctx context.Context, convID, userID int64) (*models.ConversationMember, error) {
	member, err := model.Query[models.ConversationMember]().WhereEq("conversation_id", convID).WhereEq("user_id", userID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &member, nil
}

func addMember(ctx context.Context, conv *models.Conversation, userID int64) error {
	last, err := lastMessageID(ctx, conv.ID)
	if err != nil {
		return err
	}
	_, _, err = model.FirstOrCreate[models.ConversationMember](ctx,
		db.Values{"conversation_id": conv.ID, "user_id": userID},
		db.Values{"joined_at": date.Now(ctx), "last_read_message_id": last},
	)

	return err
}

func Enroll(ctx context.Context, conv *models.Conversation, userIDs []int64) error {
	for _, id := range uniqueIDs(userIDs) {
		if err := addMember(ctx, conv, id); err != nil {
			return err
		}
	}

	return nil
}

func Unenroll(ctx context.Context, convIDs, userIDs []int64) error {
	if len(convIDs) == 0 || len(userIDs) == 0 {
		return nil
	}
	_, err := model.Query[models.ConversationMember]().WhereIn("conversation_id", convIDs).WhereIn("user_id", userIDs).Delete(ctx)

	return err
}

func FirstUnread(ctx context.Context, actor *models.Actor, id int64) (int64, error) {
	member, err := membership(ctx, id, actor.UserID)
	if err != nil || member == nil {
		return 0, err
	}
	q := db.Table("messages").WhereEq("conversation_id", id).WhereNull("parent_id").WhereNull("deleted_at").WhereNe("user_id", actor.UserID)
	if member.LastReadMessageID != nil {
		q = q.WhereGt("id", *member.LastReadMessageID)
	}
	first, err := q.Min[*int64](ctx, "id")
	if err != nil || first == nil {
		return 0, err
	}

	return *first, nil
}

func MarkRead(ctx context.Context, actor *models.Actor, id int64) error {
	member, err := membership(ctx, id, actor.UserID)
	if err != nil || member == nil {
		return err
	}
	last, err := lastMessageID(ctx, member.ConversationID)
	if err != nil || last == nil || (member.LastReadMessageID != nil && *member.LastReadMessageID >= *last) {
		return err
	}

	return model.Update(ctx, member, db.Values{"last_read_message_id": *last})
}

func lastMessageID(ctx context.Context, convID int64) (*int64, error) {
	return db.Table("messages").WhereEq("conversation_id", convID).WhereNull("parent_id").Max[*int64](ctx, "id")
}

func uniqueIDs(ids []int64) []int64 {
	ids = slices.Clone(ids)
	slices.Sort(ids)

	return slices.Compact(ids)
}

func idString(id int64) string {
	return strconv.FormatInt(id, 10)
}

func Member(ctx context.Context, actor *models.Actor, id int64) (*models.Conversation, error) {
	conv, err := Find(ctx, actor, id)
	if err != nil {
		return nil, err
	}
	member, err := membership(ctx, conv.ID, actor.UserID)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, auth.DenyAsNotFound()
	}

	return conv, nil
}
