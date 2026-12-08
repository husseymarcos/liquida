package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Import = factory.New(func(fake *factory.Faker) models.Import {
	return models.Import{
		SourceKind:       models.SourceKind(fake.Pick("primary_sales", "secondary_transfers")),
		OriginalFilename: fake.Word() + ".csv",
		RowCount:         fake.Number(0, 1000),
		Status:           models.ImportCompleted,
	}
}).For("workspace", Workspace).For("period", Period)
