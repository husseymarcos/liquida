package jobs

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type CalculatePeriodJob struct {
	PeriodID int64
}

func (CalculatePeriodJob) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
		Timeout: 10 * time.Minute,
	}
}

func (j CalculatePeriodJob) Handle(ctx context.Context) error {
	period, err := model.Find[models.Period](ctx, j.PeriodID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return queue.Delete()
	case err != nil:
		return err
	}
	if actions.RequireOpenPeriod(period) != nil {
		return nil
	}
	if err := actions.CalculatePeriod(ctx, period); errors.Is(err, actions.ErrPeriodClosed) {
		return nil
	} else if err != nil {
		return err
	}
	return nil
}

func (j CalculatePeriodJob) Failed(ctx context.Context, err error) error {
	period, findErr := model.Find[models.Period](ctx, j.PeriodID)
	if findErr != nil || actions.RequireOpenPeriod(period) != nil {
		return findErr
	}
	warnings := append([]models.PeriodWarning{}, period.WarningsJSON.V...)
	warnings = append(warnings, models.PeriodWarning{
		Code:    models.WarningCalculateFailed,
		Message: "El cálculo del período falló: " + err.Error(),
	})
	return model.Update(ctx, &period, db.Values{"warnings_json": db.NewJSON(warnings)})
}
