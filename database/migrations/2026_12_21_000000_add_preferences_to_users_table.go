package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPreferencesToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.JSONB("preferences").Nullable()
		// The newest mention an e-mail digest already carried, so the next one doesn't repeat it.
		table.BigInteger("digested_message_id").Nullable()
	})
}
