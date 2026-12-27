package models

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type InvoiceStatus string

const (
	StatusDraft   InvoiceStatus = "draft"
	StatusPending InvoiceStatus = "pending"
	StatusPaid    InvoiceStatus = "paid"
)

type Invoice struct {
	model.Model

	ID            int64           `json:"id"`
	VisitorID     int64           `json:"-"`
	Number        string          `json:"number"`
	Status        InvoiceStatus   `json:"status"`
	Description   string          `json:"description"`
	IssuedOn      *date.Date      `json:"issued_on"`
	PaymentTerms  int             `json:"payment_terms"`
	DueOn         *date.Date      `json:"due_on"`
	ClientName    string          `json:"client_name"`
	ClientEmail   string          `json:"client_email"`
	SenderAddress Address         `json:"sender_address" db:",embed"`
	ClientAddress Address         `json:"client_address" db:",embed"`
	Total         numeric.Decimal `json:"total"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	Visitor *Visitor      `json:"visitor,omitzero" model:"belongs_to"`
	Items   []InvoiceItem `json:"items,omitzero" model:"has_many"`
}

type Address struct {
	Street   string `json:"street"`
	City     string `json:"city"`
	PostCode string `json:"post_code"`
	Country  string `json:"country"`
}

func (Invoice) RouteKeyName() string { return "number" }

func (i *Invoice) Creating(ctx context.Context) error {
	i.DueOn = i.DueDate()

	if i.Number != "" {
		return nil
	}

	number, err := unusedInvoiceNumber(ctx, i.VisitorID)
	if err != nil {
		return fmt.Errorf("choosing an invoice number: %w", err)
	}
	i.Number = number

	return nil
}

// ItemsTotal adds up the items in Go, because SQLite sums decimals as floats...
func (i Invoice) ItemsTotal() numeric.Decimal {
	var total numeric.Decimal
	for _, item := range i.Items {
		total = total.Add(item.LineTotal())
	}

	return total
}

func (i Invoice) DueDate() *date.Date {
	if i.IssuedOn == nil {
		return nil
	}

	return new(i.IssuedOn.AddDays(i.PaymentTerms))
}

func unusedInvoiceNumber(ctx context.Context, visitorID int64) (string, error) {
	for {
		number := randomInvoiceNumber()

		isTaken, err := model.Query[Invoice]().WhereEq("visitor_id", visitorID).WhereEq("number", number).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !isTaken {
			return number, nil
		}
	}
}

func randomInvoiceNumber() string {
	return fmt.Sprintf("%c%c%04d", 'A'+rand.IntN(26), 'A'+rand.IntN(26), rand.IntN(10_000))
}
