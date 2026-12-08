package jobs

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"

	"app/internal/importcsv"
	"app/models"
)

// ProcessImportJob parses a stored CSV upload into transactions using
// its template's column mapping and exclusion filters.
//
// Malformed files are user errors, not infrastructure failures: the job
// records the offending rows on the import, marks it failed, persists
// no transactions, and succeeds. Idempotency: a retry first deletes any
// transactions from a previous attempt, then re-parses from scratch.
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

func (j ProcessImportJob) Handle(ctx context.Context) error {
	imp, err := model.Find[models.Import](ctx, j.ImportID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return queue.Delete()
	case err != nil:
		return err
	}

	if imp.TemplateID == nil {
		return j.markFailed(ctx, &imp, "la importación no tiene una plantilla asociada")
	}
	template, err := model.Find[models.ImportTemplate](ctx, *imp.TemplateID)
	if err != nil {
		return err
	}
	if imp.StoragePath == nil || strings.TrimSpace(*imp.StoragePath) == "" {
		return j.markFailed(ctx, &imp, "la importación no tiene un archivo asociado")
	}

	if _, err := model.Query[models.Import]().
		WhereEq("id", imp.ID).
		Update(ctx, db.Values{"status": models.ImportProcessing, "error_message": nil}); err != nil {
		return err
	}

	data, err := storage.GetWithLimit(ctx, *imp.StoragePath, 64<<20)
	if err != nil {
		return err
	}

	mapping, err := importcsv.MappingFromMap(template.ColumnMapJSON.V)
	if err != nil {
		return j.markFailed(ctx, &imp, "no se pudo leer el mapeo de la plantilla: "+err.Error())
	}
	filters, err := importcsv.FiltersFromMap(template.FilterRulesJSON.V)
	if err != nil {
		return j.markFailed(ctx, &imp, "no se pudieron leer las reglas de la plantilla: "+err.Error())
	}

	result, err := importcsv.Parse(bytes.NewReader(data), mapping, filters)
	if err != nil {
		return j.markFailed(ctx, &imp, err.Error())
	}

	reps, err := model.Query[models.Rep]().WhereEq("workspace_id", imp.WorkspaceID).Get(ctx)
	if err != nil {
		return err
	}
	repIDByCode := make(map[string]int64, len(reps))
	for _, rep := range reps {
		repIDByCode[strings.ToLower(strings.TrimSpace(rep.Code))] = rep.ID
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		// Idempotent retry: drop rows from any previous attempt first.
		if _, err := model.Query[models.Transaction]().
			WhereEq("import_id", imp.ID).Delete(tx); err != nil {
			return err
		}

		for _, row := range result.Rows {
			txn := models.Transaction{
				WorkspaceID:   imp.WorkspaceID,
				PeriodID:      imp.PeriodID,
				ImportID:      imp.ID,
				OccurredOn:    row.OccurredOn,
				ClientName:    row.ClientName,
				RawCategory:   row.RawCategory,
				PaymentMethod: row.PaymentMethod,
				GrossCents:    row.GrossCents,
				ExternalRef:   row.ExternalRef,
				SourceKind:    imp.SourceKind,
			}
			if id, ok := repIDByCode[strings.ToLower(strings.TrimSpace(row.RepCode))]; ok {
				txn.RepID = &id
			}
			if err := model.Create(tx, &txn); err != nil {
				return err
			}
		}

		return j.markCompleted(tx, &imp, result)
	})
}

func (j ProcessImportJob) markCompleted(ctx context.Context, imp *models.Import, result importcsv.Result) error {
	values := db.Values{
		"status":        models.ImportCompleted,
		"row_count":     len(result.Rows),
		"error_message": nil,
	}
	if len(result.Rows) > 0 {
		minDate, maxDate := result.Rows[0].OccurredOn, result.Rows[0].OccurredOn
		for _, row := range result.Rows[1:] {
			if row.OccurredOn.Before(minDate) {
				minDate = row.OccurredOn
			}
			if row.OccurredOn.After(maxDate) {
				maxDate = row.OccurredOn
			}
		}
		values["min_date"] = &minDate
		values["max_date"] = &maxDate
	}
	return model.Update(ctx, imp, values)
}

func (j ProcessImportJob) markFailed(ctx context.Context, imp *models.Import, message string) error {
	err := model.Update(ctx, imp, db.Values{
		"status":        models.ImportFailed,
		"row_count":     0,
		"min_date":      nil,
		"max_date":      nil,
		"error_message": importcsv.TruncateRunes(message, 250),
	})
	if err != nil {
		return err
	}
	return nil
}

// Failed records infrastructure failures that exhausted retries so the
// admin sees a failed import instead of a forever-pending one.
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
