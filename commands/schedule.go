package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/services/files"
	"app/services/notifications"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Job(files.PurgeStaleUploads{}).Hourly()
	s.Job(notifications.SendDigests{}).EveryFifteenMinutes().WithoutOverlapping()
}
