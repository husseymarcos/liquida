package jobs

import (
	"context"

	"go.laravel.com/queue"

	"app/models"
)

func EnqueueFirstClose(ctx context.Context, imp models.Import) error {
	_, err := queue.NewChain(
		ProcessImportJob{ImportID: imp.ID},
		CalculatePeriodJob{PeriodID: imp.PeriodID},
	).Dispatch(ctx)
	return err
}
