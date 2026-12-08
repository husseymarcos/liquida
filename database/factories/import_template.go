package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var ImportTemplate = factory.New(func(fake *factory.Faker) models.ImportTemplate {
	return models.ImportTemplate{
		Name:            fake.Words(2),
		SourceKind:      models.SourceKind(fake.Pick("primary_sales", "secondary_transfers")),
		ColumnMapJSON:   db.NewJSON(map[string]any{}),
		FilterRulesJSON: db.NewJSON(map[string]any{}),
	}
}).For("workspace", Workspace)
