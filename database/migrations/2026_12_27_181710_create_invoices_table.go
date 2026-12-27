package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvoicesTable(ctx context.Context) error {
	return schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Length(6).Unique()
		table.Enum("status", "draft", "pending", "paid")
		table.String("description")
		table.Date("issued_on").Nullable()
		table.Integer("payment_terms")
		table.Date("due_on").Nullable()
		table.String("client_name")
		table.String("client_email")
		table.String("sender_address_street")
		table.String("sender_address_city")
		table.String("sender_address_post_code")
		table.String("sender_address_country")
		table.String("client_address_street")
		table.String("client_address_city")
		table.String("client_address_post_code")
		table.String("client_address_country")
		table.Decimal("total", 12, 2)
		table.Timestamps()
	})
}
