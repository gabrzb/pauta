package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRoleToInvitesTable(ctx context.Context) error {
	return schema.Alter(ctx, "invites", func(table *schema.Blueprint) {
		table.String("role").Nullable()
	})
}
