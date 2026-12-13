package periods

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/shared"
	"app/jobs"
	"app/models"
)

func Calculate(r *web.Request) *web.Response {
	workspace, period, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.UpdatePeriod(&period)); err != nil {
		return web.Fail(err)
	}
	if period.Status == models.PeriodClosed {
		return web.Invalid("period", closedMessage)
	}

	if _, err := queue.Dispatch(r, jobs.CalculatePeriodJob{PeriodID: period.ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Cálculo en cola.")
	return web.RedirectRoute("workspaces.periods.show", "workspace", workspace.ID, "period", period.ID)
}

func Close(r *web.Request) *web.Response {
	workspace, period, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.UpdatePeriod(&period)); err != nil {
		return web.Fail(err)
	}
	if period.Status == models.PeriodClosed {
		return web.Invalid("period", closedMessage)
	}

	_, err := actions.ClosePeriod(r, period)
	if errors.Is(err, actions.ErrPeriodClosed) {
		return web.Invalid("period", closedMessage)
	}
	var blocked *actions.CloseBlockedError
	if errors.As(err, &blocked) {
		return web.Invalid("period", blocked.Message)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Período cerrado.")
	return web.RedirectRoute("workspaces.periods.show", "workspace", workspace.ID, "period", period.ID)
}

type AttachImportForm struct {
	TemplateID int64       `json:"template_id"`
	File       *web.Upload `json:"file"`
}

func (f *AttachImportForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TemplateID, rule.Required).Label("plantilla"),
		rule.Field(&f.File, rule.Required, rule.Extensions("csv", "tsv", "txt"), rule.Max(16384)).Label("archivo"),
	)
}

func AttachImport(r *web.Request) *web.Response {
	workspace, period, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.UpdatePeriod(&period)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AttachImportForm]()
	if err != nil {
		return web.Fail(err)
	}
	if period.Status == models.PeriodClosed {
		return web.Invalid("period", closedMessage)
	}

	template, err := model.Query[models.ImportTemplate]().
		WhereEq("id", form.TemplateID).
		WhereEq("workspace_id", workspace.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid("template_id", "La plantilla seleccionada no pertenece a este espacio.")
		}
		return web.Fail(err)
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
			return web.Invalid("period", closedMessage)
		}
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Importación en cola: "+imp.OriginalFilename)
	return web.RedirectRoute("workspaces.periods.show", "workspace", workspace.ID, "period", period.ID)
}

type TagForm struct {
	Pattern      string           `json:"pattern"`
	CategoryName string           `json:"category_name"`
	MatchType    models.MatchType `json:"match_type"`
	Priority     int              `json:"priority"`
}

func (TagForm) Authorize(r *web.Request) error {
	workspace, _, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return auth.DenyAsNotFound()
	}
	return auth.Authorize(r, models.CreateCategoryRule(workspace.ID))
}

func (f *TagForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Pattern, rule.Required, rule.Max(255)).Label("patrón"),
		rule.Field(&f.CategoryName, rule.Required, rule.Max(255)).Label("categoría"),
		rule.Field(&f.MatchType,
			rule.Required,
			rule.In(models.MatchExact, models.MatchContains, models.MatchRegex),
		).Label("tipo de coincidencia"),
		rule.Field(&f.Priority, rule.Min(0), rule.Max(100000)).Label("prioridad"),
	)
}

func TagUnclassified(r *web.Request) *web.Response {
	workspace, period, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return resp
	}

	form, err := r.Validate[TagForm]()
	if err != nil {
		return web.Fail(err)
	}
	if period.Status == models.PeriodClosed {
		return web.Invalid("period", closedMessage)
	}

	pattern := strings.TrimSpace(form.Pattern)
	categoryName := strings.TrimSpace(form.CategoryName)
	if strings.EqualFold(categoryName, "Unclassified") {
		return web.Invalid("category_name", "La categoría no puede ser «Unclassified».")
	}
	if form.MatchType == models.MatchRegex {
		if _, err := regexp.Compile(pattern); err != nil {
			return web.Invalid("pattern", fmt.Sprintf("La expresión regular no es válida: %v.", err))
		}
	}

	duplicate, err := model.Query[models.CategoryRule]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("match_type", form.MatchType).
		WhereEq("pattern", pattern).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if duplicate {
		return web.Invalid("pattern", "Ya existe una regla para este cliente. Recalculá el período para ver su efecto.")
	}

	ruleRow := models.CategoryRule{
		WorkspaceID:  workspace.ID,
		MatchType:    form.MatchType,
		Pattern:      pattern,
		CategoryName: categoryName,
		Priority:     form.Priority,
	}
	if err := model.Create(r, &ruleRow); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Regla creada. Recalculá el período para aplicar la nueva categoría.")
	return web.RedirectRoute("workspaces.periods.show", "workspace", workspace.ID, "period", period.ID)
}
