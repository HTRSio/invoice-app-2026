package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addVisitorIDToInvoicesTable(ctx context.Context) error {
	// Until now everybody shared the same invoices, so none of them has a visitor to belong to.
	for _, table := range []string{"invoice_items", "invoices"} {
		if _, err := db.Table(table).Delete(ctx); err != nil {
			return err
		}
	}

	return schema.Alter(ctx, "invoices", func(table *schema.Blueprint) {
		table.ForeignID("visitor_id").Constrained().CascadeOnDelete()
		table.DropUnique("invoices_number_unique")
		table.Unique("visitor_id", "number")
	})
}
