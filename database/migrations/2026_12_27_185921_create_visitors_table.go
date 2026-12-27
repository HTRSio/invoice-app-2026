package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createVisitorsTable(ctx context.Context) error {
	return schema.Create(ctx, "visitors", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamp("last_seen_at").Index()
		table.Timestamps()
	})
}
