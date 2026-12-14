package migrations

import (
	"context"

	"go.laravel.com/db"
)

// The schema builder's full-text index is English; search is Portuguese.
func addSearchIndexToMessagesTable(ctx context.Context) error {
	_, err := db.Exec(ctx, "create index messages_body_fulltext on messages using gin (to_tsvector('portuguese', body))")

	return err
}
