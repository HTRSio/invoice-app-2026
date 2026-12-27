package commands

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"app/models"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Call("prune-visitors", PruneVisitors).DailyAt("03:00")
}

// PruneVisitors deletes the visitors whose session has expired, because nobody can reach their invoices anymore.
func PruneVisitors(ctx context.Context) error {
	expiredAt := date.Now(ctx).Add(-config.From(ctx).Session.Lifetime)

	_, err := model.Query[models.Visitor]().WhereLt("last_seen_at", expiredAt).Delete(ctx)

	return err
}
