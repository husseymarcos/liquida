package actions

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var ErrPeriodInUse = errors.New("actions: period has activity")

// ChangeOpenPeriod runs change in one transaction with a fresh copy of the period,
// so the period can't close between the check and the write.
func ChangeOpenPeriod(ctx context.Context, period models.Period, change func(tx context.Context, period models.Period) error) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		fresh, err := model.Query[models.Period]().
			WhereEq("id", period.ID).
			WhereEq("workspace_id", period.WorkspaceID).
			First(tx)
		if err != nil {
			return fmt.Errorf("actions: period %d: %w", period.ID, err)
		}
		if err := RequireOpenPeriod(fresh); err != nil {
			return err
		}
		return change(tx, fresh)
	})
}

// DeletePeriod removes a period nothing has been recorded in.
func DeletePeriod(ctx context.Context, period models.Period) error {
	return ChangeOpenPeriod(ctx, period, func(tx context.Context, period models.Period) error {
		for _, recorded := range []func(context.Context) (bool, error){
			model.Query[models.Import]().WhereEq("period_id", period.ID).Exists,
			model.Query[models.Transaction]().WhereEq("period_id", period.ID).Exists,
			model.Query[models.Statement]().WhereEq("period_id", period.ID).Exists,
			model.Query[models.Adjustment]().WhereEq("period_id", period.ID).Exists,
		} {
			found, err := recorded(tx)
			if err != nil {
				return err
			}
			if found {
				return ErrPeriodInUse
			}
		}
		return model.Delete(tx, &period)
	})
}
