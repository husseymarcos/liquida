package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/internal/commission"
	"app/internal/importcsv"
	"app/internal/names"
	"app/models"
)

var ErrPreviewPathForbidden = errors.New("actions: preview path does not belong to the workspace")

var ErrPreviewNotFound = errors.New("actions: preview file no longer exists")

func ParseMappingJSON(s string) (importcsv.ColumnMapping, error) {
	var mapping importcsv.ColumnMapping
	if strings.TrimSpace(s) == "" {
		return mapping, fmt.Errorf("falta el mapeo de columnas")
	}
	if err := json.Unmarshal([]byte(s), &mapping); err != nil {
		return mapping, fmt.Errorf("el mapeo de columnas no es JSON válido: %w", err)
	}
	if err := mapping.ValidateRequired(); err != nil {
		return mapping, err
	}
	return mapping, nil
}

func ParseFiltersJSON(s string) (importcsv.FilterRules, error) {
	var filters importcsv.FilterRules
	if strings.TrimSpace(s) == "" {
		filters.Exclude = []importcsv.ExclusionRule{}
		return filters, nil
	}
	if err := json.Unmarshal([]byte(s), &filters); err != nil {
		return filters, fmt.Errorf("las reglas de exclusión no tienen JSON válido: %w", err)
	}
	if err := filters.Validate(); err != nil {
		return filters, err
	}
	if filters.Exclude == nil {
		filters.Exclude = []importcsv.ExclusionRule{}
	}
	return filters, nil
}

func ValidateYearMonth(s string) error {
	return commission.ValidateYearMonth(s)
}

func PeriodForYearMonth(ctx context.Context, workspaceID int64, yearMonth string) (models.Period, error) {
	period, err := model.Query[models.Period]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("year_month", yearMonth).
		First(ctx)
	if err == nil {
		return period, nil
	}
	if !db.IsNotFound(err) {
		return models.Period{}, err
	}

	period = models.Period{WorkspaceID: workspaceID, YearMonth: yearMonth, Status: models.PeriodDraft}
	if err := model.Create(ctx, &period); err != nil {
		existing, findErr := model.Query[models.Period]().
			WhereEq("workspace_id", workspaceID).
			WhereEq("year_month", yearMonth).
			First(ctx)
		if findErr != nil {
			return models.Period{}, err
		}
		return existing, nil
	}
	return period, nil
}

func PreviewPrefix(workspaceID int64) string {
	return fmt.Sprintf("imports/previews/%d/", workspaceID)
}

func ValidatePreviewPath(ctx context.Context, workspaceID int64, previewPath string) error {
	if !strings.HasPrefix(previewPath, PreviewPrefix(workspaceID)) {
		return ErrPreviewPathForbidden
	}
	exists, err := storage.Exists(ctx, previewPath)
	if err != nil {
		return err
	}
	if !exists {
		return ErrPreviewNotFound
	}
	return nil
}

func ProcessImport(ctx context.Context, imp models.Import) error {
	if imp.Status == models.ImportCompleted {
		return nil
	}
	period, err := model.Query[models.Period]().
		WhereEq("id", imp.PeriodID).
		WhereEq("workspace_id", imp.WorkspaceID).
		First(ctx)
	if err != nil {
		return fmt.Errorf("actions: import %d period %d: %w", imp.ID, imp.PeriodID, err)
	}
	if err := RequireOpenPeriod(period); err != nil {
		return failClosedImport(ctx, &imp)
	}

	if imp.TemplateID == nil {
		return markImportFailed(ctx, &imp, "la importación no tiene una plantilla asociada")
	}
	template, err := model.Query[models.ImportTemplate]().
		WhereEq("id", *imp.TemplateID).
		WhereEq("workspace_id", imp.WorkspaceID).
		First(ctx)
	if err != nil {
		return err
	}
	if imp.StoragePath == nil || strings.TrimSpace(*imp.StoragePath) == "" {
		return markImportFailed(ctx, &imp, "la importación no tiene un archivo asociado")
	}

	updated, err := model.Query[models.Import]().
		WhereEq("id", imp.ID).
		WhereIn("status", []models.ImportStatus{models.ImportPending, models.ImportProcessing, models.ImportFailed}).
		Update(ctx, db.Values{"status": models.ImportProcessing, "error_message": nil})
	if err != nil {
		return err
	}
	if updated == 0 {
		fresh, ferr := model.Find[models.Import](ctx, imp.ID)
		if ferr != nil {
			return ferr
		}
		if fresh.Status == models.ImportCompleted || fresh.Status == models.ImportFailed {
			return nil
		}
		return fmt.Errorf("actions: import %d in unexpected status %q", imp.ID, fresh.Status)
	}

	data, err := storage.GetWithLimit(ctx, *imp.StoragePath, 64<<20)
	if err != nil {
		return err
	}

	mapping := template.ColumnMapJSON.V
	filters := template.FilterRulesJSON.V

	result, err := importcsv.Parse(bytes.NewReader(data), mapping, filters)
	if err != nil {
		return markImportFailed(ctx, &imp, err.Error())
	}

	reps, err := model.Query[models.Rep]().WhereEq("workspace_id", imp.WorkspaceID).Get(ctx)
	if err != nil {
		return err
	}
	codes := make([]string, len(reps))
	for i, rep := range reps {
		codes[i] = rep.Code
	}
	repByCode := names.NewIndex(codes)

	rows, outOfMonth := splitByMonth(result.Rows, period.YearMonth)
	if len(rows) == 0 && outOfMonth > 0 {
		return markImportFailed(ctx, &imp, "El archivo no tiene movimientos de "+PeriodLabelES(period.YearMonth)+".")
	}

	err = ChangeOpenPeriod(ctx, period, func(tx context.Context, _ models.Period) error {
		freshImport, err := model.Query[models.Import]().
			WhereEq("id", imp.ID).
			WhereEq("workspace_id", imp.WorkspaceID).
			First(tx)
		if err != nil {
			return err
		}
		if freshImport.Status == models.ImportCompleted {
			return errImportAlreadyCompleted
		}
		if _, err := model.Query[models.Transaction]().
			WhereEq("import_id", imp.ID).Delete(tx); err != nil {
			return err
		}
		for _, row := range rows {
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
			if i, ok := repByCode.FindOne(row.RepCode); ok {
				txn.RepID = &reps[i].ID
			}
			if err := model.Create(tx, &txn); err != nil {
				return err
			}
		}
		return markImportCompleted(tx, &imp, rows, outOfMonth)
	})
	if errors.Is(err, errImportAlreadyCompleted) {
		return nil
	}
	if errors.Is(err, ErrPeriodClosed) {
		return failClosedImport(ctx, &imp)
	}
	return err
}

var errImportAlreadyCompleted = errors.New("actions: import already completed")

func failClosedImport(ctx context.Context, imp *models.Import) error {
	if imp.Status == models.ImportCompleted {
		return ErrPeriodClosed
	}
	if err := markImportFailed(ctx, imp, PeriodClosedMessage); err != nil {
		return err
	}
	return ErrPeriodClosed
}

func markImportCompleted(ctx context.Context, imp *models.Import, rows []importcsv.ParsedRow, outOfMonth int) error {
	values := db.Values{
		"status":             models.ImportCompleted,
		"row_count":          len(rows),
		"out_of_month_count": outOfMonth,
		"error_message":      nil,
	}
	if len(rows) > 0 {
		minDate, maxDate := rows[0].OccurredOn, rows[0].OccurredOn
		for _, row := range rows[1:] {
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

func markImportFailed(ctx context.Context, imp *models.Import, message string) error {
	_, err := model.Query[models.Import]().
		WhereEq("id", imp.ID).
		WhereIn("status", []models.ImportStatus{models.ImportPending, models.ImportProcessing, models.ImportFailed}).
		Update(ctx, db.Values{
			"status":             models.ImportFailed,
			"row_count":          0,
			"out_of_month_count": 0,
			"min_date":           nil,
			"max_date":           nil,
			"error_message":      importcsv.TruncateRunes(message, 250),
		})
	return err
}

// splitByMonth keeps the rows of the period's month and counts the rest.
func splitByMonth(rows []importcsv.ParsedRow, yearMonth string) (inMonth []importcsv.ParsedRow, outOfMonth int) {
	for _, row := range rows {
		if commission.InMonth(yearMonth, row.OccurredOn.In(time.UTC)) {
			inMonth = append(inMonth, row)
		}
	}
	return inMonth, len(rows) - len(inMonth)
}
