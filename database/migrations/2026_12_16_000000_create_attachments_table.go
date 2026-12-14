package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttachmentsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		table.ForeignID("message_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("uploader_id").References("users").CascadeOnDelete()
		table.Text("disk_path")
		table.String("name")
		table.BigInteger("size")
		table.String("mime")
		table.String("status").Default("pending")
		table.Timestamps()

		table.Index("message_id")
		table.Index("status", "created_at")
		table.Index("conversation_id", "status")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("avatar_path").Nullable()
	})
}
