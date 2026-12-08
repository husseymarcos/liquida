package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSnapshotColumnsToStatementLinesTable(ctx context.Context) error {
	return schema.Alter(ctx, "statement_lines", func(table *schema.Blueprint) {
		table.Date("occurred_on").Nullable()
		table.String("client_name").Nullable()
		table.String("category").Nullable()
		table.String("payment_method").Nullable()
		table.String("external_ref").Nullable()
		table.BigInteger("gross_cents").Nullable()
		table.Integer("promo_bps").Default(0)
	})
}
