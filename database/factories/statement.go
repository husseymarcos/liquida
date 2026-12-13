package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Statement = factory.New(func(fake *factory.Faker) models.Statement {
	return models.Statement{
		GrossVolumeCents: int64(fake.Number(10000, 1000000)),
		CommissionCents:  int64(fake.Number(100, 50000)),
		NetPayoutCents:   int64(fake.Number(100, 50000)),
		IvaMode:          models.IvaNone,
		SummaryJSON: db.NewJSON(models.StatementSummary{
			Groups:      []models.SummaryGroup{},
			Adjustments: []models.SnapshotAdjustment{},
		}),
		Status: models.StatementDraft,
	}
}).For("workspace", Workspace).For("period", Period).For("rep", Rep)
