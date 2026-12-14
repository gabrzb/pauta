package policies

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"

	"app/models"
)

// EditWindow is how long after sending a person may edit or delete a message.
const EditWindow = 15 * time.Minute

// ChangeOwnMessage allows editing or deleting msg: only who wrote it, with
// edit_own, in the first 15 minutes.
func ChangeOwnMessage(msg *models.Message) auth.Ability[models.Actor] {
	return func(ctx context.Context, actor *models.Actor) error {
		switch {
		case msg.UserID != actor.UserID:
			return auth.Deny("Só quem escreveu a mensagem pode mudá-la.")
		case !actor.Can(models.PermEditOwn):
			return auth.Deny("Editar e excluir estão desativados no seu perfil.")
		case date.Now(ctx).Sub(msg.CreatedAt) > EditWindow:
			return auth.Deny("Só dá para editar ou excluir nos primeiros 15 minutos.")
		}

		return nil
	}
}
