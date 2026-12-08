package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createImportsTable(ctx context.Context) error {
	return schema.Create(ctx, "imports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("period_id").Constrained().CascadeOnDelete()
		table.ForeignID("template_id").Nullable().References("import_templates").NullOnDelete()
		table.Enum("source_kind", "primary_sales", "secondary_transfers")
		table.String("original_filename")
		table.String("storage_path").Nullable()
		table.Integer("row_count").Default(0)
		table.Date("min_date").Nullable()
		table.Date("max_date").Nullable()
		table.Enum("status", "pending", "processing", "completed", "failed").Default("pending")
		table.String("error_message").Nullable()
		table.Timestamps()

		table.Index("workspace_id", "period_id")
		table.Index("status")
	})
}
