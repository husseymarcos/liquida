package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTransactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "transactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("period_id").Constrained().CascadeOnDelete()
		table.ForeignID("import_id").Constrained().RestrictOnDelete()
		table.ForeignID("rep_id").Nullable().References("reps").NullOnDelete()
		table.Date("occurred_on")
		table.String("external_ref").Nullable()
		table.String("client_name")
		table.String("raw_category").Nullable()
		table.String("resolved_category").Nullable()
		table.String("payment_method").Nullable()
		table.BigInteger("gross_cents")
		table.Enum("source_kind", "primary_sales", "secondary_transfers")
		table.Timestamps()

		table.Index("workspace_id", "period_id", "occurred_on")
		table.Index("workspace_id", "rep_id")
		table.Index("import_id")
	})
}
