package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWorkspacesTable(ctx context.Context) error {
	return schema.Create(ctx, "workspaces", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.String("currency").Default("USD")
		table.Integer("default_iva_rate_bps").Default(0)
		table.String("logo_path").Nullable()
		table.Timestamps()

		table.Check("workspaces_default_iva_rate_bps_check", "default_iva_rate_bps >= 0")
	})
}
