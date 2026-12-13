package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/internal/importcsv"
	"app/models"
)

var ImportTemplate = factory.New(func(fake *factory.Faker) models.ImportTemplate {
	return models.ImportTemplate{
		Name:            fake.Words(2),
		SourceKind:      models.SourceKind(fake.Pick("primary_sales", "secondary_transfers")),
		ColumnMapJSON:   db.NewJSON(importcsv.ColumnMapping{}),
		FilterRulesJSON: db.NewJSON(importcsv.FilterRules{Exclude: []importcsv.ExclusionRule{}}),
	}
}).For("workspace", Workspace)
