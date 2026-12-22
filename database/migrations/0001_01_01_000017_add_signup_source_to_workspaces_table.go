package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSignupSourceToWorkspacesTable(ctx context.Context) error {
	return schema.Alter(ctx, "workspaces", func(table *schema.Blueprint) {
		table.String("signup_source").Nullable()
		table.String("signup_placement").Nullable()
	})
}
