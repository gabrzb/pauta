package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Anyone can use an open link, so its 5 characters could be guessed. E-mailed invites only work for their address.
func replaceShortInviteLinks(ctx context.Context) error {
	_, err := db.Exec(ctx, `update invites
		set code = split_part(code, '-', 1) || '-' || upper(left(replace(gen_random_uuid()::text, '-', ''), 12))
		where email is null and accepted_at is null`)

	return err
}
