package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStatementLinesTable(ctx context.Context) error {
	return schema.Create(ctx, "statement_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("statement_id").Constrained().CascadeOnDelete()
		table.ForeignID("transaction_id").Nullable().Constrained().RestrictOnDelete()
		table.String("description")
		table.BigInteger("base_cents")
		table.Integer("rate_bps")
		table.Integer("split_bps")
		table.Boolean("iva_adjusted").Default(false)
		table.BigInteger("commission_cents")
		table.Timestamps()

		table.Index("workspace_id", "statement_id")
		table.Check("statement_lines_split_bps_check", "split_bps >= 0 and split_bps <= 10000")
	})
}
