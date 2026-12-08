package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAdjustmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "adjustments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("period_id").Constrained().CascadeOnDelete()
		table.ForeignID("rep_id").Constrained().RestrictOnDelete()
		table.BigInteger("amount_cents")
		table.String("reason")
		table.ForeignID("created_by").References("users").RestrictOnDelete()
		table.Timestamps()

		table.Index("workspace_id", "period_id")
		table.Index("workspace_id", "rep_id")
	})
}
