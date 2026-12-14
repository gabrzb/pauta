package jobs

import (
	"context"
	"fmt"

	"app/models"
	"app/services/access"
	"app/services/conversations"
	"app/services/messaging"
)

// DirectMessages sends body from SenderID to each of UserIDs, in their own
// DM. Key makes a retried job skip the messages it already sent.
type DirectMessages struct {
	WorkspaceID int64
	SenderID    int64
	UserIDs     []int64
	Body        string
	Key         string
}

func (j DirectMessages) Handle(ctx context.Context) error {
	member, err := models.ActiveMembers().WhereEq("workspace_id", j.WorkspaceID).WhereEq("user_id", j.SenderID).First(ctx)
	if err != nil {
		return err
	}
	sender, err := access.LoadActor(ctx, &member)
	if err != nil {
		return err
	}
	for _, id := range j.UserIDs {
		if id == j.SenderID {
			continue
		}
		convID, err := conversations.OpenDM(ctx, sender, []int64{id})
		if err != nil {
			return err
		}
		clientID := fmt.Sprintf("%s:%d", j.Key, id)
		if _, err := messaging.Send(ctx, sender, convID, messaging.Post{Body: j.Body, ClientID: &clientID}); err != nil {
			return err
		}
	}

	return nil
}
