package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addReplyToToMessagesTable(ctx context.Context) error {
	return schema.Alter(ctx, "messages", func(table *schema.Blueprint) {
		table.ForeignID("reply_to_id").Nullable().References("messages").NullOnDelete()
	})
}
