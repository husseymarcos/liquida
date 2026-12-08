package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createCommissionPlansTable(ctx context.Context) error {
	if err := schema.Create(ctx, "commission_plans", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("workspace_id").Constrained().CascadeOnDelete()
		table.ForeignID("rep_id").Nullable().References("reps").CascadeOnDelete()
		table.String("name")
		table.String("valid_from").Length(7)
		table.Enum("iva_mode", "included", "excluded", "none").Default("none")
		table.Integer("iva_rate_bps").Default(0)
		table.Integer("split_bps").Default(10000)
		table.JSON("rules_json").Default("{}")
		table.Timestamps()

		table.Index("workspace_id", "valid_from")
		table.Index("rep_id")
		table.Check("commission_plans_valid_from_check", "length(valid_from) = 7 and substr(valid_from, 5, 1) = '-' and cast(substr(valid_from, 6, 2) as integer) between 1 and 12 and cast(substr(valid_from, 1, 4) as integer) > 0")
		table.Check("commission_plans_iva_rate_bps_check", "iva_rate_bps >= 0")
		table.Check("commission_plans_split_bps_check", "split_bps >= 0 and split_bps <= 10000")
	}); err != nil {
		return err
	}

	// One effective plan per rep per month; a NULL rep_id is the workspace
	// default, so coalesce it to a sentinel a plain unique index cannot
	// express (unique indexes treat NULLs as distinct).
	_, err := db.Exec(ctx, "create unique index commission_plans_workspace_rep_valid_unique on commission_plans (workspace_id, valid_from, coalesce(rep_id, 0))")

	return err
}
