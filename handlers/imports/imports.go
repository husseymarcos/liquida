package imports

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/shared"
	"app/jobs"
	"app/models"
)

type RunForm struct {
	File      *web.Upload `json:"file"`
	YearMonth string      `json:"year_month"`
}

func (f *RunForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File, rule.Required, rule.Extensions("csv", "tsv", "txt"), rule.Max(16384)),
		rule.Field(&f.YearMonth, rule.Required, rule.Func(func(_ context.Context, field validation.Field) error {
			if err := actions.ValidateYearMonth(strings.TrimSpace(field.String())); err != nil {
				return field.Fail("Usá el formato AAAA-MM (por ejemplo 2026-10).")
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

	imports, err := model.Query[models.Import]().
		WhereEq("workspace_id", workspace.ID).
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Imports/Index", inertia.Props{
		"workspace": workspace,
		"imports":   imports,
	})
}

func Show(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	imp, err := shared.InWorkspace[models.Import](r, workspace, "import")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewImport(&imp)); err != nil {
		return web.Fail(err)
	}

	transactions, err := model.Query[models.Transaction]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("import_id", imp.ID).
		OrderBy("occurred_on").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	total, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	templateName := ""
	if imp.TemplateID != nil {
		if template, err := model.Find[models.ImportTemplate](r, *imp.TemplateID); err == nil {
			templateName = template.Name
		}
	}

	return inertia.Render("Imports/Show", inertia.Props{
		"workspace":     workspace,
		"import":        imp,
		"templateName":  templateName,
		"transactions":  transactions,
		"totalImported": total,
	})
}

func StoreWithTemplate(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	template, err := shared.InWorkspace[models.ImportTemplate](r, workspace, "import_template")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreateImport(workspace.ID)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RunForm]()
	if err != nil {
		return web.Fail(err)
	}

	period, err := actions.PeriodForYearMonth(r, workspace.ID, strings.TrimSpace(form.YearMonth))
	if err != nil {
		return web.Fail(err)
	}
	if period.Status == models.PeriodClosed {
		return web.Invalid("year_month", actions.PeriodClosedMessage)
	}

	storagePath, err := form.File.Store(r, storage.From(r), fmt.Sprintf("imports/%d", workspace.ID))
	if err != nil {
		return web.Fail(err)
	}

	imp, err := actions.RegisterImport(r, workspace, template, period, storagePath, form.File.Name, jobs.EnqueueProcessImport)
	if err != nil {
		if imp == nil {
			_ = storage.Delete(r, storagePath)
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
