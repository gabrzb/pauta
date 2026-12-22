package identity

import (
	"context"
	"crypto/rand"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func InvalidateSessions(ctx context.Context, userID int64) (int64, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		if _, err := model.Query[models.User]().Where("id", "=", userID).Update(ctx, db.Values{
			"session_epoch":  db.Raw("session_epoch + 1"),
			"remember_token": rand.Text() + rand.Text(),
		}); err != nil {
			return 0, err
		}

		return model.Query[models.User]().Where("id", "=", userID).Value[int64](ctx, "session_epoch")
	})
}
