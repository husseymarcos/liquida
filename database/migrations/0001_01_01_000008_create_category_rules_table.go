package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoryRulesTable(ctx context.Context) error {
	return schema.Create(ctx, "category_rules", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.Enum("match_type", "exact", "contains", "regex")
		table.String("pattern")
		table.String("category_name")
		table.Integer("priority").Default(0)
		table.Timestamps()

		table.Index("workspace_id", "priority")
	})
}
