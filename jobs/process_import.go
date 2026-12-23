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
	"app/internal/importcsv"
	"app/models"
)

type ProcessImportJob struct {
	ImportID int64
}

func (ProcessImportJob) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
		Timeout: 10 * time.Minute,
	}
}

func EnqueueProcessImport(ctx context.Context, imp models.Import) error {
	_, err := queue.Dispatch(ctx, ProcessImportJob{ImportID: imp.ID})
	return err
}

func (j ProcessImportJob) Handle(ctx context.Context) error {
	imp, err := model.Find[models.Import](ctx, j.ImportID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return queue.Delete()
	case err != nil:
		return err
	}
	if err := actions.ProcessImport(ctx, imp); errors.Is(err, actions.ErrPeriodClosed) {
		return nil
	} else if err != nil {
		return err
	}
	return nil
}

func (j ProcessImportJob) Failed(ctx context.Context, err error) error {
	_, updateErr := model.Query[models.Import]().
		WhereEq("id", j.ImportID).
		WhereIn("status", []models.ImportStatus{models.ImportPending, models.ImportProcessing}).
		Update(ctx, db.Values{
			"status":        models.ImportFailed,
			"error_message": importcsv.TruncateRunes(err.Error(), 250),
		})
	return updateErr
}
