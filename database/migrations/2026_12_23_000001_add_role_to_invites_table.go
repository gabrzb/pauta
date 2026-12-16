package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRoleToInvitesTable(ctx context.Context) error {
	return schema.Alter(ctx, "invites", func(table *schema.Blueprint) {
		// Null lets the e-mail's domain choose between member and guest.
		table.String("role").Nullable()
	})
}
