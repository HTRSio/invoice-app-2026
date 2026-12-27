package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvoiceItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "invoice_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("invoice_id").Index().Constrained().CascadeOnDelete()
		table.String("name")
		table.Integer("quantity")
		table.Decimal("price", 10, 2)
		table.Decimal("total", 12, 2)
		table.Timestamps()
	})
}
