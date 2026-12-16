package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ConfigureChannel allows renaming a channel one belongs to and changing its
// topic and description. "Só mensagens" channels belong to the groups.
func ConfigureChannel() auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		if actor.Role == models.RoleMessagesOnly {
			return auth.Deny("Os canais do seu grupo são definidos pela administração.")
		}

		return nil
	}
}

// AddToChannel allows bringing people into a channel one belongs to. Guests
// and "Só mensagens" only go where they were put, and take nobody along.
func AddToChannel() auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		if actor.Role == models.RoleGuest || actor.Role == models.RoleMessagesOnly {
			return auth.Deny("Seu perfil não permite adicionar pessoas a canais.")
		}

		return nil
	}
}

// ArchiveChannel allows archiving conv: admins, and whoever created it.
func ArchiveChannel(conv *models.Conversation) auth.Ability[models.Actor] {
	return func(_ context.Context, actor *models.Actor) error {
		if !actor.Role.Administers() && conv.CreatedBy != actor.UserID {
			return auth.Deny("Só quem criou o canal ou a administração pode arquivá-lo.")
		}

		return nil
	}
}
