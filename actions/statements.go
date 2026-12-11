package actions

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/internal/commission"
	"app/models"
)

// ErrStatementUnbalanced reports a statement whose frozen lines,
// adjustments or groups do not reconcile to its frozen totals. Exports
// refuse to render such a statement instead of publishing totals that
// disagree with the snapshot.
var ErrStatementUnbalanced = errors.New("actions: statement does not reconcile to its frozen totals")

// StatementLineDetail is one frozen line resolved for display and
// export: snapshot columns first, then the source transaction, then
// the line description written at calculation time.
type StatementLineDetail struct {
	Line          models.StatementLine
	OccurredOn    string
	ExternalRef   string
	ClientName    string
	Category      string
	PaymentMethod string
	GrossCents    *int64
}

// PreviousStatement is the nearest earlier statement for the same rep.
type PreviousStatement struct {
	YearMonth        string
	GrossVolumeCents int64
	CommissionCents  int64
	NetPayoutCents   int64
}

// StatementReport bundles everything an audit export or PDF deck needs
// for one frozen statement, with totals verified to the cent.
type StatementReport struct {
	Statement       models.Statement
	Workspace       models.Workspace
	Period          models.Period
	Rep             models.Rep
	Lines           []StatementLineDetail
	Groups          []SummaryGroup
	Adjustments     []SnapshotAdjustment
	BaseVolumeCents int64
	Previous        *PreviousStatement
}

// LoadStatementReportByID loads a statement by ID and assembles its
// verified export report.
func LoadStatementReportByID(ctx context.Context, statementID int64) (StatementReport, error) {
	statement, err := model.Find[models.Statement](ctx, statementID)
	if err != nil {
		return StatementReport{}, err
	}
	return LoadStatementReport(ctx, statement)
}

// LoadStatementReport assembles the export report for a statement and
// verifies that its lines, groups and adjustments reconcile to the
// frozen statement totals.
func LoadStatementReport(ctx context.Context, statement models.Statement) (StatementReport, error) {
	report := StatementReport{Statement: statement}

	workspace, err := model.Find[models.Workspace](ctx, statement.WorkspaceID)
	if err != nil {
		return report, err
	}
	period, err := model.Find[models.Period](ctx, statement.PeriodID)
	if err != nil {
		return report, err
	}
	if period.WorkspaceID != statement.WorkspaceID {
		return report, fmt.Errorf("%w: statement period belongs to another workspace", ErrStatementUnbalanced)
	}
	rep, err := model.Find[models.Rep](ctx, statement.RepID)
	if err != nil {
		return report, err
	}
	report.Workspace = workspace
	report.Period = period
	report.Rep = rep

	lines, err := model.Query[models.StatementLine]().
		WhereEq("workspace_id", statement.WorkspaceID).
		WhereEq("statement_id", statement.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return report, err
	}
	if report.Lines, err = frozenLineDetails(ctx, statement.WorkspaceID, lines); err != nil {
		return report, err
	}
	sort.SliceStable(report.Lines, func(i, j int) bool {
		if report.Lines[i].OccurredOn != report.Lines[j].OccurredOn {
			return report.Lines[i].OccurredOn < report.Lines[j].OccurredOn
		}
		return report.Lines[i].Line.ID < report.Lines[j].Line.ID
	})

	summary := ReadSummary(statement.SummaryJSON)
	report.Groups = summary.Groups
	report.Adjustments = summary.Adjustments
	report.BaseVolumeCents = summary.BaseVolumeCents

	previous, err := loadPreviousStatement(ctx, statement, period)
	if err != nil {
		return report, err
	}
	report.Previous = previous

	if err := VerifyStatementReport(report); err != nil {
		return report, err
	}
	return report, nil
}

// loadPreviousStatement finds the rep's statement in the nearest
// earlier period of the workspace.
func loadPreviousStatement(ctx context.Context, statement models.Statement, period models.Period) (*PreviousStatement, error) {
	periods, err := model.Query[models.Period]().
		WhereEq("workspace_id", statement.WorkspaceID).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	statements, err := model.Query[models.Statement]().
		WhereEq("workspace_id", statement.WorkspaceID).
		WhereEq("rep_id", statement.RepID).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	return previousStatement(period, periods, statements), nil
}

func previousStatement(current models.Period, periods []models.Period, statements []models.Statement) *PreviousStatement {
	periodByID := make(map[int64]models.Period, len(periods))
	for _, p := range periods {
		periodByID[p.ID] = p
	}
	var best *models.Statement
	var bestPeriod models.Period
	for i, stmt := range statements {
		p, ok := periodByID[stmt.PeriodID]
		if !ok || p.YearMonth >= current.YearMonth {
			continue
		}
		if best == nil || p.YearMonth > bestPeriod.YearMonth || (p.YearMonth == bestPeriod.YearMonth && p.ID > bestPeriod.ID) {
			best, bestPeriod = &statements[i], p
		}
	}
	if best == nil {
		return nil
	}
	return &PreviousStatement{
		YearMonth:        bestPeriod.YearMonth,
		GrossVolumeCents: best.GrossVolumeCents,
		CommissionCents:  best.CommissionCents,
		NetPayoutCents:   best.NetPayoutCents,
	}
}

// frozenLineDetails resolves frozen statement lines for display, export
// and pacing. This is the one place the fallback policy lives: snapshot
// columns first, then the source transaction (for rows calculated before
// the snapshot columns existed), then the description written at
// calculation time.
func frozenLineDetails(ctx context.Context, workspaceID int64, lines []models.StatementLine) ([]StatementLineDetail, error) {
	var txnIDs []int64
	for _, line := range lines {
		if line.TransactionID != nil {
			txnIDs = append(txnIDs, *line.TransactionID)
		}
	}
	txnByID := map[int64]models.Transaction{}
	if len(txnIDs) > 0 {
		txns, err := model.Query[models.Transaction]().
			WhereEq("workspace_id", workspaceID).
			WhereIn("id", txnIDs).
			Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, txn := range txns {
			txnByID[txn.ID] = txn
		}
	}

	details := make([]StatementLineDetail, len(lines))
	for i, line := range lines {
		var txn *models.Transaction
		if line.TransactionID != nil {
			if found, ok := txnByID[*line.TransactionID]; ok {
				txn = &found
			}
		}
		details[i] = resolveLineDetail(line, txn)
	}
	return details, nil
}

// pacingLines converts resolved frozen lines into engine lines for
// commission.Pace, skipping lines without a date, and returns the latest
// day of the month present.
func pacingLines(details []StatementLineDetail) ([]commission.Line, int) {
	out := make([]commission.Line, 0, len(details))
	throughDay := 0
	for _, detail := range details {
		occurredOn, err := time.Parse("2006-01-02", detail.OccurredOn)
		if err != nil {
			continue
		}
		var gross int64
		if detail.GrossCents != nil {
			gross = *detail.GrossCents
		}
		throughDay = max(throughDay, occurredOn.Day())
		out = append(out, commission.Line{
			OccurredOn:      occurredOn,
			GrossCents:      gross,
			BaseCents:       detail.Line.BaseCents,
			RateBps:         detail.Line.EffectiveRateBps,
			CommissionCents: detail.Line.CommissionCents,
		})
	}
	return out, throughDay
}

// VerifyStatementReport checks the frozen snapshot against itself: the
// engine's balance invariant, the frozen adjustments against the
// adjustments total, and the line gross amounts against the gross
// volume, all to the exact cent.
func VerifyStatementReport(report StatementReport) error {
	stmt := report.Statement
	lines := make([]models.StatementLine, len(report.Lines))
	for i, detail := range report.Lines {
		lines[i] = detail.Line
	}
	groups := report.Groups
	if len(groups) == 0 {
		groups = legacyUngroupedTotal(lines)
	}
	if _, err := reconcileStatement(stmt, lines, groups); err != nil {
		return fmt.Errorf("%w: %w", ErrStatementUnbalanced, err)
	}
	var adjSum int64
	for _, adj := range report.Adjustments {
		adjSum += adj.AmountCents
	}
	if adjSum != stmt.AdjustmentsCents {
		return fmt.Errorf("%w: adjustments sum %d, statement adjustments %d", ErrStatementUnbalanced, adjSum, stmt.AdjustmentsCents)
	}
	var grossSum int64
	for _, detail := range report.Lines {
		if detail.GrossCents == nil {
			return nil
		}
		grossSum += *detail.GrossCents
	}
	if len(report.Lines) > 0 && grossSum != stmt.GrossVolumeCents {
		return fmt.Errorf("%w: lines gross sum %d, statement gross volume %d", ErrStatementUnbalanced, grossSum, stmt.GrossVolumeCents)
	}
	return nil
}

func legacyUngroupedTotal(lines []models.StatementLine) []SummaryGroup {
	var total int64
	for _, line := range lines {
		total += line.CommissionCents
	}
	return []SummaryGroup{{CommissionCents: total}}
}

func resolveLineDetail(line models.StatementLine, txn *models.Transaction) StatementLineDetail {
	detail := StatementLineDetail{Line: line}
	parsedClient, parsedCategory, parsedMethod, parsedDate, parsedRef := parseLineDescription(line.Description)

	if line.OccurredOn != nil {
		detail.OccurredOn = line.OccurredOn.String()
	} else if txn != nil {
		detail.OccurredOn = txn.OccurredOn.String()
	} else {
		detail.OccurredOn = parsedDate
	}

	switch {
	case line.ClientName != nil && strings.TrimSpace(*line.ClientName) != "":
		detail.ClientName = *line.ClientName
	case txn != nil && strings.TrimSpace(txn.ClientName) != "":
		detail.ClientName = txn.ClientName
	default:
		detail.ClientName = parsedClient
	}

	switch {
	case line.Category != nil && strings.TrimSpace(*line.Category) != "":
		detail.Category = *line.Category
	case txn != nil && txn.ResolvedCategory != nil && strings.TrimSpace(*txn.ResolvedCategory) != "":
		detail.Category = *txn.ResolvedCategory
	case txn != nil && txn.RawCategory != nil && strings.TrimSpace(*txn.RawCategory) != "":
		detail.Category = *txn.RawCategory
	default:
		detail.Category = parsedCategory
	}

	switch {
	case line.PaymentMethod != nil && strings.TrimSpace(*line.PaymentMethod) != "":
		detail.PaymentMethod = *line.PaymentMethod
	case txn != nil && txn.PaymentMethod != nil && strings.TrimSpace(*txn.PaymentMethod) != "":
		detail.PaymentMethod = *txn.PaymentMethod
	default:
		detail.PaymentMethod = parsedMethod
	}

	switch {
	case line.ExternalRef != nil && strings.TrimSpace(*line.ExternalRef) != "":
		detail.ExternalRef = *line.ExternalRef
	case txn != nil && txn.ExternalRef != nil && strings.TrimSpace(*txn.ExternalRef) != "":
		detail.ExternalRef = *txn.ExternalRef
	default:
		detail.ExternalRef = parsedRef
	}

	switch {
	case line.GrossCents != nil:
		gross := *line.GrossCents
		detail.GrossCents = &gross
	case txn != nil:
		gross := txn.GrossCents
		detail.GrossCents = &gross
	}

	return detail
}

func parseLineDescription(description string) (client, category, method, occurredOn, ref string) {
	parts := strings.Split(description, " · ")
	if len(parts) == 0 {
		return "", "", "", "", ""
	}
	if idx := strings.Index(parts[0], " — "); idx >= 0 {
		client = strings.TrimSpace(parts[0][:idx])
		category = strings.TrimSpace(parts[0][idx+len(" — "):])
	} else {
		client = strings.TrimSpace(parts[0])
	}
	for _, part := range parts[1:] {
		part = strings.TrimSpace(part)
		switch {
		case isISODate(part):
			occurredOn = part
		case strings.HasPrefix(part, "Ref "):
			ref = strings.TrimSpace(strings.TrimPrefix(part, "Ref "))
		case method == "":
			method = part
		}
	}
	return client, category, method, occurredOn, ref
}

func isISODate(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	for i, r := range s {
		if i == 4 || i == 7 {
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

var monthNamesES = [...]string{
	"", "enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre",
}

// PeriodLabelES renders a YYYY-MM period as "octubre de 2026".
func PeriodLabelES(yearMonth string) string {
	parts := strings.Split(yearMonth, "-")
	if len(parts) != 2 {
		return yearMonth
	}
	var month int
	if _, err := fmt.Sscanf(parts[1], "%d", &month); err != nil || month < 1 || month > 12 {
		return yearMonth
	}
	return monthNamesES[month] + " de " + parts[0]
}

// IvaModeLabel is the Spanish label for an IVA mode.
func IvaModeLabel(mode models.IvaMode) string {
	switch mode {
	case models.IvaIncluded:
		return "IVA incluido"
	case models.IvaExcluded:
		return "IVA excluido"
	default:
		return "Sin IVA"
	}
}

// IvaModeNote explains how the mode treated money bases.
func IvaModeNote(mode models.IvaMode) string {
	switch mode {
	case models.IvaIncluded:
		return "Las tasas incluyen IVA: la base de cálculo es el monto bruto."
	case models.IvaExcluded:
		return "Base neta de IVA: cada monto bruto se dividió por (1 + alícuota de IVA) antes de aplicar la tasa."
	default:
		return "Este plan no aplica IVA: la base de cálculo es el monto bruto."
	}
}

// CompanyRow is one rep's frozen totals in a period.
type CompanyRow struct {
	StatementID      int64  `json:"statement_id"`
	RepID            int64  `json:"rep_id"`
	RepName          string `json:"rep_name"`
	RepCode          string `json:"rep_code"`
	GrossVolumeCents int64  `json:"gross_volume_cents"`
	CommissionCents  int64  `json:"commission_cents"`
	AdjustmentsCents int64  `json:"adjustments_cents"`
	NetPayoutCents   int64  `json:"net_payout_cents"`
	HasPDF           bool   `json:"has_pdf"`
}

// CompanySection groups company rows sharing one IVA mode. Subtotals
// only ever sum rows within the same mode, so gross-of-IVA and
// net-of-IVA figures are never silently added together.
type CompanySection struct {
	IvaMode          models.IvaMode `json:"iva_mode"`
	Label            string         `json:"label"`
	Note             string         `json:"note"`
	Rows             []CompanyRow   `json:"rows"`
	GrossVolumeCents int64          `json:"gross_volume_cents"`
	CommissionCents  int64          `json:"commission_cents"`
	AdjustmentsCents int64          `json:"adjustments_cents"`
	NetPayoutCents   int64          `json:"net_payout_cents"`
	RepCount         int            `json:"rep_count"`
}

// BuildCompanySections groups rows by IVA mode in a fixed display order
// (included, excluded, none), skipping empty modes.
func BuildCompanySections(rows []CompanyRowWithMode) []CompanySection {
	order := []models.IvaMode{models.IvaIncluded, models.IvaExcluded, models.IvaNone}
	sections := make([]CompanySection, 0, len(order))
	for _, mode := range order {
		section := CompanySection{
			IvaMode: mode,
			Label:   IvaModeLabel(mode),
			Note:    IvaModeNote(mode),
			Rows:    []CompanyRow{},
		}
		for _, row := range rows {
			if row.IvaMode != mode {
				continue
			}
			section.Rows = append(section.Rows, row.CompanyRow)
			section.GrossVolumeCents += row.GrossVolumeCents
			section.CommissionCents += row.CommissionCents
			section.AdjustmentsCents += row.AdjustmentsCents
			section.NetPayoutCents += row.NetPayoutCents
		}
		section.RepCount = len(section.Rows)
		if section.RepCount > 0 {
			sections = append(sections, section)
		}
	}
	return sections
}

// CompanyRowWithMode carries a row's IVA mode alongside its totals.
type CompanyRowWithMode struct {
	CompanyRow
	IvaMode models.IvaMode
}

// LoadCompanySections loads every statement of a period and groups the
// rows by IVA mode with per-mode subtotals.
func LoadCompanySections(ctx context.Context, workspace models.Workspace, period models.Period) ([]CompanySection, error) {
	statements, err := model.Query[models.Statement]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("period_id", period.ID).
		OrderBy("rep_id").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	reps, err := model.Query[models.Rep]().
		WhereEq("workspace_id", workspace.ID).
		Get(ctx)
	if err != nil {
		return nil, err
	}
	repByID := make(map[int64]models.Rep, len(reps))
	for _, rep := range reps {
		repByID[rep.ID] = rep
	}
	rows := make([]CompanyRowWithMode, len(statements))
	for i, stmt := range statements {
		rep := repByID[stmt.RepID]
		rows[i] = CompanyRowWithMode{
			CompanyRow: CompanyRow{
				StatementID:      stmt.ID,
				RepID:            stmt.RepID,
				RepName:          rep.Name,
				RepCode:          rep.Code,
				GrossVolumeCents: stmt.GrossVolumeCents,
				CommissionCents:  stmt.CommissionCents,
				AdjustmentsCents: stmt.AdjustmentsCents,
				NetPayoutCents:   stmt.NetPayoutCents,
				HasPDF:           stmt.PdfPath != nil && strings.TrimSpace(*stmt.PdfPath) != "",
			},
			IvaMode: stmt.IvaMode,
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].RepName != rows[j].RepName {
			return rows[i].RepName < rows[j].RepName
		}
		return rows[i].RepID < rows[j].RepID
	})
	return BuildCompanySections(rows), nil
}
