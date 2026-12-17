package jobs

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/queue"

	"app/models"
	"app/services/access"
	"app/services/conversations"
	"app/services/messaging"
)

// DirectMessage sends Body from SenderID to UserID in their DM. Each person
// gets their own job, so one who can't be reached doesn't hold up the rest.
type DirectMessage struct {
	WorkspaceID int64
	SenderID    int64
	UserID      int64
	Body        string
	// Key makes a retry return the message the first attempt already sent.
	Key string
}

// SendDirectMessages queues body from actor to each of userIDs.
func SendDirectMessages(ctx context.Context, actor *models.Actor, userIDs []int64, body string) error {
	key := rand.Text()
	list := make([]DirectMessage, 0, len(userIDs))
	for _, id := range userIDs {
		if id != actor.UserID {
			list = append(list, DirectMessage{WorkspaceID: actor.WorkspaceID, SenderID: actor.UserID, UserID: id, Body: body, Key: key})
		}
	}
	if len(list) == 0 {
		return nil
	}
	_, err := queue.Bulk(ctx, list)

	return err
}

func (DirectMessage) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}}
}

func (j DirectMessage) Handle(ctx context.Context) error {
	err := j.send(ctx)
	// Whoever left the workspace, or a sender who lost access, won't become
	// reachable on a retry.
	if db.IsNotFound(err) || errors.As(err, new(*auth.Denial)) {
		return nil
	}

	return err
}

func (j DirectMessage) send(ctx context.Context) error {
	member, err := models.ActiveMembers().WhereEq("workspace_id", j.WorkspaceID).WhereEq("user_id", j.SenderID).
		WhereIn("workspace_id", models.OpenWorkspaces()).First(ctx)
	if err != nil {
		return err
	}
	sender, err := access.LoadActor(ctx, &member)
	if err != nil {
		return err
	}
	convID, err := conversations.OpenDM(ctx, sender, []int64{j.UserID})
	if err != nil {
		return err
	}
	clientID := fmt.Sprintf("%s:%d", j.Key, j.UserID)
	_, err = messaging.Send(ctx, sender, convID, messaging.Post{Body: j.Body, ClientID: &clientID})

	return err
}
