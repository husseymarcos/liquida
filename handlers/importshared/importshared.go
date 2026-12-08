// Package importshared holds helpers shared by the import template and
// import handlers: workspace scoping, period resolution, and conversion
// between the persisted JSON maps and the typed parser structs.
package importshared

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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

// Workspace resolves the {workspace} route parameter.
func Workspace(r *web.Request) (*models.Workspace, *web.Response) {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	return &workspace, nil
}

// Template resolves the {import_template} route parameter and scopes it
// to the workspace, answering 404 across workspaces.
func Template(r *web.Request, workspace *models.Workspace) (*models.ImportTemplate, *web.Response) {
	template, err := model.FromRoute[models.ImportTemplate](r, "import_template")
	if err != nil {
		return nil, web.Fail(err)
	}
	if template.WorkspaceID != workspace.ID {
		return nil, web.Abort(http.StatusNotFound)
	}
	return &template, nil
}

// Import resolves the {import} route parameter scoped to the workspace.
func Import(r *web.Request, workspace *models.Workspace) (*models.Import, *web.Response) {
	imp, err := model.FromRoute[models.Import](r, "import")
	if err != nil {
		return nil, web.Fail(err)
	}
	if imp.WorkspaceID != workspace.ID {
		return nil, web.Abort(http.StatusNotFound)
	}
	return &imp, nil
}

// PeriodForYearMonth finds the workspace period for a YYYY-MM month or
// creates it as a draft. Import forms collect the month instead of a
// period picker because period management is a separate slice.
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
		// A racing request may have created it first; the unique
		// (workspace_id, year_month) constraint keeps one row.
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

// ParseMappingJSON parses and validates a column_map_json form value.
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

// ParseFiltersJSON parses a filter_rules_json form value. An empty value
// means no exclusion rules.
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

// ValidateYearMonthString reports whether s is a YYYY-MM month.
func ValidateYearMonthString(s string) error {
	return commission.ValidateYearMonth(s)
}

// ErrorMessage caps a user-facing import error for the 255-char column.
func ErrorMessage(s string) string {
	return importcsv.TruncateRunes(s, 250)
}

// CreateImport persists a pending import for a template and queues its
// parsing job. The file must already be stored on the default disk.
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
