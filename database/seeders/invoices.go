package seeders

import (
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"

	"app/actions"
	"app/models"
)

//go:embed invoices.json
var invoicesJSON []byte

func invoices(ctx context.Context) error {
	var samples []models.Invoice
	if err := json.Unmarshal(invoicesJSON, &samples); err != nil {
		return fmt.Errorf("reading invoices.json: %w", err)
	}

	for i := range samples {
		if err := actions.CreateInvoice(ctx, &samples[i]); err != nil {
			return fmt.Errorf("seeding invoice %s: %w", samples[i].Number, err)
		}
	}

	return nil
}
