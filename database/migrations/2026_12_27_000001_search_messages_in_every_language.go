package migrations

import (
	"context"

	"go.laravel.com/db"
)

// The expression must match the one in services/search, or the search doesn't use the index.
func searchMessagesInEveryLanguage(ctx context.Context) error {
	if _, err := db.Exec(ctx, "drop index messages_body_fulltext"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "create index messages_body_fulltext on messages using gin "+
		"((to_tsvector('portuguese', body) || to_tsvector('english', body) || to_tsvector('spanish', body)))")

	return err
}
