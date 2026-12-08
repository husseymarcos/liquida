package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Adjustment = factory.New(func(fake *factory.Faker) models.Adjustment {
	return models.Adjustment{
		AmountCents: int64(fake.Number(-10000, 10000)),
		Reason:      fake.Sentence(),
	}
}).For("workspace", Workspace).For("period", Period).For("rep", Rep).For("creator", User)
