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

const dashboardPeriodChips = 4

const dashboardActivity = 4

const dashboardTopSales = 5

type Dashboard struct {
	Periods    []DashboardPeriod   `json:"periods"`
	Period     *DashboardPeriod    `json:"period"`
	Totals     DashboardTotals     `json:"totals"`
	Pacing     *DashboardPacing    `json:"pacing"`
	Categories []DashboardCategory `json:"categories"`
	Reps       []DashboardRep      `json:"reps"`
	Daily      DashboardDaily      `json:"daily"`
	Checks     DashboardChecks     `json:"checks"`
	Activity   []DashboardActivity `json:"activity"`
}

type DashboardPeriod struct {
	ID             int64               `json:"id"`
	YearMonth      string              `json:"year_month"`
	Label          string              `json:"label"`
	Status         models.PeriodStatus `json:"status"`
	ClosedAt       *time.Time          `json:"closed_at"`
	NetPayoutCents int64               `json:"net_payout_cents"`
}

type DashboardTotals struct {
	NetPayoutCents          int64   `json:"net_payout_cents"`
	CommissionCents         int64   `json:"commission_cents"`
	AdjustmentsCents        int64   `json:"adjustments_cents"`
	GrossCents              int64   `json:"gross_cents"`
	RepCount                int     `json:"rep_count"`
	TransactionCount        int     `json:"transaction_count"`
	PreviousLabel           *string `json:"previous_label"`
	PreviousCommissionCents *int64  `json:"previous_commission_cents"`
	CommissionChangeBps     *int64  `json:"commission_change_bps"`
	GrossChangeBps          *int64  `json:"gross_change_bps"`
	SameDays                bool    `json:"same_days"`
}

type DashboardPacing struct {
	ThroughDay               int    `json:"through_day"`
	DaysInMonth              int    `json:"days_in_month"`
	ProjectedCommissionCents int64  `json:"projected_commission_cents"`
	CommissionChangeBps      *int64 `json:"commission_change_bps"`
}

type DashboardCategory struct {
	Name            string          `json:"name"`
	CommissionCents int64           `json:"commission_cents"`
	ShareBps        int64           `json:"share_bps"`
	SaleCount       int             `json:"sale_count"`
	TopSales        []DashboardSale `json:"top_sales"`
}

type DashboardSale struct {
	LineID          int64  `json:"line_id"`
	Client          string `json:"client"`
	RateBps         int    `json:"rate_bps"`
	CommissionCents int64  `json:"commission_cents"`
}

type DashboardDay struct {
	CommissionCents int64 `json:"commission_cents"`
	SaleCount       int   `json:"sale_count"`
}

type DashboardDaily struct {
	Current  []DashboardDay `json:"current"`
	Previous []DashboardDay `json:"previous"`
}

type DashboardRep struct {
	ID              int64            `json:"id"`
	Code            string           `json:"code"`
	Name            string           `json:"name"`
	CommissionCents int64            `json:"commission_cents"`
	NetPayoutCents  int64            `json:"net_payout_cents"`
	ShareBps        int64            `json:"share_bps"`
	CategoryCents   map[string]int64 `json:"category_cents"`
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
		Daily:      DashboardDaily{Current: []DashboardDay{}, Previous: []DashboardDay{}},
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
	if selected >= dashboardPeriodChips {
		dash.Periods = append(dash.Periods, toDashboardPeriod(periods[selected]))
	}
	sort.SliceStable(dash.Periods, func(i, j int) bool { return dash.Periods[i].YearMonth < dash.Periods[j].YearMonth })

	netByPeriod, err := netPayoutByPeriod(ctx, workspace.ID, dash.Periods)
	if err != nil {
		return Dashboard{}, err
	}
	for i := range dash.Periods {
		dash.Periods[i].NetPayoutCents = netByPeriod[dash.Periods[i].ID]
	}

	period := periods[selected]
	current := toDashboardPeriod(period)
	current.NetPayoutCents = netByPeriod[period.ID]
	dash.Period = &current

	previous, err := previousPeriod(period, periods, func(periodID int64) (bool, error) {
		return model.Query[models.Statement]().
			WhereEq("workspace_id", workspace.ID).
			WhereEq("period_id", periodID).
			Exists(ctx)
	})
	if err != nil {
		return Dashboard{}, err
	}

	reps, err := model.Query[models.Rep]().WhereEq("workspace_id", workspace.ID).Get(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	repByID := make(map[int64]models.Rep, len(reps))
	for _, rep := range reps {
		repByID[rep.ID] = rep
	}

	snap, err := loadPeriodSnapshot(ctx, period)
	if err != nil {
		return Dashboard{}, err
	}
	txnByID := make(map[int64]models.Transaction, len(snap.inputs.txns))
	for _, txn := range snap.inputs.txns {
		txnByID[txn.ID] = txn
	}
	lines := lineDetails(snap.lines, txnByID)
	dash.Totals, dash.Reps = summarizeStatements(snap.statements, repByID)
	dash.Categories = commissionByCategory(lines, dash.Totals.CommissionCents)
	assignRepCategories(dash.Reps, snap.statements, lines)
	if dash.Daily.Current, err = commissionByDay(period.YearMonth, lines); err != nil {
		return Dashboard{}, err
	}
	dash.Totals.TransactionCount = len(snap.inputs.txns)

	var previousLines []StatementLineDetail
	if previous != nil {
		previousStatements, pl, err := periodStatements(ctx, workspace.ID, previous.ID)
		if err != nil {
			return Dashboard{}, err
		}
		previousLines = pl
		if dash.Daily.Previous, err = commissionByDay(previous.YearMonth, previousLines); err != nil {
			return Dashboard{}, err
		}
		label := PeriodLabelES(previous.YearMonth)
		var commissionCents, grossCents int64
		for _, stmt := range previousStatements {
			commissionCents += stmt.CommissionCents
			grossCents += stmt.GrossVolumeCents
		}
		if change, ok := commission.ChangeBps(dash.Totals.GrossCents, grossCents); ok {
			dash.Totals.GrossChangeBps = &change
		}
		dash.Totals.PreviousLabel = &label
		dash.Totals.PreviousCommissionCents = &commissionCents
		if change, ok := commission.ChangeBps(dash.Totals.CommissionCents, commissionCents); ok {
			dash.Totals.CommissionChangeBps = &change
		}
	}

	if period.Status != models.PeriodClosed {
		var gross *int64
		dash.Pacing, gross, err = dashboardPacing(period, lines, previous, previousLines)
		if err != nil {
			return Dashboard{}, err
		}
		if dash.Pacing != nil {
			dash.Totals.CommissionChangeBps = dash.Pacing.CommissionChangeBps
			dash.Totals.GrossChangeBps = gross
			dash.Totals.SameDays = true
		}
	}

	guardrails := snap.guardrails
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

func periodStatements(ctx context.Context, workspaceID, periodID int64) ([]models.Statement, []StatementLineDetail, error) {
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
	if err != nil {
		return nil, nil, err
	}
	details, err := frozenLineDetails(ctx, workspaceID, lines)
	return statements, details, err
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
		if share, ok := commission.ShareBps(reps[i].NetPayoutCents, totals.NetPayoutCents); ok {
			reps[i].ShareBps = share
		}
	}
	sort.SliceStable(reps, func(i, j int) bool { return reps[i].NetPayoutCents > reps[j].NetPayoutCents })
	return totals, reps
}

func dashboardCategoryName(line StatementLineDetail) string {
	name := strings.TrimSpace(line.Category)
	if name == "" || strings.EqualFold(name, commission.UnclassifiedCategory) {
		return "Sin rubro"
	}
	return name
}

func commissionByCategory(lines []StatementLineDetail, totalCents int64) []DashboardCategory {
	byName := map[string]*DashboardCategory{}
	for _, line := range lines {
		if line.Line.TransactionID == nil {
			continue
		}
		name := dashboardCategoryName(line)
		category, ok := byName[name]
		if !ok {
			category = &DashboardCategory{Name: name}
			byName[name] = category
		}
		category.CommissionCents += line.Line.CommissionCents
		category.SaleCount++
		category.TopSales = append(category.TopSales, DashboardSale{
			LineID:          line.Line.ID,
			Client:          line.ClientName,
			RateBps:         line.Line.EffectiveRateBps,
			CommissionCents: line.Line.CommissionCents,
		})
	}
	categories := make([]DashboardCategory, 0, len(byName))
	for _, category := range byName {
		category.ShareBps, _ = commission.ShareBps(category.CommissionCents, totalCents)
		sort.SliceStable(category.TopSales, func(i, j int) bool {
			return category.TopSales[i].CommissionCents > category.TopSales[j].CommissionCents
		})
		category.TopSales = category.TopSales[:min(len(category.TopSales), dashboardTopSales)]
		categories = append(categories, *category)
	}
	sort.Slice(categories, func(i, j int) bool {
		if categories[i].CommissionCents != categories[j].CommissionCents {
			return categories[i].CommissionCents > categories[j].CommissionCents
		}
		return categories[i].Name < categories[j].Name
	})
	return categories
}

func assignRepCategories(reps []DashboardRep, statements []models.Statement, lines []StatementLineDetail) {
	repByStatement := make(map[int64]int64, len(statements))
	for _, stmt := range statements {
		repByStatement[stmt.ID] = stmt.RepID
	}
	centsByRep := map[int64]map[string]int64{}
	for _, line := range lines {
		if line.Line.TransactionID == nil {
			continue
		}
		repID := repByStatement[line.Line.StatementID]
		if centsByRep[repID] == nil {
			centsByRep[repID] = map[string]int64{}
		}
		centsByRep[repID][dashboardCategoryName(line)] += line.Line.CommissionCents
	}
	for i := range reps {
		reps[i].CategoryCents = centsByRep[reps[i].ID]
		if reps[i].CategoryCents == nil {
			reps[i].CategoryCents = map[string]int64{}
		}
	}
}

func commissionByDay(yearMonth string, lines []StatementLineDetail) ([]DashboardDay, error) {
	month, err := time.Parse("2006-01", yearMonth)
	if err != nil {
		return nil, err
	}
	days := make([]DashboardDay, month.AddDate(0, 1, -1).Day())
	for _, line := range lines {
		if line.Line.TransactionID == nil {
			continue
		}
		occurredOn, err := time.Parse("2006-01-02", line.OccurredOn)
		if err != nil || !commission.InMonth(yearMonth, occurredOn) {
			continue
		}
		day := &days[occurredOn.Day()-1]
		day.CommissionCents += line.Line.CommissionCents
		day.SaleCount++
	}
	return days, nil
}

func netPayoutByPeriod(ctx context.Context, workspaceID int64, periods []DashboardPeriod) (map[int64]int64, error) {
	ids := make([]int64, len(periods))
	for i, period := range periods {
		ids[i] = period.ID
	}
	statements, err := model.Query[models.Statement]().
		WhereEq("workspace_id", workspaceID).
		WhereIn("period_id", ids).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	net := make(map[int64]int64, len(periods))
	for _, stmt := range statements {
		net[stmt.PeriodID] += stmt.NetPayoutCents
	}
	return net, nil
}

func dashboardPacing(period models.Period, lines []StatementLineDetail, previous *models.Period, previousLines []StatementLineDetail) (*DashboardPacing, *int64, error) {
	previousYearMonth := ""
	if previous != nil {
		previousYearMonth = previous.YearMonth
	}
	result, err := paceSameDays(period.YearMonth, lines, previousYearMonth, previousLines)
	if err != nil || result == nil {
		return nil, nil, err
	}
	return &DashboardPacing{
		ThroughDay:               result.ThroughDay,
		DaysInMonth:              result.DaysInMonth,
		ProjectedCommissionCents: result.ProjectedCommissionCents,
		CommissionChangeBps:      result.CommissionChangeBps,
	}, result.GrossChangeBps, nil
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

	var closed []models.Period
	for _, period := range periods {
		if len(closed) == dashboardActivity {
			break
		}
		if period.Status != models.PeriodClosed || period.ClosedAt == nil {
			continue
		}
		closed = append(closed, period)
	}
	netByPeriod := map[int64]int64{}
	if len(closed) > 0 {
		closedIDs := make([]int64, len(closed))
		for i, period := range closed {
			closedIDs[i] = period.ID
		}
		statements, err := model.Query[models.Statement]().
			WhereEq("workspace_id", workspaceID).
			WhereIn("period_id", closedIDs).
			Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, stmt := range statements {
			netByPeriod[stmt.PeriodID] += stmt.NetPayoutCents
		}
	}
	for _, period := range closed {
		net := netByPeriod[period.ID]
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
