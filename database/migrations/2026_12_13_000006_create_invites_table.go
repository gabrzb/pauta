package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvitesTable(ctx context.Context) error {
	return schema.Create(ctx, "invites", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		// Null for the workspace's link, which anyone with the code may use until it expires.
		table.String("email").Nullable()
		table.String("code").Unique()
		table.ForeignID("invited_by").References("users")
		table.Timestamp("expires_at")
		table.Timestamp("accepted_at").Nullable()
		table.Timestamps()
	})
}
