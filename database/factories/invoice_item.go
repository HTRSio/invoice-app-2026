package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var InvoiceItem = factory.New(func(fake *factory.Faker) models.InvoiceItem {
	return models.InvoiceItem{
		Name:     fake.Sentence(),
		Quantity: fake.Number(1, 5),
		Price:    fake.Decimal(10, 2000, 2),
	}
})
