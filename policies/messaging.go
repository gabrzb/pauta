package policies

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"

	"app/lang"
	"app/models"
)

const EditWindow = 15 * time.Minute

func ChangeOwnMessage(msg *models.Message) auth.Ability[models.Actor] {
	return func(ctx context.Context, actor *models.Actor) error {
		switch {
		case msg.UserID != actor.UserID:
			return auth.Deny(lang.T(ctx, "Only the message's author can change it."))
		case !actor.Can(models.PermEditOwn):
			return auth.Deny(lang.T(ctx, "Editing and deleting are off in your profile."))
		case date.Now(ctx).Sub(msg.CreatedAt) > EditWindow:
			return auth.Deny(lang.T(ctx, "Messages can only be edited or deleted in the first 15 minutes."))
		}

		return nil
	}
}
