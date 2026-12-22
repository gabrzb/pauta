package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTwoFactorToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("two_factor_email").Default(true)
		table.Text("totp_secret").Nullable()
		table.BigInteger("totp_last_step").Nullable()
		table.String("login_key_hash").Nullable()
	})
}
