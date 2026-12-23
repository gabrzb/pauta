package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func IssueToken(ctx context.Context, user *models.User, name string) (string, error) {
	token := rand.Text() + rand.Text()

	return token, model.Create(ctx, &models.APIToken{
		UserID: user.ID, Name: name, TokenHash: tokenHash(token), SessionEpoch: user.SessionEpoch, LastUsedAt: date.Now(ctx),
	})
}

// TokenUser returns nil for a token that doesn't open the API: unknown,
// revoked, from before the last password change, or a superadmin's, who takes
// part in no workspace.
func TokenUser(ctx context.Context, raw string) (*models.User, error) {
	if raw == "" {
		return nil, nil
	}
	token, err := model.Query[models.APIToken]().WhereEq("token_hash", tokenHash(raw)).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	user, err := model.Find[models.User](ctx, token.UserID)
	if err != nil {
		return nil, err
	}
	if user.Superadmin || user.SessionEpoch != token.SessionEpoch {
		return nil, nil
	}
	if now := date.Now(ctx); now.Sub(token.LastUsedAt) > time.Hour {
		if err := model.Update(ctx, &token, db.Values{"last_used_at": now}); err != nil {
			return nil, err
		}
	}

	return &user, nil
}

func RevokeToken(ctx context.Context, raw string) error {
	_, err := model.Query[models.APIToken]().WhereEq("token_hash", tokenHash(raw)).Delete(ctx)

	return err
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
