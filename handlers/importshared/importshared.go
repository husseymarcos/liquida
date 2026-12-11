package importshared

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/handlers/shared"
	"app/internal/commission"
	"app/internal/importcsv"
	"app/jobs"
	"app/models"
)

func Workspace(r *web.Request) (*models.Workspace, *web.Response) {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	return &workspace, nil
}

func Template(r *web.Request, workspace *models.Workspace) (*models.ImportTemplate, *web.Response) {
	template, err := shared.InWorkspace[models.ImportTemplate](r, *workspace, "import_template")
	if err != nil {
		return nil, web.Fail(err)
	}
	return &template, nil
}

func Import(r *web.Request, workspace *models.Workspace) (*models.Import, *web.Response) {
	imp, err := shared.InWorkspace[models.Import](r, *workspace, "import")
	if err != nil {
		return nil, web.Fail(err)
	}
	return &imp, nil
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

func ValidateYearMonthString(s string) error {
	return commission.ValidateYearMonth(s)
}

func ErrorMessage(s string) string {
	return importcsv.TruncateRunes(s, 250)
}

func CreateImport(ctx context.Context, workspace *models.Workspace, template *models.ImportTemplate, periodID int64, storagePath, originalName string) (*models.Import, *web.Response) {
	imp := models.Import{
		WorkspaceID:      workspace.ID,
		PeriodID:         periodID,
		TemplateID:       &template.ID,
		SourceKind:       template.SourceKind,
		OriginalFilename: importcsv.TruncateRunes(originalName, 250),
		StoragePath:      &storagePath,
		Status:           models.ImportPending,
	}
	if err := model.Create(ctx, &imp); err != nil {
		return nil, web.Fail(err)
	}
	if _, err := queue.Dispatch(ctx, jobs.ProcessImportJob{ImportID: imp.ID}); err != nil {
		return nil, web.Fail(err)
	}
	return &imp, nil
}
