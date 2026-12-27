package commands

import (
	"context"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"app/models"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("prune-visitors", PruneVisitors).DailyAt("03:00")
	s.Call("prune-sessions", PruneSessions).DailyAt("03:00")
	// The rate limits keep hashes of IP addresses in the cache, which on its own deletes expired entries only when used.
	s.Command("cache:prune").DailyAt("03:00")
}

// PruneVisitors deletes the visitors whose session has expired, because nobody can reach their invoices anymore.
func PruneVisitors(ctx context.Context) error {
	_, err := model.Query[models.Visitor]().WhereLt("last_seen_at", sessionsExpireBefore(ctx)).Delete(ctx)

	return err
}

// PruneSessions deletes the expired sessions. Laravel does so too, but only on a few requests picked at random, so on a
// quiet demo they could stay for days.
func PruneSessions(ctx context.Context) error {
	_, err := db.Table(config.From(ctx).Session.Table).WhereLt("last_activity", sessionsExpireBefore(ctx)).Delete(ctx)

	return err
}

func sessionsExpireBefore(ctx context.Context) time.Time {
	return date.Now(ctx).Add(-config.From(ctx).Session.Lifetime)
}
