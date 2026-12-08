package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRepsTable(ctx context.Context) error {
	return schema.Create(ctx, "reps", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("code")
		table.String("name")
		table.String("email").Nullable()
		table.Boolean("active").Default(true)
		table.String("portal_token").Length(64).Unique()
		table.Timestamps()

		table.Unique("workspace_id", "code")
	})
}
