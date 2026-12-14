package identity

import (
	"context"
	"crypto/rand"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// InvalidateSessions logs the user out everywhere: it bumps users.session_epoch,
// which every session compares on each request, and rotates the remember token,
// which every remember cookie carries. It returns the new epoch, so a caller
// may keep its own session alive by storing it (security.StoreSessionEpoch).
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
