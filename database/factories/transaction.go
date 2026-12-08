package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Transaction = factory.New(func(fake *factory.Faker) models.Transaction {
	return models.Transaction{
		OccurredOn: fake.PastDate(30 * 24 * time.Hour),
		ClientName: fake.Company(),
		GrossCents: int64(fake.Number(-5000, 100000)),
		SourceKind: models.SourceKind(fake.Pick("primary_sales", "secondary_transfers")),
	}
}).For("workspace", Workspace).For("period", Period).For("import", Import)
