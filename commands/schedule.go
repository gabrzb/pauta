package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/services/files"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Job(files.PurgeStaleUploads{}).Hourly()
}
