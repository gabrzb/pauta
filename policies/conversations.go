package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

func ConfigureChannel() auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		if actor.Role == models.RoleMessagesOnly {
			return auth.Deny("Os canais do seu grupo são definidos pela administração.")
		}

		return nil
	}
}

func AddToChannel() auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		if actor.Role == models.RoleGuest || actor.Role == models.RoleMessagesOnly {
			return auth.Deny("Seu perfil não permite adicionar pessoas a canais.")
		}

		return nil
	}
}

func ArchiveChannel(conv *models.Conversation) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		if !actor.Role.Administers() && conv.CreatedBy != actor.UserID {
			return auth.Deny("Só quem criou o canal ou a administração pode arquivá-lo.")
		}

		return nil
	}
}
