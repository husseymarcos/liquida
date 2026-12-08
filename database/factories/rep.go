package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Rep = factory.New(func(fake *factory.Faker) models.Rep {
	email := fake.Email()

	return models.Rep{
		Code:        fake.Unique().Alphanumeric(8),
		Name:        fake.Name(),
		Email:       &email,
		Active:      true,
		PortalToken: fake.Unique().Alphanumeric(64),
	}
}).For("workspace", Workspace)
