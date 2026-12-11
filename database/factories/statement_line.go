package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var StatementLine = factory.New(func(fake *factory.Faker) models.StatementLine {
	return models.StatementLine{
		Description:      fake.Sentence(),
		BaseCents:        int64(fake.Number(100, 100000)),
		EffectiveRateBps: fake.Number(100, 2000),
		SplitBps:         10000,
		CommissionCents:  int64(fake.Number(1, 10000)),
	}
}).For("workspace", Workspace).For("statement", Statement)
