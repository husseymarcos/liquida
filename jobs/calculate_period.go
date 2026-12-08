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

// CalculatePeriodJob recalculates the draft statements for a period.
// Closed periods are immutable: the job is a no-op for them.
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
	if period.Status == models.PeriodClosed {
		return nil
	}
	if err := actions.CalculatePeriod(ctx, period); errors.Is(err, actions.ErrPeriodClosed) {
		return nil
	} else if err != nil {
		return err
	}
	return nil
}

// Failed records the failure on the period so the admin sees why the
// calculation did not run instead of a stale review.
func (j CalculatePeriodJob) Failed(ctx context.Context, err error) error {
	period, findErr := model.Find[models.Period](ctx, j.PeriodID)
	if findErr != nil || period.Status == models.PeriodClosed {
		return findErr
	}
	warnings := append([]models.PeriodWarning{}, period.WarningsJSON.V...)
	warnings = append(warnings, models.PeriodWarning{
		Code:    "calculate_failed",
		Message: "El cálculo del período falló: " + err.Error(),
	})
	return model.Update(ctx, &period, db.Values{"warnings_json": db.NewJSON(warnings)})
}
