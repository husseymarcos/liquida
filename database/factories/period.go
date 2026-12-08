package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Period = factory.New(func(fake *factory.Faker) models.Period {
	return models.Period{
		YearMonth: fake.Between(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)).Format("2006-01"),
		Status:    models.PeriodDraft,
	}
}).For("workspace", Workspace)
