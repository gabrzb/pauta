package migrations

import (
	"context"

	"go.laravel.com/db"
)

func storeMessageSearchWords(ctx context.Context) error {
	for _, sql := range []string{
		"drop index messages_body_fulltext",
		"alter table messages add column body_words tsvector generated always as " +
			"(to_tsvector('portuguese', body) || to_tsvector('english', body) || to_tsvector('spanish', body)) stored",
		"create index messages_body_fulltext on messages using gin (body_words)",
	} {
		if _, err := db.Exec(ctx, sql); err != nil {
			return err
		}
	}

	return nil
}
