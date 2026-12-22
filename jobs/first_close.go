package jobs

import (
	"context"

	"go.laravel.com/queue"
)

func EnqueueFirstClose(ctx context.Context, importID, periodID int64) error {
	_, err := queue.NewChain(
		ProcessImportJob{ImportID: importID},
		CalculatePeriodJob{PeriodID: periodID},
	).Dispatch(ctx)
	return err
}
