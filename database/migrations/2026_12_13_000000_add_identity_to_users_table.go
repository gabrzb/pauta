package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addIdentityToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		// Quem entra só pelo Google não tem senha.
		table.String("password").Nullable().Change()
		table.String("provider").Nullable()
		table.String("provider_id").Nullable()
		// Mudar a época derruba todas as sessões abertas (identity.InvalidateSessions).
		table.Integer("session_epoch").Default(0)

		table.Unique("provider", "provider_id")
	})
}
