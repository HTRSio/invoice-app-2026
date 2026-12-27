package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// CreateInvoice stores the invoice together with its Items.
func CreateInvoice(ctx context.Context, invoice *models.Invoice) error {
	invoice.Total = invoice.ItemsTotal()

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, invoice); err != nil {
			return err
		}

		return model.CreateManyRelated(ctx, invoice, invoice.Items)
	})
}

// UpdateInvoice saves the invoice and replaces its stored items with its Items.
func UpdateInvoice(ctx context.Context, invoice *models.Invoice) error {
	invoice.DueOn = invoice.DueDate()
	invoice.Total = invoice.ItemsTotal()

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Save(ctx, invoice); err != nil {
			return err
		}
		if _, err := model.Related[models.InvoiceItem](invoice).Delete(ctx); err != nil {
			return err
		}

		return model.CreateManyRelated(ctx, invoice, invoice.Items)
	})
}
