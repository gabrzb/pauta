package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/lang"
	"app/models"
)

func ConfigureChannel() auth.Ability[models.Actor] {
	return func(ctx context.Context, actor *models.Actor) error {
		if actor.Role == models.RoleMessagesOnly {
			return auth.Deny(lang.T(ctx, "Your group's channels are set by the administrators."))
		}

		return nil
	}
}

func AddToChannel() auth.Ability[models.Actor] {
	return func(ctx context.Context, actor *models.Actor) error {
		if actor.Role == models.RoleGuest || actor.Role == models.RoleMessagesOnly {
			return auth.Deny(lang.T(ctx, "Your profile doesn't allow adding people to channels."))
		}

		return nil
	}
}

func ArchiveChannel(conv *models.Conversation) auth.Ability[models.Actor] {
	return func(ctx context.Context, actor *models.Actor) error {
		if !actor.Role.Administers() && conv.CreatedBy != actor.UserID {
			return auth.Deny(lang.T(ctx, "Only the channel's creator or an administrator can archive it."))
		}

		return nil
	}
}
