package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addOutOfMonthCountToImportsTable(ctx context.Context) error {
	return schema.Alter(ctx, "imports", func(table *schema.Blueprint) {
		table.Integer("out_of_month_count").Default(0)
	})
}
