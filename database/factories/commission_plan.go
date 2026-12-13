package factories

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var CommissionPlan = factory.New(func(fake *factory.Faker) models.CommissionPlan {
	return models.CommissionPlan{
		Name:       fake.Words(2),
		ValidFrom:  fake.Between(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)).Format("2006-01"),
		IvaMode:    models.IvaMode(fake.Pick("included", "excluded", "none")),
		IvaRateBps: fake.Pick(0, 2100),
		SplitBps:   10000,
		RulesJSON: db.NewJSON(models.PlanRules{
			RateRules: []models.PlanRateRule{},
			Promos:    []models.PlanPromo{},
		}),
	}
}).For("workspace", Workspace)
