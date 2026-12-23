package onboardingpreviews

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/shared"
	"app/internal/importcsv"
	"app/models"
)

type PreviewForm struct {
	File      *web.Upload             `json:"file"`
	ColumnMap importcsv.ColumnMapping `json:"column_map"`
}

func (f *PreviewForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, shared.SalesFileRules()...))
}

func Store(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreatePeriod(workspace.ID)); err != nil {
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

	sales, err := actions.ReadSales(file, form.ColumnMap)
	if err != nil && len(sales.Headers) == 0 {
		return web.Invalid("file", err.Error())
	}
	if err != nil {
		sales.Problem = err.Error()
	}
	return web.JSON(sales)
}
