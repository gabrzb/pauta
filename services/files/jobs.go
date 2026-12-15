package files

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// DeleteAttachments deletes the files of deleted messages, objects and records.
type DeleteAttachments struct {
	IDs []int64
}

func (j DeleteAttachments) Handle(ctx context.Context) error {
	list, err := model.Query[models.Attachment]().WhereIn("id", j.IDs).Get(ctx)
	if err != nil {
		return err
	}

	return discardAll(ctx, list)
}

// PurgeStaleUploads deletes uploads no message took within a day.
type PurgeStaleUploads struct{}

func (PurgeStaleUploads) Handle(ctx context.Context) error {
	list, err := model.Query[models.Attachment]().WhereEq("status", models.AttachmentPending).
		WhereLt("created_at", date.Now(ctx).Add(-24*time.Hour)).Limit(1000).Get(ctx)
	if err != nil {
		return err
	}

	return discardAll(ctx, list)
}

func discardAll(ctx context.Context, list []models.Attachment) error {
	for _, a := range list {
		if err := discard(ctx, &a); err != nil {
			return err
		}
	}

	return nil
}
