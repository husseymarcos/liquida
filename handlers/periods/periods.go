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
	"app/partnerinvite"
)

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

func countOrZero(n *int) int {
	if n == nil {
		return 0
	}
	return *n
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

func toLineProps(lines []models.StatementLine) []lineProp {
	props := make([]lineProp, len(lines))
	for i, line := range lines {
		props[i] = lineProp{
			ID:              line.ID,
			TransactionID:   line.TransactionID,
			Description:     line.Description,
			BaseCents:       line.BaseCents,
			RateBps:         line.EffectiveRateBps,
			SplitBps:        line.SplitBps,
			IvaAdjusted:     line.IvaAdjusted,
			CommissionCents: line.CommissionCents,
		}
	}
	return props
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
	Groups           []models.SummaryGroup  `json:"groups"`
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
		WithCount("imports").
		WithCount("transactions").
		WithSum("statements", "net_payout_cents").
		OrderByDesc("year_month").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	type periodRow struct {
		Period           shared.PeriodProp `json:"period"`
		ImportCount      int               `json:"import_count"`
		TransactionCount int               `json:"transaction_count"`
		NetPayoutCents   int64             `json:"net_payout_cents"`
	}
	rows := make([]periodRow, len(periods))
	for i, period := range periods {
		rows[i] = periodRow{
			Period:           shared.ToPeriodProp(period),
			ImportCount:      countOrZero(period.ImportsCount),
			TransactionCount: countOrZero(period.TransactionsCount),
			NetPayoutCents:   period.StatementsNetPayoutCents,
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
	workspace, period, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.ViewPeriod(&period)); err != nil {
		return web.Fail(err)
	}

	ws, err := actions.LoadPeriodWorkspace(r, workspace, period)
	if err != nil {
		return web.Fail(err)
	}

	importProps := make([]importProp, len(ws.Imports))
	for i, imp := range ws.Imports {
		importProps[i] = toImportProp(imp)
	}

	templateProps := make([]templateOption, len(ws.Templates))
	for i, t := range ws.Templates {
		templateProps[i] = templateOption{ID: t.ID, Name: t.Name, SourceKind: t.SourceKind}
	}

	repProps := make([]repOption, len(ws.Reps))
	for i, rep := range ws.Reps {
		repProps[i] = repOption{ID: rep.ID, Code: rep.Code, Name: rep.Name, Active: rep.Active}
	}

	statementProps := make([]statementProp, len(ws.Statements))
	for i, stmt := range ws.Statements {
		rep := ws.RepByID[stmt.RepID]
		repName := rep.Name
		repCode := rep.Code
		groups := stmt.SummaryJSON.V.Groups
		if groups == nil {
			groups = []models.SummaryGroup{}
		}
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
			Groups:           groups,
			Lines:            toLineProps(ws.LinesByStatement[stmt.ID]),
		}
	}

	adjustmentProps := make([]adjustmentProp, len(ws.Adjustments))
	for i, adj := range ws.Adjustments {
		rep := ws.RepByID[adj.RepID]
		adjustmentProps[i] = adjustmentProp{
			ID:          adj.ID,
			RepID:       adj.RepID,
			RepName:     rep.Name,
			RepCode:     rep.Code,
			AmountCents: adj.AmountCents,
			Reason:      adj.Reason,
			CreatedAt:   adj.CreatedAt,
		}
	}

	canWrite, err := auth.Can(r, models.UpdatePeriod(&period))
	if err != nil {
		return web.Fail(err)
	}

	inviteToBulto, err := partnerinvite.Show(r, models.CurrentUser(r), &period)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Periods/Show", inertia.Props{
		"inviteToBulto": inviteToBulto,
		"workspace":     shared.Prop(workspace),
		"period":        shared.ToPeriodProp(period),
		"imports":       importProps,
		"templates":     templateProps,
		"reps":          repProps,
		"statements":    statementProps,
		"adjustments":   adjustmentProps,
		"guardrails":    ws.Guardrails,
		"canWrite":      canWrite,
	})
}

func Destroy(r *web.Request) *web.Response {
	workspace, period, resp := shared.WorkspaceAnd[models.Period](r, "period")
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.DeletePeriod(&period)); err != nil {
		return web.Fail(err)
	}
	if actions.RequireOpenPeriod(period) != nil {
		return shared.DenyPeriodClosed()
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
