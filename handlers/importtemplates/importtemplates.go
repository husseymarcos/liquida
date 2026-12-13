package importtemplates

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/shared"
	"app/internal/importcsv"
	"app/jobs"
	"app/models"
)

type PreviewForm struct {
	File       *web.Upload `json:"file"`
	SourceKind string      `json:"source_kind"`
}

func (f *PreviewForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Extensions("csv", "tsv", "txt"), rule.Max(16384)),
		rule.Field(&f.SourceKind, rule.Required, rule.In("primary_sales", "secondary_transfers")),
	)
}

type previewData struct {
	Headers     []string   `json:"headers"`
	Rows        [][]string `json:"rows"`
	StoragePath string     `json:"storage_path"`
	FileName    string     `json:"file_name"`
}

type TemplateForm struct {
	Name            string      `json:"name"`
	SourceKind      string      `json:"source_kind"`
	ColumnMapJSON   string      `json:"column_map_json"`
	FilterRulesJSON string      `json:"filter_rules_json"`
	PreviewPath     string      `json:"preview_path"`
	FileName        string      `json:"file_name"`
	YearMonth       string      `json:"year_month"`
	File            *web.Upload `json:"file"`
}

func (f *TemplateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SourceKind, rule.Required, rule.In("primary_sales", "secondary_transfers")),
		rule.Field(&f.ColumnMapJSON, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if _, err := actions.ParseMappingJSON(field.String()); err != nil {
				return field.Fail(err.Error())
			}
			return nil
		})),
		rule.Field(&f.FilterRulesJSON, rule.Func(func(_ context.Context, field validation.Field) error {
			if _, err := actions.ParseFiltersJSON(field.String()); err != nil {
				return field.Fail(err.Error())
			}
			return nil
		})),
		rule.Field(&f.YearMonth, rule.Func(func(_ context.Context, field validation.Field) error {
			if v := strings.TrimSpace(field.String()); v != "" {
				if err := actions.ValidateYearMonth(v); err != nil {
					return field.Fail("Usá el formato AAAA-MM (por ejemplo 2026-10).")
				}
			}
			return nil
		})),
		rule.Field(&f.File, rule.Extensions("csv", "tsv", "txt"), rule.Max(16384)),
	)
}

type UpdateForm struct {
	Name            string `json:"name"`
	SourceKind      string `json:"source_kind"`
	ColumnMapJSON   string `json:"column_map_json"`
	FilterRulesJSON string `json:"filter_rules_json"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.SourceKind, rule.Required, rule.In("primary_sales", "secondary_transfers")),
		rule.Field(&f.ColumnMapJSON, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if _, err := actions.ParseMappingJSON(field.String()); err != nil {
				return field.Fail(err.Error())
			}
			return nil
		})),
		rule.Field(&f.FilterRulesJSON, rule.Func(func(_ context.Context, field validation.Field) error {
			if _, err := actions.ParseFiltersJSON(field.String()); err != nil {
				return field.Fail(err.Error())
			}
			return nil
		})),
	)
}

func Index(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewWorkspace(&workspace)); err != nil {
		return web.Fail(err)
	}

	templates, err := model.Query[models.ImportTemplate]().
		WhereEq("workspace_id", workspace.ID).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("ImportTemplates/Index", inertia.Props{
		"workspace": workspace,
		"templates": templates,
	})
}

func Create(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewWorkspace(&workspace)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("ImportTemplates/Create", inertia.Props{
		"workspace":  workspace,
		"sourceKind": string(models.SourcePrimarySales),
		"preview":    nil,
	})
}

func Preview(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreateImportTemplate(workspace.ID)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PreviewForm]()
	if err != nil {
		return web.Fail(err)
	}

	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()

	headers, rows, err := importcsv.Preview(file, 5)
	if err != nil {
		return web.Abortf(http.StatusUnprocessableEntity, "%s", err.Error())
	}

	storagePath, err := form.File.Store(r, storage.From(r), fmt.Sprintf("imports/previews/%d", workspace.ID))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("ImportTemplates/Create", inertia.Props{
		"workspace":  workspace,
		"sourceKind": form.SourceKind,
		"preview": previewData{
			Headers:     headers,
			Rows:        rows,
			StoragePath: storagePath,
			FileName:    form.File.Name,
		},
	})
}

func Store(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreateImportTemplate(workspace.ID)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TemplateForm]()
	if err != nil {
		return web.Fail(err)
	}
	mapping, err := actions.ParseMappingJSON(form.ColumnMapJSON)
	if err != nil {
		return web.Abortf(http.StatusUnprocessableEntity, "%s", err.Error())
	}
	filters, err := actions.ParseFiltersJSON(form.FilterRulesJSON)
	if err != nil {
		return web.Abortf(http.StatusUnprocessableEntity, "%s", err.Error())
	}
	mappingMap, err := importcsv.MappingToMap(mapping)
	if err != nil {
		return web.Fail(err)
	}
	filtersMap, err := importcsv.FiltersToMap(filters)
	if err != nil {
		return web.Fail(err)
	}

	yearMonth := strings.TrimSpace(form.YearMonth)
	var period models.Period
	var storagePath, originalName string
	if yearMonth != "" {
		var fail *web.Response
		storagePath, originalName, fail = resolveSourceFile(r, &workspace, form.PreviewPath, form.FileName, form.File)
		if fail != nil {
			return fail
		}
		resolved, err := actions.PeriodForYearMonth(r, workspace.ID, yearMonth)
		if err != nil {
			if form.File != nil {
				_ = storage.Delete(r, storagePath)
			}
			return web.Fail(err)
		}
		if resolved.Status == models.PeriodClosed {
			if form.File != nil {
				_ = storage.Delete(r, storagePath)
			}
			return web.Invalid("year_month", actions.PeriodClosedMessage)
		}
		period = resolved
	}

	template := models.ImportTemplate{
		WorkspaceID:     workspace.ID,
		Name:            form.Name,
		SourceKind:      models.SourceKind(form.SourceKind),
		ColumnMapJSON:   db.NewJSON(mappingMap),
		FilterRulesJSON: db.NewJSON(filtersMap),
	}
	if err := model.Create(r, &template); err != nil {
		if form.File != nil {
			_ = storage.Delete(r, storagePath)
		}
		return web.Fail(err)
	}

	if yearMonth == "" {
		inertia.Flash(r, "toast", "Plantilla creada. La próxima vez importás en un clic.")
		return web.RedirectRoute("workspaces.import-templates.show",
			"workspace", workspace.ID, "import_template", template.ID)
	}

	imp, err := actions.RegisterImport(r, workspace, template, period, storagePath, originalName, jobs.EnqueueProcessImport)
	if err != nil {
		if imp == nil {
			_ = model.Delete(r, &template)
			if form.File != nil {
				_ = storage.Delete(r, storagePath)
			}
		}
		if errors.Is(err, actions.ErrPeriodClosed) {
			return web.Invalid("year_month", actions.PeriodClosedMessage)
		}
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Importación en cola: "+imp.OriginalFilename)
	return web.RedirectRoute("workspaces.imports.show",
		"workspace", workspace.ID, "import", imp.ID)
}

func resolveSourceFile(r *web.Request, workspace *models.Workspace, previewPath, fileName string, upload *web.Upload) (storagePath, originalName string, fail *web.Response) {
	if upload != nil {
		stored, err := upload.Store(r, storage.From(r), fmt.Sprintf("imports/%d", workspace.ID))
		if err != nil {
			return "", "", web.Fail(err)
		}
		return stored, upload.Name, nil
	}
	if previewPath != "" {
		if err := actions.ValidatePreviewPath(r, workspace.ID, previewPath); err != nil {
			if errors.Is(err, actions.ErrPreviewPathForbidden) {
				return "", "", web.Abort(http.StatusNotFound)
			}
			if errors.Is(err, actions.ErrPreviewNotFound) {
				return "", "", web.Abortf(http.StatusUnprocessableEntity, "La vista previa ya no está disponible; volvé a subir el archivo.")
			}
			return "", "", web.Fail(err)
		}
		name := path.Base(strings.TrimSpace(fileName))
		if name == "" || name == "." || name == "/" {
			name = "archivo.csv"
		}
		return previewPath, importcsv.TruncateRunes(name, 250), nil
	}
	return "", "", web.Abortf(http.StatusUnprocessableEntity, "Falta el archivo CSV para importar.")
}

func Show(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	template, err := shared.InWorkspace[models.ImportTemplate](r, workspace, "import_template")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewImportTemplate(&template)); err != nil {
		return web.Fail(err)
	}

	mapping, err := importcsv.MappingFromMap(template.ColumnMapJSON.V)
	if err != nil {
		return web.Fail(err)
	}
	filters, err := importcsv.FiltersFromMap(template.FilterRulesJSON.V)
	if err != nil {
		return web.Fail(err)
	}
	imports, err := model.Query[models.Import]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("template_id", template.ID).
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("ImportTemplates/Show", inertia.Props{
		"workspace": workspace,
		"template":  template,
		"mapping":   mapping,
		"filters":   filters,
		"imports":   imports,
	})
}

func Edit(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	template, err := shared.InWorkspace[models.ImportTemplate](r, workspace, "import_template")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewImportTemplate(&template)); err != nil {
		return web.Fail(err)
	}

	mapping, err := importcsv.MappingFromMap(template.ColumnMapJSON.V)
	if err != nil {
		return web.Fail(err)
	}
	filters, err := importcsv.FiltersFromMap(template.FilterRulesJSON.V)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("ImportTemplates/Edit", inertia.Props{
		"workspace": workspace,
		"template":  template,
		"mapping":   mapping,
		"filters":   filters,
	})
}

func Update(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	template, err := shared.InWorkspace[models.ImportTemplate](r, workspace, "import_template")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateImportTemplate(&template)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}
	mapping, err := actions.ParseMappingJSON(form.ColumnMapJSON)
	if err != nil {
		return web.Abortf(http.StatusUnprocessableEntity, "%s", err.Error())
	}
	filters, err := actions.ParseFiltersJSON(form.FilterRulesJSON)
	if err != nil {
		return web.Abortf(http.StatusUnprocessableEntity, "%s", err.Error())
	}
	mappingMap, err := importcsv.MappingToMap(mapping)
	if err != nil {
		return web.Fail(err)
	}
	filtersMap, err := importcsv.FiltersToMap(filters)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &template, db.Values{
		"name":              form.Name,
		"source_kind":       form.SourceKind,
		"column_map_json":   db.NewJSON(mappingMap),
		"filter_rules_json": db.NewJSON(filtersMap),
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Plantilla actualizada.")
	return web.RedirectRoute("workspaces.import-templates.show",
		"workspace", workspace.ID, "import_template", template.ID)
}

func Destroy(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	template, err := shared.InWorkspace[models.ImportTemplate](r, workspace, "import_template")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteImportTemplate(&template)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &template); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Plantilla eliminada.")
	return web.RedirectRoute("workspaces.import-templates.index",
		"workspace", workspace.ID)
}
