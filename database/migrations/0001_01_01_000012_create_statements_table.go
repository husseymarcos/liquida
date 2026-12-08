package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStatementsTable(ctx context.Context) error {
	return schema.Create(ctx, "statements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("period_id").Constrained().RestrictOnDelete()
		table.ForeignID("rep_id").Constrained().RestrictOnDelete()
		table.ForeignID("plan_id").Nullable().References("commission_plans").RestrictOnDelete()
		table.BigInteger("gross_volume_cents").Default(0)
		table.BigInteger("commission_cents").Default(0)
		table.BigInteger("adjustments_cents").Default(0)
		table.BigInteger("net_payout_cents").Default(0)
		table.Enum("iva_mode", "included", "excluded", "none").Default("none")
		table.JSON("summary_json").Default("{}")
		table.String("pdf_path").Nullable()
		table.String("csv_path").Nullable()
		table.Enum("status", "draft", "final").Default("draft")
		table.Timestamps()

		table.Unique("period_id", "rep_id")
		table.Index("workspace_id", "period_id")
	})
}
