package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGroupsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "groups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("handle")
		table.String("profile")
		table.String("unit").Default("")
		table.ForeignID("owner_id").Nullable().References("users").NullOnDelete()
		table.Text("description").Default("")
		table.String("color")
		table.Timestamps()

		table.Unique("workspace_id", "handle")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "group_members", func(table *schema.Blueprint) {
		table.ForeignID("group_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()

		table.Unique("group_id", "user_id")
		table.Index("user_id")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "group_channels", func(table *schema.Blueprint) {
		table.ForeignID("group_id").Constrained().CascadeOnDelete()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()

		table.Unique("group_id", "conversation_id")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "message_mentions", func(table *schema.Blueprint) {
		table.Foreign("group_id").References("groups", "id").CascadeOnDelete()
	})
}
