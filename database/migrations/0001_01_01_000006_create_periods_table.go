package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPeriodsTable(ctx context.Context) error {
	return schema.Create(ctx, "periods", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.String("year_month").Length(7)
		table.Enum("status", "draft", "review", "closed").Default("draft")
		table.Timestamp("closed_at").Nullable()
		table.JSON("warnings_json").Default("[]")
		table.Timestamps()

		table.Unique("workspace_id", "year_month")
		table.Check("periods_year_month_check", "length(year_month) = 7 and substr(year_month, 5, 1) = '-' and cast(substr(year_month, 6, 2) as integer) between 1 and 12 and cast(substr(year_month, 1, 4) as integer) > 0")
	})
}
