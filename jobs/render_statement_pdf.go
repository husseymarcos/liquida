package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"

	"app/actions"
	"app/models"
)

// RenderStatementPDFJob renders the branded PDF deck and the audit
// CSV snapshot for one frozen statement and stores both files,
// recording their paths on the statement. Rendering is idempotent:
// a retry overwrites the same paths with the same bytes because the
// statement snapshot never changes.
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

	report, err := actions.LoadStatementReport(ctx, statement)
	if errors.Is(err, actions.ErrStatementUnbalanced) {
		return queue.Fail(err)
	}
	if err != nil {
		return err
	}

	pdfPath := fmt.Sprintf("statements/%d/%d-%s.pdf", statement.WorkspaceID, statement.ID, report.Period.YearMonth)
	if err := storage.Put(ctx, pdfPath, actions.RenderStatementPDFReport(report)); err != nil {
		return err
	}

	csvBytes, err := actions.AuditCSV(report)
	if err != nil {
		if errors.Is(err, actions.ErrStatementUnbalanced) {
			return queue.Fail(err)
		}
		return err
	}
	csvPath := fmt.Sprintf("statements/%d/%d-%s.csv", statement.WorkspaceID, statement.ID, report.Period.YearMonth)
	if err := storage.Put(ctx, csvPath, csvBytes); err != nil {
		return err
	}

	return model.Update(ctx, &statement, db.Values{
		"pdf_path": pdfPath,
		"csv_path": csvPath,
	})
}

// Failed leaves any previously rendered files in place: they were
// rendered from the same frozen snapshot, so they stay correct even
// when a re-render exhausts its retries.
func (RenderStatementPDFJob) Failed(ctx context.Context, err error) error {
	return nil
}
