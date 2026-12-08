package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var CategoryRule = factory.New(func(fake *factory.Faker) models.CategoryRule {
	return models.CategoryRule{
		MatchType:    models.MatchType(fake.Pick("exact", "contains", "regex")),
		Pattern:      fake.Word(),
		CategoryName: fake.Word(),
		Priority:     fake.Number(0, 100),
	}
}).For("workspace", Workspace)
