package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Codes grew from 5 to 8 characters: the pending ones no longer fit the form.
func voidShortAccessCodes(ctx context.Context) error {
	_, err := db.Exec(ctx, "update access_codes set used_at = now() where used_at is null")

	return err
}
