package onboarding

import (
	"errors"
	"fmt"

	"go.laravel.com/auth"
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

type RepInput struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

func (f *RepInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)).Label("vendedor"),
		rule.Field(&f.Code, rule.Max(255)).Label("código"),
	)
}

type CategoryRateInput struct {
	Category string `json:"category"`
	RateBps  int    `json:"rate_bps"`
}

func (f *CategoryRateInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Required, rule.Max(255)).Label("rubro"),
		rule.Field(&f.RateBps, rule.Min(0), rule.Max(10000)).Label("porcentaje"),
	)
}

type OnboardingForm struct {
	Reps           []RepInput              `json:"reps"`
	DefaultRateBps int                     `json:"default_rate_bps"`
	CategoryRates  []CategoryRateInput     `json:"category_rates"`
	IvaMode        models.IvaMode          `json:"iva_mode"`
	ColumnMap      importcsv.ColumnMapping `json:"column_map"`
	File           *web.Upload             `json:"file"`
}

func (f *OnboardingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reps, rule.Required.Message("Agregá al menos un vendedor."), rule.Max(500)).Label("vendedores"),
		rule.Field(&f.DefaultRateBps,
			rule.Required.Message("Poné el porcentaje de comisión."),
			rule.Min(1),
			rule.Max(10000),
		).Label("porcentaje"),
		rule.Field(&f.CategoryRates, rule.Max(50)).Label("rubros"),
		rule.Field(&f.IvaMode, rule.Required, rule.In(models.IvaIncluded, models.IvaExcluded)).Label("IVA"),
		rule.Field(&f.File, shared.SalesFileRules()...),
	)
}

func Create(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreatePeriod(workspace.ID)); err != nil {
		return web.Fail(err)
	}
	awaits, err := actions.AwaitsOnboarding(r, workspace.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !awaits {
		return web.RedirectRoute("workspaces.show", "workspace", workspace.ID)
	}

	return inertia.Render("Onboarding/Create", inertia.Props{
		"workspace":  shared.Prop(workspace),
		"ivaRateBps": actions.OnboardingIvaRateBps(workspace),
	})
}

func Store(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreatePeriod(workspace.ID)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[OnboardingForm]()
	if err != nil {
		return web.Fail(err)
	}
	if resp := checkRepeats(form); resp != nil {
		return resp
	}

	file, err := form.File.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	sales, err := actions.ReadSales(file, form.ColumnMap)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	if len(sales.Missing) > 0 {
		return web.Invalid("file", "Indicá qué columnas tienen la fecha, el vendedor, el cliente y el importe.")
	}

	storagePath, err := form.File.Store(r, storage.From(r), fmt.Sprintf("imports/%d", workspace.ID))
	if err != nil {
		return web.Fail(err)
	}
	imp, err := actions.OnboardWorkspace(r, workspace, setupFrom(form, sales, storagePath))
	if err != nil {
		_ = storage.Delete(r, storagePath)
		if errors.Is(err, actions.ErrAlreadyOnboarded) {
			return web.RedirectRoute("workspaces.show", "workspace", workspace.ID)
		}
		return web.Fail(err)
	}
	if err := jobs.EnqueueFirstClose(r, imp.ID, imp.PeriodID); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("workspaces.onboarding.show", "workspace", workspace.ID, "period", imp.PeriodID)
}

func Show(r *web.Request) *web.Response {
	workspace, period, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.ViewPeriod(&period)); err != nil {
		return web.Fail(err)
	}
	imp, err := model.Query[models.Import]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("period_id", period.ID).
		OrderBy("id").
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	dashboard, err := actions.LoadDashboard(r, workspace, period.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Onboarding/Show", inertia.Props{
		"workspace": shared.Prop(workspace),
		"dashboard": dashboard,
		"progress":  progressOf(period, imp),
	})
}

type progress string

const (
	progressCalculating progress = "calculating"
	progressFailed      progress = "failed"
	progressReady       progress = "ready"
)

func progressOf(period models.Period, imp models.Import) progress {
	if imp.Status == models.ImportFailed {
		return progressFailed
	}
	for _, warning := range period.WarningsJSON.V {
		if warning.Code == "calculate_failed" {
			return progressFailed
		}
	}
	if period.Status == models.PeriodDraft {
		return progressCalculating
	}
	return progressReady
}

func checkRepeats(form OnboardingForm) *web.Response {
	codes := map[string]bool{}
	for i, rep := range form.Reps {
		code := rep.Code
		if code == "" {
			code = rep.Name
		}
		key := importcsv.Fold(code)
		if codes[key] {
			return web.Invalid(fmt.Sprintf("reps.%d.name", i), "Repetiste a "+rep.Name+" en la lista de vendedores.")
		}
		codes[key] = true
	}
	categories := map[string]bool{}
	for i, rate := range form.CategoryRates {
		key := importcsv.Fold(rate.Category)
		if categories[key] {
			return web.Invalid(fmt.Sprintf("category_rates.%d.category", i), "Repetiste el rubro "+rate.Category+".")
		}
		categories[key] = true
	}
	return nil
}

func setupFrom(form OnboardingForm, sales actions.SalesReading, storagePath string) actions.Onboarding {
	setup := actions.Onboarding{
		DefaultRateBps: form.DefaultRateBps,
		IvaMode:        form.IvaMode,
		Sales:          sales,
		StoragePath:    storagePath,
		FileName:       form.File.Name,
	}
	for _, rep := range form.Reps {
		setup.Reps = append(setup.Reps, actions.OnboardingRep{Name: rep.Name, Code: rep.Code})
	}
	for _, rate := range form.CategoryRates {
		setup.CategoryRates = append(setup.CategoryRates, models.PlanRateRule{Category: rate.Category, RateBps: rate.RateBps})
	}
	return setup
}
