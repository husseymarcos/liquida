package actions

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/internal/commission"
	"app/models"
)

// dashboardPeriodChips is how many recent periods the dashboard offers
// as quick switches.
const dashboardPeriodChips = 4

// dashboardActivity caps the activity feed.
const dashboardActivity = 4

// Dashboard is the workspace home: one period's payout picture plus the
// recent activity around it. Every amount comes from calculated
// statements, never recomputed here.
type Dashboard struct {
	Periods    []DashboardPeriod   `json:"periods"`
	Period     *DashboardPeriod    `json:"period"`
	Totals     DashboardTotals     `json:"totals"`
	Pacing     *DashboardPacing    `json:"pacing"`
	Categories []DashboardCategory `json:"categories"`
	Reps       []DashboardRep      `json:"reps"`
	Checks     DashboardChecks     `json:"checks"`
	Activity   []DashboardActivity `json:"activity"`
}

type DashboardPeriod struct {
	ID        int64               `json:"id"`
	YearMonth string              `json:"year_month"`
	Label     string              `json:"label"`
	Status    models.PeriodStatus `json:"status"`
	ClosedAt  *time.Time          `json:"closed_at"`
}

type DashboardTotals struct {
	NetPayoutCents   int64 `json:"net_payout_cents"`
	CommissionCents  int64 `json:"commission_cents"`
	AdjustmentsCents int64 `json:"adjustments_cents"`
	GrossCents       int64 `json:"gross_cents"`
	RepCount         int   `json:"rep_count"`
	TransactionCount int   `json:"transaction_count"`
	// Previous* are the prior period's totals, nil when there is none.
	PreviousLabel           *string `json:"previous_label"`
	PreviousCommissionCents *int64  `json:"previous_commission_cents"`
	CommissionChangeBps     *int64  `json:"commission_change_bps"`
	GrossChangeBps          *int64  `json:"gross_change_bps"`
	// SameDays marks changes measured over the same days of the
	// previous month because the selected month is still in progress.
	SameDays bool `json:"same_days"`
}

// DashboardPacing projects an in-progress month from the days imported
// so far, comparing against the same days of the previous month.
type DashboardPacing struct {
	ThroughDay               int    `json:"through_day"`
	DaysInMonth              int    `json:"days_in_month"`
	ProjectedCommissionCents int64  `json:"projected_commission_cents"`
	CommissionChangeBps      *int64 `json:"commission_change_bps"`
}

type DashboardCategory struct {
	Name            string `json:"name"`
	CommissionCents int64  `json:"commission_cents"`
	ShareBps        int64  `json:"share_bps"`
}

type DashboardRep struct {
	ID              int64  `json:"id"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	CommissionCents int64  `json:"commission_cents"`
	NetPayoutCents  int64  `json:"net_payout_cents"`
	ShareBps        int64  `json:"share_bps"`
}

type DashboardChecks struct {
	HasStatements     bool               `json:"has_statements"`
	Balanced          bool               `json:"balanced"`
	Stale             bool               `json:"stale"`
	UnclassifiedCount int                `json:"unclassified_count"`
	Warnings          []GuardrailWarning `json:"warnings"`
}

type DashboardActivity struct {
	Kind        string    `json:"kind"`
	Title       string    `json:"title"`
	Detail      string    `json:"detail"`
	AmountCents *int64    `json:"amount_cents"`
	PeriodID    int64     `json:"period_id"`
	At          time.Time `json:"at"`
}

// LoadDashboard builds the dashboard for one workspace period. A zero
// periodID picks the most recent period. It returns an empty dashboard
// when the workspace has no periods yet.
func LoadDashboard(ctx context.Context, workspace models.Workspace, periodID int64) (Dashboard, error) {
	periods, err := model.Query[models.Period]().
		WhereEq("workspace_id", workspace.ID).
		OrderByDesc("year_month").
		OrderByDesc("id").
		Get(ctx)
	if err != nil {
		return Dashboard{}, err
	}

	dash := Dashboard{
		Periods:    []DashboardPeriod{},
		Categories: []DashboardCategory{},
		Reps:       []DashboardRep{},
		Activity:   []DashboardActivity{},
		Checks:     DashboardChecks{Warnings: []GuardrailWarning{}},
	}
	if len(periods) == 0 {
		return dash, nil
	}

	selected := 0
	for i, period := range periods {
		if period.ID == periodID {
			selected = i
		}
	}
	for i := 0; i < len(periods) && i < dashboardPeriodChips; i++ {
		dash.Periods = append(dash.Periods, toDashboardPeriod(periods[i]))
	}
	// Keep an older selected period reachable from the chips.
	if selected >= dashboardPeriodChips {
		dash.Periods = append(dash.Periods, toDashboardPeriod(periods[selected]))
	}
	// Chips read oldest to newest, left to right.
	sort.SliceStable(dash.Periods, func(i, j int) bool { return dash.Periods[i].YearMonth < dash.Periods[j].YearMonth })

	period := periods[selected]
	current := toDashboardPeriod(period)
	dash.Period = &current

	var previous *models.Period
	if selected+1 < len(periods) {
		previous = &periods[selected+1]
	}

	reps, err := model.Query[models.Rep]().WhereEq("workspace_id", workspace.ID).Get(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	repByID := make(map[int64]models.Rep, len(reps))
	for _, rep := range reps {
		repByID[rep.ID] = rep
	}

	statements, lines, err := periodStatements(ctx, workspace.ID, period.ID)
	if err != nil {
		return Dashboard{}, err
	}
	dash.Totals, dash.Reps = summarizeStatements(statements, repByID)
	dash.Categories = commissionByCategory(lines, dash.Totals.CommissionCents)

	txnCount, err := model.Query[models.Transaction]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("period_id", period.ID).
		Count(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	dash.Totals.TransactionCount = txnCount

	var previousLines []models.StatementLine
	if previous != nil {
		previousStatements, pl, err := periodStatements(ctx, workspace.ID, previous.ID)
		if err != nil {
			return Dashboard{}, err
		}
		previousLines = pl
		label := PeriodLabelES(previous.YearMonth)
		var commissionCents, grossCents int64
		for _, stmt := range previousStatements {
			commissionCents += stmt.CommissionCents
			grossCents += stmt.GrossVolumeCents
		}
		if grossCents != 0 {
			change := changeBps(dash.Totals.GrossCents, grossCents)
			dash.Totals.GrossChangeBps = &change
		}
		dash.Totals.PreviousLabel = &label
		dash.Totals.PreviousCommissionCents = &commissionCents
		if commissionCents != 0 {
			change := changeBps(dash.Totals.CommissionCents, commissionCents)
			dash.Totals.CommissionChangeBps = &change
		}
	}

	if period.Status != models.PeriodClosed {
		var gross *int64
		dash.Pacing, gross, err = dashboardPacing(period, lines, previous, previousLines)
		if err != nil {
			return Dashboard{}, err
		}
		// A month in progress compares against the same days of the
		// previous month, not its full total.
		if dash.Pacing != nil {
			dash.Totals.CommissionChangeBps = dash.Pacing.CommissionChangeBps
			dash.Totals.GrossChangeBps = gross
			dash.Totals.SameDays = true
		}
	}

	guardrails, err := ComputeGuardrails(ctx, period)
	if err != nil {
		return Dashboard{}, err
	}
	dash.Checks = DashboardChecks{
		HasStatements:     guardrails.HasStatements,
		Balanced:          guardrails.Balanced,
		Stale:             guardrails.Stale,
		UnclassifiedCount: guardrails.UnclassifiedCount,
		Warnings:          guardrails.Warnings,
	}
	if dash.Checks.Warnings == nil {
		dash.Checks.Warnings = []GuardrailWarning{}
	}

	dash.Activity, err = recentActivity(ctx, workspace.ID, periods)
	if err != nil {
		return Dashboard{}, err
	}
	return dash, nil
}

func toDashboardPeriod(period models.Period) DashboardPeriod {
	return DashboardPeriod{
		ID:        period.ID,
		YearMonth: period.YearMonth,
		Label:     PeriodLabelES(period.YearMonth),
		Status:    period.Status,
		ClosedAt:  period.ClosedAt,
	}
}

func periodStatements(ctx context.Context, workspaceID, periodID int64) ([]models.Statement, []models.StatementLine, error) {
	statements, err := model.Query[models.Statement]().
		WhereEq("workspace_id", workspaceID).
		WhereEq("period_id", periodID).
		Get(ctx)
	if err != nil || len(statements) == 0 {
		return statements, nil, err
	}
	ids := make([]int64, len(statements))
	for i, stmt := range statements {
		ids[i] = stmt.ID
	}
	lines, err := model.Query[models.StatementLine]().
		WhereEq("workspace_id", workspaceID).
		WhereIn("statement_id", ids).
		Get(ctx)
	return statements, lines, err
}

func summarizeStatements(statements []models.Statement, repByID map[int64]models.Rep) (DashboardTotals, []DashboardRep) {
	var totals DashboardTotals
	reps := make([]DashboardRep, 0, len(statements))
	for _, stmt := range statements {
		totals.NetPayoutCents += stmt.NetPayoutCents
		totals.CommissionCents += stmt.CommissionCents
		totals.AdjustmentsCents += stmt.AdjustmentsCents
		totals.GrossCents += stmt.GrossVolumeCents
		rep := repByID[stmt.RepID]
		reps = append(reps, DashboardRep{
			ID:              stmt.RepID,
			Code:            rep.Code,
			Name:            rep.Name,
			CommissionCents: stmt.CommissionCents,
			NetPayoutCents:  stmt.NetPayoutCents,
		})
	}
	totals.RepCount = len(statements)
	for i := range reps {
		reps[i].ShareBps = shareBps(reps[i].NetPayoutCents, totals.NetPayoutCents)
	}
	sort.SliceStable(reps, func(i, j int) bool { return reps[i].NetPayoutCents > reps[j].NetPayoutCents })
	return totals, reps
}

func commissionByCategory(lines []models.StatementLine, totalCents int64) []DashboardCategory {
	byName := map[string]int64{}
	for _, line := range lines {
		// Adjustment lines carry no transaction and no category.
		if line.TransactionID == nil {
			continue
		}
		name := commission.UnclassifiedCategory
		if line.Category != nil && strings.TrimSpace(*line.Category) != "" {
			name = *line.Category
		}
		byName[name] += line.CommissionCents
	}
	categories := make([]DashboardCategory, 0, len(byName))
	for name, cents := range byName {
		if strings.EqualFold(name, commission.UnclassifiedCategory) {
			name = "Sin rubro"
		}
		categories = append(categories, DashboardCategory{Name: name, CommissionCents: cents, ShareBps: shareBps(cents, totalCents)})
	}
	sort.Slice(categories, func(i, j int) bool {
		if categories[i].CommissionCents != categories[j].CommissionCents {
			return categories[i].CommissionCents > categories[j].CommissionCents
		}
		return categories[i].Name < categories[j].Name
	})
	return categories
}

// shareBps is part/total in basis points, rounded half up. Display only.
func shareBps(part, total int64) int64 {
	if total <= 0 || part <= 0 {
		return 0
	}
	return (part*10_000*2 + total) / (total * 2)
}

func dashboardPacing(period models.Period, lines []models.StatementLine, previous *models.Period, previousLines []models.StatementLine) (*DashboardPacing, *int64, error) {
	current, throughDay := paceLines(lines)
	if throughDay == 0 {
		return nil, nil, nil
	}
	var prior []commission.Line
	if previous != nil {
		prior, _ = paceLines(previousLines)
	}
	result, err := commission.Pace(commission.PaceInput{
		Current:          current,
		Previous:         prior,
		CurrentYearMonth: period.YearMonth,
		ThroughDay:       throughDay,
	})
	if err != nil {
		return nil, nil, err
	}
	return &DashboardPacing{
		ThroughDay:               result.ThroughDay,
		DaysInMonth:              result.DaysInMonth,
		ProjectedCommissionCents: result.ProjectedCommissionCents,
		CommissionChangeBps:      result.CommissionChangeBps,
	}, result.GrossChangeBps, nil
}

// paceLines converts snapshot statement lines to engine lines for
// pacing, returning the latest day of the month present.
func paceLines(lines []models.StatementLine) ([]commission.Line, int) {
	out := make([]commission.Line, 0, len(lines))
	throughDay := 0
	for _, line := range lines {
		if line.OccurredOn == nil {
			continue
		}
		var gross int64
		if line.GrossCents != nil {
			gross = *line.GrossCents
		}
		throughDay = max(throughDay, line.OccurredOn.Day)
		out = append(out, commission.Line{
			OccurredOn:      line.OccurredOn.In(time.UTC),
			GrossCents:      gross,
			BaseCents:       line.BaseCents,
			RateBps:         line.EffectiveRateBps,
			CommissionCents: line.CommissionCents,
		})
	}
	return out, throughDay
}

func recentActivity(ctx context.Context, workspaceID int64, periods []models.Period) ([]DashboardActivity, error) {
	labelByPeriod := make(map[int64]string, len(periods))
	for _, period := range periods {
		labelByPeriod[period.ID] = PeriodLabelES(period.YearMonth)
	}

	imports, err := model.Query[models.Import]().
		WhereEq("workspace_id", workspaceID).
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(dashboardActivity).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	activity := make([]DashboardActivity, 0, dashboardActivity*2)
	for _, imp := range imports {
		activity = append(activity, DashboardActivity{
			Kind:     "import",
			Title:    imp.OriginalFilename,
			Detail:   importDetail(imp, labelByPeriod[imp.PeriodID]),
			PeriodID: imp.PeriodID,
			At:       imp.CreatedAt,
		})
	}

	closes := 0
	for _, period := range periods {
		if closes == dashboardActivity {
			break
		}
		if period.Status != models.PeriodClosed || period.ClosedAt == nil {
			continue
		}
		closes++
		statements, err := model.Query[models.Statement]().
			WhereEq("workspace_id", workspaceID).
			WhereEq("period_id", period.ID).
			Get(ctx)
		if err != nil {
			return nil, err
		}
		var net int64
		for _, stmt := range statements {
			net += stmt.NetPayoutCents
		}
		activity = append(activity, DashboardActivity{
			Kind:        "close",
			Title:       "Cierre de " + monthNamesES[periodMonth(period.YearMonth)],
			Detail:      "Liquidaciones congeladas",
			AmountCents: &net,
			PeriodID:    period.ID,
			At:          *period.ClosedAt,
		})
	}

	sort.SliceStable(activity, func(i, j int) bool { return activity[i].At.After(activity[j].At) })
	if len(activity) > dashboardActivity {
		activity = activity[:dashboardActivity]
	}
	return activity, nil
}

func importDetail(imp models.Import, periodLabel string) string {
	switch imp.Status {
	case models.ImportFailed:
		return "Falló · " + periodLabel
	case models.ImportPending, models.ImportProcessing:
		return "Procesando · " + periodLabel
	}
	rows := "1 fila"
	if imp.RowCount != 1 {
		rows = strconv.Itoa(imp.RowCount) + " filas"
	}
	return rows + " · " + periodLabel
}

func periodMonth(yearMonth string) int {
	t, err := time.Parse("2006-01", yearMonth)
	if err != nil {
		return 0
	}
	return int(t.Month())
}
