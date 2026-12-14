package jobs

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

type RenderStatementPDFJob struct {
	StatementID int64
}

func (RenderStatementPDFJob) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
		Timeout: 10 * time.Minute,
	}
}

func (j RenderStatementPDFJob) Handle(ctx context.Context) error {
	statement, err := model.Find[models.Statement](ctx, j.StatementID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return queue.Delete()
	case err != nil:
		return err
	}

	if _, err := actions.RegenerateStatementArtifacts(ctx, statement); err != nil {
		if errors.Is(err, actions.ErrStatementUnbalanced) {
			return queue.Fail(err)
		}
		return err
	}
	return nil
}

func (RenderStatementPDFJob) Failed(ctx context.Context, err error) error {
	return nil
}
