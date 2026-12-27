package models

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type InvoiceItem struct {
	model.Model

	ID        int64           `json:"id"`
	InvoiceID int64           `json:"invoice_id"`
	Name      string          `json:"name"`
	Quantity  int             `json:"quantity"`
	Price     numeric.Decimal `json:"price"`
	Total     numeric.Decimal `json:"total"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

func (i *InvoiceItem) Creating(ctx context.Context) error {
	i.Total = i.LineTotal()

	return nil
}

func (i InvoiceItem) LineTotal() numeric.Decimal {
	return i.Price.Mul(numeric.FromInt(int64(i.Quantity)))
}
