// Package periods serves commission periods: opening a YYYY-MM period,
// attaching imports, calculating, reviewing guardrails and closing.
package periods

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/shared"
	"app/models"
)

type periodProp struct {
	ID        int64                  `json:"id"`
	YearMonth string                 `json:"year_month"`
	Status    models.PeriodStatus    `json:"status"`
	ClosedAt  *time.Time             `json:"closed_at"`
	Warnings  []models.PeriodWarning `json:"warnings"`
}

func toPeriodProp(period models.Period) periodProp {
	warnings := period.WarningsJSON.V
	if warnings == nil {
		warnings = []models.PeriodWarning{}
	}
	return periodProp{
		ID:        period.ID,
		YearMonth: period.YearMonth,
		Status:    period.Status,
		ClosedAt:  period.ClosedAt,
		Warnings:  warnings,
	}
}

type importProp struct {
	ID               int64               `json:"id"`
	SourceKind       models.SourceKind   `json:"source_kind"`
	OriginalFilename string              `json:"original_filename"`
	Status           models.ImportStatus `json:"status"`
	RowCount         int                 `json:"row_count"`
	MinDate          *string             `json:"min_date"`
	MaxDate          *string             `json:"max_date"`
	ErrorMessage     *string             `json:"error_message"`
}

func toImportProp(imp models.Import) importProp {
	prop := importProp{
		ID:               imp.ID,
		SourceKind:       imp.SourceKind,
		OriginalFilename: imp.OriginalFilename,
		Status:           imp.Status,
		RowCount:         imp.RowCount,
		ErrorMessage:     imp.ErrorMessage,
	}
	if imp.MinDate != nil {
		s := imp.MinDate.String()
		prop.MinDate = &s
	}
	if imp.MaxDate != nil {
		s := imp.MaxDate.String()
		prop.MaxDate = &s
	}
	return prop
}

type templateOption struct {
	ID         int64             `json:"id"`
	Name       string            `json:"name"`
	SourceKind models.SourceKind `json:"source_kind"`
}

type repOption struct {
	ID     int64  `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type lineProp struct {
	ID              int64  `json:"id"`
	TransactionID   *int64 `json:"transaction_id"`
	Description     string `json:"description"`
	BaseCents       int64  `json:"base_cents"`
	RateBps         int    `json:"rate_bps"`
	SplitBps        int    `json:"split_bps"`
	IvaAdjusted     bool   `json:"iva_adjusted"`
	CommissionCents int64  `json:"commission_cents"`
}

type statementProp struct {
	ID               int64                  `json:"id"`
	RepID            int64                  `json:"rep_id"`
	RepName          string                 `json:"rep_name"`
	RepCode          string                 `json:"rep_code"`
	PlanID           *int64                 `json:"plan_id"`
	GrossVolumeCents int64                  `json:"gross_volume_cents"`
	CommissionCents  int64                  `json:"commission_cents"`
	AdjustmentsCents int64                  `json:"adjustments_cents"`
	NetPayoutCents   int64                  `json:"net_payout_cents"`
	IvaMode          models.IvaMode         `json:"iva_mode"`
	Status           models.StatementStatus `json:"status"`
	StatusLabel      string                 `json:"status_label"`
	HasPDF           bool                   `json:"has_pdf"`
	Groups           []actions.SummaryGroup `json:"groups"`
	Lines            []lineProp             `json:"lines"`
}

type adjustmentProp struct {
	ID          int64     `json:"id"`
	RepID       int64     `json:"rep_id"`
	RepName     string    `json:"rep_name"`
	RepCode     string    `json:"rep_code"`
	AmountCents int64     `json:"amount_cents"`
	Reason      string    `json:"reason"`
	CreatedAt   time.Time `json:"created_at"`
}

func workspaceAndPeriod(r *web.Request) (models.Workspace, models.Period, *web.Response) {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return workspace, models.Period{}, web.Fail(err)
	}

	period, err := model.FromRoute[models.Period](r, "period")
	if err != nil {
		return workspace, period, web.Fail(err)
	}
	if period.WorkspaceID != workspace.ID {
		return workspace, period, shared.NotFound()
	}

	return workspace, period, nil
}

const closedMessage = "Este período ya está cerrado y no se puede modificar."

func Index(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewWorkspace(&workspace)); err != nil {
		return web.Fail(err)
	}

	periods, err := model.Query[models.Period]().
		WhereEq("workspace_id", workspace.ID).
		OrderByDesc("year_month").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	type periodRow struct {
		Period           periodProp `json:"period"`
		ImportCount      int        `json:"import_count"`
		TransactionCount int        `json:"transaction_count"`
		NetPayoutCents   int64      `json:"net_payout_cents"`
	}
	rows := make([]periodRow, len(periods))
	for i, period := range periods {
		importCount, err := model.Query[models.Import]().WhereEq("period_id", period.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		txnCount, err := model.Query[models.Transaction]().WhereEq("period_id", period.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		statements, err := model.Query[models.Statement]().WhereEq("period_id", period.ID).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		var net int64
		for _, stmt := range statements {
			net += stmt.NetPayoutCents
		}
		rows[i] = periodRow{
			Period:           toPeriodProp(period),
			ImportCount:      importCount,
			TransactionCount: txnCount,
			NetPayoutCents:   net,
		}
	}

	canWrite, err := auth.Can(r, models.CreatePeriod(workspace.ID))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Periods/Index", inertia.Props{
		"workspace": shared.Prop(workspace),
		"periods":   rows,
		"canWrite":  canWrite,
	})
}

func Create(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreatePeriod(workspace.ID)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Periods/Create", inertia.Props{
		"workspace": shared.Prop(workspace),
	})
}

type StorePeriod struct {
	YearMonth string `json:"year_month"`
}

func (StorePeriod) Authorize(r *web.Request) error {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return err
	}
	return auth.Authorize(r, models.CreatePeriod(workspace.ID))
}

func (f *StorePeriod) Rules(r *web.Request) (validation.Rules, error) {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return validation.Rules{}, err
	}
	return validation.For(f,
		rule.Field(&f.YearMonth,
			rule.Bail,
			rule.Required,
			rule.Regex(`^\d{4}-(0[1-9]|1[0-2])$`),
			model.Unique[models.Period]().Where("workspace_id", workspace.ID),
		).Label("mes"),
	), nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StorePeriod]()
	if err != nil {
		return web.Fail(err)
	}

	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}

	period := models.Period{
		WorkspaceID: workspace.ID,
		YearMonth:   form.YearMonth,
		Status:      models.PeriodDraft,
	}
	if err := model.Create(r, &period); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Período creado.")
	return web.RedirectRoute("workspaces.periods.index", "workspace", workspace.ID)
}

func Show(r *web.Request) *web.Response {
	workspace, period, resp := workspaceAndPeriod(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.ViewPeriod(&period)); err != nil {
		return web.Fail(err)
	}

	imports, err := model.Query[models.Import]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("period_id", period.ID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	importProps := make([]importProp, len(imports))
	for i, imp := range imports {
		importProps[i] = toImportProp(imp)
	}

	templates, err := model.Query[models.ImportTemplate]().
		WhereEq("workspace_id", workspace.ID).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	templateProps := make([]templateOption, len(templates))
	for i, t := range templates {
		templateProps[i] = templateOption{ID: t.ID, Name: t.Name, SourceKind: t.SourceKind}
	}

	reps, err := model.Query[models.Rep]().
		WhereEq("workspace_id", workspace.ID).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	repProps := make([]repOption, len(reps))
	repNameByID := map[int64]string{}
	repCodeByID := map[int64]string{}
	for i, rep := range reps {
		repProps[i] = repOption{ID: rep.ID, Code: rep.Code, Name: rep.Name, Active: rep.Active}
		repNameByID[rep.ID] = rep.Name
		repCodeByID[rep.ID] = rep.Code
	}

	statements, err := model.Query[models.Statement]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("period_id", period.ID).
		With("rep").
		OrderBy("rep_id").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var lines []models.StatementLine
	if len(statements) > 0 {
		ids := make([]int64, len(statements))
		for i, stmt := range statements {
			ids[i] = stmt.ID
		}
		lines, err = model.Query[models.StatementLine]().
			WhereEq("workspace_id", workspace.ID).
			WhereIn("statement_id", ids).
			OrderBy("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}
	linesByStatement := map[int64][]lineProp{}
	for _, line := range lines {
		linesByStatement[line.StatementID] = append(linesByStatement[line.StatementID], lineProp{
			ID:              line.ID,
			TransactionID:   line.TransactionID,
			Description:     line.Description,
			BaseCents:       line.BaseCents,
			RateBps:         line.EffectiveRateBps,
			SplitBps:        line.SplitBps,
			IvaAdjusted:     line.IvaAdjusted,
			CommissionCents: line.CommissionCents,
		})
	}

	statementProps := make([]statementProp, len(statements))
	for i, stmt := range statements {
		repName := repNameByID[stmt.RepID]
		repCode := repCodeByID[stmt.RepID]
		if stmt.Rep != nil {
			repName = stmt.Rep.Name
			repCode = stmt.Rep.Code
		}
		summary := stmt.SummaryJSON.V
		_ = summary
		statementProps[i] = statementProp{
			ID:               stmt.ID,
			RepID:            stmt.RepID,
			RepName:          repName,
			RepCode:          repCode,
			PlanID:           stmt.PlanID,
			GrossVolumeCents: stmt.GrossVolumeCents,
			CommissionCents:  stmt.CommissionCents,
			AdjustmentsCents: stmt.AdjustmentsCents,
			NetPayoutCents:   stmt.NetPayoutCents,
			IvaMode:          stmt.IvaMode,
			Status:           stmt.Status,
			StatusLabel:      stmt.Status.Label(),
			HasPDF:           stmt.PdfPath != nil && *stmt.PdfPath != "",
			Groups:           actions.GroupsFromSummary(stmt.SummaryJSON),
			Lines:            linesByStatement[stmt.ID],
		}
		if statementProps[i].Lines == nil {
			statementProps[i].Lines = []lineProp{}
		}
	}

	adjustments, err := model.Query[models.Adjustment]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("period_id", period.ID).
		With("rep").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	adjustmentProps := make([]adjustmentProp, len(adjustments))
	for i, adj := range adjustments {
		prop := adjustmentProp{
			ID:          adj.ID,
			RepID:       adj.RepID,
			RepName:     repNameByID[adj.RepID],
			RepCode:     repCodeByID[adj.RepID],
			AmountCents: adj.AmountCents,
			Reason:      adj.Reason,
			CreatedAt:   adj.CreatedAt,
		}
		if adj.Rep != nil {
			prop.RepName = adj.Rep.Name
			prop.RepCode = adj.Rep.Code
		}
		adjustmentProps[i] = prop
	}

	guardrails, err := actions.ComputeGuardrails(r, period)
	if err != nil {
		return web.Fail(err)
	}

	canWrite, err := auth.Can(r, models.UpdatePeriod(&period))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Periods/Show", inertia.Props{
		"workspace":   shared.Prop(workspace),
		"period":      toPeriodProp(period),
		"imports":     importProps,
		"templates":   templateProps,
		"reps":        repProps,
		"statements":  statementProps,
		"adjustments": adjustmentProps,
		"guardrails":  guardrails,
		"canWrite":    canWrite,
	})
}

func Destroy(r *web.Request) *web.Response {
	workspace, period, resp := workspaceAndPeriod(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.DeletePeriod(&period)); err != nil {
		return web.Fail(err)
	}
	if period.Status == models.PeriodClosed {
		return web.Fail(auth.Deny(closedMessage))
	}

	hasImports, err := model.Query[models.Import]().WhereEq("period_id", period.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	hasTxns, err := model.Query[models.Transaction]().WhereEq("period_id", period.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	hasStatements, err := model.Query[models.Statement]().WhereEq("period_id", period.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	hasAdjustments, err := model.Query[models.Adjustment]().WhereEq("period_id", period.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasImports || hasTxns || hasStatements || hasAdjustments {
		return web.Fail(auth.Deny("Este período ya tiene importaciones, movimientos o liquidaciones y no se puede eliminar."))
	}

	if err := model.Delete(r, &period); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Período eliminado.")
	return web.RedirectRoute("workspaces.periods.index", "workspace", workspace.ID)
}
