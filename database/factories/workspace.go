package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Workspace = factory.New(func(fake *factory.Faker) models.Workspace {
	return models.Workspace{
		Name:              fake.Company(),
		Slug:              fake.Unique().Slug(),
		Currency:          fake.Pick("USD", "EUR", "ARS"),
		DefaultIvaRateBps: fake.Pick(0, 2100),
	}
})
