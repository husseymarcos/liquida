package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/internal/commission"
	"app/internal/importcsv"
	"app/models"
)

var ErrPreviewPathForbidden = errors.New("actions: preview path does not belong to the workspace")

var ErrPreviewNotFound = errors.New("actions: preview file no longer exists")

const PeriodClosedMessage = "Este período ya está cerrado y no se puede modificar."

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
		return filters, nil
	}
	if err := json.Unmarshal([]byte(s), &filters); err != nil {
		return filters, fmt.Errorf("las reglas de exclusión no tienen JSON válido: %w", err)
	}
	if err := filters.Validate(); err != nil {
		return filters, err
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

type ImportEnqueuer func(ctx context.Context, importID int64) error

func RegisterImport(ctx context.Context, workspace models.Workspace, template models.ImportTemplate, period models.Period, storagePath, originalName string, enqueue ImportEnqueuer) (*models.Import, error) {
	if template.WorkspaceID != workspace.ID {
		return nil, fmt.Errorf("actions: template %d does not belong to workspace %d", template.ID, workspace.ID)
	}

	var imp models.Import
	err := db.Transaction(ctx, func(tx context.Context) error {
		fresh, err := model.Query[models.Period]().
			WhereEq("id", period.ID).
			WhereEq("workspace_id", workspace.ID).
			First(tx)
		if err != nil {
			return fmt.Errorf("actions: period %d: %w", period.ID, err)
		}
		if fresh.Status == models.PeriodClosed {
			return ErrPeriodClosed
		}
		imp = models.Import{
			WorkspaceID:      workspace.ID,
			PeriodID:         fresh.ID,
			TemplateID:       &template.ID,
			SourceKind:       template.SourceKind,
			OriginalFilename: importcsv.TruncateRunes(originalName, 250),
			StoragePath:      &storagePath,
			Status:           models.ImportPending,
		}
		return model.Create(tx, &imp)
	})
	if err != nil {
		return nil, err
	}
	if enqueue != nil {
		if err := enqueue(ctx, imp.ID); err != nil {
			return &imp, err
		}
	}
	return &imp, nil
}

func RegisterImportForYearMonth(ctx context.Context, workspace models.Workspace, template models.ImportTemplate, yearMonth, storagePath, originalName string, enqueue ImportEnqueuer) (*models.Import, error) {
	yearMonth = strings.TrimSpace(yearMonth)
	if err := commission.ValidateYearMonth(yearMonth); err != nil {
		return nil, err
	}
	period, err := PeriodForYearMonth(ctx, workspace.ID, yearMonth)
	if err != nil {
		return nil, err
	}
	return RegisterImport(ctx, workspace, template, period, storagePath, originalName, enqueue)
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
	if period.Status == models.PeriodClosed {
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

	mapping, err := importcsv.MappingFromMap(template.ColumnMapJSON.V)
	if err != nil {
		return markImportFailed(ctx, &imp, "no se pudo leer el mapeo de la plantilla: "+err.Error())
	}
	filters, err := importcsv.FiltersFromMap(template.FilterRulesJSON.V)
	if err != nil {
		return markImportFailed(ctx, &imp, "no se pudieron leer las reglas de la plantilla: "+err.Error())
	}

	result, err := importcsv.Parse(bytes.NewReader(data), mapping, filters)
	if err != nil {
		return markImportFailed(ctx, &imp, err.Error())
	}

	reps, err := model.Query[models.Rep]().WhereEq("workspace_id", imp.WorkspaceID).Get(ctx)
	if err != nil {
		return err
	}
	repIDByCode := make(map[string]int64, len(reps))
	for _, rep := range reps {
		repIDByCode[strings.ToLower(strings.TrimSpace(rep.Code))] = rep.ID
	}

	err = db.Transaction(ctx, func(tx context.Context) error {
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
		fresh, err := model.Query[models.Period]().
			WhereEq("id", imp.PeriodID).
			WhereEq("workspace_id", imp.WorkspaceID).
			First(tx)
		if err != nil {
			return err
		}
		if fresh.Status == models.PeriodClosed {
			return ErrPeriodClosed
		}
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
		return markImportCompleted(tx, &imp, result)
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

func markImportCompleted(ctx context.Context, imp *models.Import, result importcsv.Result) error {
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

func markImportFailed(ctx context.Context, imp *models.Import, message string) error {
	_, err := model.Query[models.Import]().
		WhereEq("id", imp.ID).
		WhereIn("status", []models.ImportStatus{models.ImportPending, models.ImportProcessing, models.ImportFailed}).
		Update(ctx, db.Values{
			"status":        models.ImportFailed,
			"row_count":     0,
			"min_date":      nil,
			"max_date":      nil,
			"error_message": importcsv.TruncateRunes(message, 250),
		})
	return err
}
