package actions

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

//go:embed sample_invoices.json
var sampleInvoicesJSON []byte

// CreateVisitor stores a new visitor together with their own sample invoices.
func CreateVisitor(ctx context.Context) (models.Visitor, error) {
	visitor := models.Visitor{LastSeenAt: date.Now(ctx)}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &visitor); err != nil {
			return err
		}

		return addSampleInvoices(ctx, &visitor)
	})

	return visitor, err
}

// RestoreSampleInvoices replaces all of the visitor's invoices with the samples.
func RestoreSampleInvoices(ctx context.Context, visitor *models.Visitor) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Related[models.Invoice](visitor).Delete(ctx); err != nil {
			return err
		}

		return addSampleInvoices(ctx, visitor)
	})
}

func addSampleInvoices(ctx context.Context, visitor *models.Visitor) error {
	var samples []models.Invoice
	if err := json.Unmarshal(sampleInvoicesJSON, &samples); err != nil {
		return fmt.Errorf("reading sample_invoices.json: %w", err)
	}

	for i := range samples {
		samples[i].VisitorID = visitor.ID
		if err := CreateInvoice(ctx, &samples[i]); err != nil {
			return fmt.Errorf("adding sample invoice %s: %w", samples[i].Number, err)
		}
	}

	return nil
}
