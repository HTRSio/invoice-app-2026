package factories

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/models"
)

// Invoice makes a pending invoice with two items.
var Invoice = factory.New(func(fake *factory.Faker) models.Invoice {
	return models.Invoice{
		Status:        models.StatusPending,
		Description:   fake.Sentence(),
		IssuedOn:      new(fake.PastDate(90 * 24 * time.Hour)),
		PaymentTerms:  fake.Pick(1, 7, 14, 30),
		ClientName:    fake.Name(),
		ClientEmail:   fake.Email(),
		SenderAddress: address(fake),
		ClientAddress: address(fake),
	}
}).For(Visitor).Has(2, InvoiceItem).AfterCreating(func(ctx context.Context, invoice *models.Invoice) error {
	return model.Update(ctx, invoice, db.Values{"total": invoice.ItemsTotal()})
})

func Draft(_ *factory.Faker, invoice *models.Invoice) {
	invoice.Status = models.StatusDraft
}

func Paid(_ *factory.Faker, invoice *models.Invoice) {
	invoice.Status = models.StatusPaid
}

func address(fake *factory.Faker) models.Address {
	return models.Address{
		Street:   fake.StreetAddress(),
		City:     fake.City(),
		PostCode: fake.PostalCode(),
		Country:  fake.Country(),
	}
}
