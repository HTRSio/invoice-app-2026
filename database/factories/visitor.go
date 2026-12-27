package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Visitor = factory.New(func(fake *factory.Faker) models.Visitor {
	return models.Visitor{LastSeenAt: fake.Now()}
})
