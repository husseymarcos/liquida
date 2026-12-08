package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createImportTemplatesTable(ctx context.Context) error {
	return schema.Create(ctx, "import_templates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Enum("source_kind", "primary_sales", "secondary_transfers")
		table.JSON("column_map_json").Default("{}")
		table.JSON("filter_rules_json").Default("{}")
		table.Timestamps()

		table.Index("workspace_id")
	})
}
