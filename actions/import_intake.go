package actions

import (
	"context"
	"fmt"
	"path"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/internal/commission"
	"app/internal/importcsv"
	"app/models"
)

const importNotQueuedMessage = "No pudimos poner el archivo en cola. Volvé a subirlo con la misma plantilla."

// ImportFile is a new upload or, without one, a file kept from a template preview.
type ImportFile struct {
	Upload      *web.Upload
	PreviewPath string
	PreviewName string
}

type ImportEnqueuer func(ctx context.Context, imp models.Import) error

// StartImport takes a file into the period of yearMonth, creating the period and an unsaved template as needed.
// When the import can't be queued it is returned with the failed status, ready to show.
func StartImport(ctx context.Context, workspace models.Workspace, template models.ImportTemplate, yearMonth string, file ImportFile, enqueue ImportEnqueuer) (models.Import, error) {
	if template.WorkspaceID != workspace.ID {
		return models.Import{}, fmt.Errorf("actions: template %d does not belong to workspace %d", template.ID, workspace.ID)
	}
	return takeImport(ctx, workspace.ID, file, enqueue, func(tx context.Context, stored storedImportFile) (models.Import, error) {
		return registerImport(tx, template, yearMonth, stored)
	})
}

type storedImportFile struct {
	path string
	name string
}

func takeImport(ctx context.Context, workspaceID int64, file ImportFile, enqueue ImportEnqueuer, register func(tx context.Context, stored storedImportFile) (models.Import, error)) (models.Import, error) {
	stored, err := storeImportFile(ctx, workspaceID, file)
	if err != nil {
		return models.Import{}, err
	}
	imp, err := db.TransactionValue(ctx, func(tx context.Context) (models.Import, error) {
		return register(tx, stored)
	})
	if err != nil {
		if file.Upload != nil {
			_ = storage.Delete(ctx, stored.path)
		}
		return models.Import{}, err
	}
	if err := enqueue(ctx, imp); err != nil {
		laravel.Report(ctx, fmt.Errorf("actions: enqueue import %d: %w", imp.ID, err))
		if err := markImportFailed(ctx, &imp, importNotQueuedMessage); err != nil {
			return imp, err
		}
		imp.Status = models.ImportFailed
	}
	return imp, nil
}

func storeImportFile(ctx context.Context, workspaceID int64, file ImportFile) (storedImportFile, error) {
	if file.Upload != nil {
		stored, err := file.Upload.Store(ctx, storage.From(ctx), fmt.Sprintf("imports/%d", workspaceID))
		return storedImportFile{path: stored, name: file.Upload.Name}, err
	}
	if err := ValidatePreviewPath(ctx, workspaceID, file.PreviewPath); err != nil {
		return storedImportFile{}, err
	}
	name := path.Base(strings.TrimSpace(file.PreviewName))
	if name == "." || name == "/" {
		name = "archivo.csv"
	}
	return storedImportFile{path: file.PreviewPath, name: name}, nil
}

func registerImport(tx context.Context, template models.ImportTemplate, yearMonth string, stored storedImportFile) (models.Import, error) {
	var imp models.Import
	yearMonth = strings.TrimSpace(yearMonth)
	if err := commission.ValidateYearMonth(yearMonth); err != nil {
		return imp, err
	}
	period, err := PeriodForYearMonth(tx, template.WorkspaceID, yearMonth)
	if err != nil {
		return imp, err
	}
	err = ChangeOpenPeriod(tx, period, func(tx context.Context, period models.Period) error {
		if template.ID == 0 {
			if err := model.Create(tx, &template); err != nil {
				return err
			}
		}
		imp = models.Import{
			WorkspaceID:      template.WorkspaceID,
			PeriodID:         period.ID,
			TemplateID:       &template.ID,
			SourceKind:       template.SourceKind,
			OriginalFilename: importcsv.TruncateRunes(stored.name, 250),
			StoragePath:      &stored.path,
			Status:           models.ImportPending,
		}
		return model.Create(tx, &imp)
	})
	return imp, err
}
