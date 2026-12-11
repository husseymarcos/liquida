package actions

import (
	"context"
	"sort"
	"strings"
	"time"

	"go.laravel.com/model"

	"app/internal/commission"
	"app/models"
)

// PortalStatement is one statement snapshot shaped for the public rep
// portal: frozen totals, the per-category/method breakdown, and the
// frozen manual adjustments. It carries no workspace settings and no
// other rep's data; download URLs are added by the portal handler,
// which owns the token.
type PortalStatement struct {
	StatementID      int64                `json:"statement_id"`
	YearMonth        string               `json:"year_month"`
	PeriodLabel      string               `json:"period_label"`
	PeriodStatus     string               `json:"period_status"`
	GrossVolumeCents int64                `json:"gross_volume_cents"`
	CommissionCents  int64                `json:"commission_cents"`
	AdjustmentsCents int64                `json:"adjustments_cents"`
	NetPayoutCents   int64                `json:"net_payout_cents"`
	IvaMode          models.IvaMode       `json:"iva_mode"`
	IvaLabel         string               `json:"iva_label"`
	Groups           []SummaryGroup       `json:"groups"`
	Adjustments      []SnapshotAdjustment `json:"adjustments"`
	HasPDF           bool                 `json:"has_pdf"`
}

// PortalHistoryItem is one older closed statement for the portal
// history list.
type PortalHistoryItem struct {
	StatementID    int64  `json:"statement_id"`
	YearMonth      string `json:"year_month"`
	PeriodLabel    string `json:"period_label"`
	NetPayoutCents int64  `json:"net_payout_cents"`
}

// PortalPacing compares the in-progress period through its latest
// transaction day against the same day-of-month in the previous
// statement's period, with month-end projections. Change rates are
// basis points; nil means the previous total was zero.
type PortalPacing struct {
	CurrentYearMonth         string  `json:"current_year_month"`
	PreviousYearMonth        *string `json:"previous_year_month"`
	ThroughDay               int     `json:"through_day"`
	DaysInMonth              int     `json:"days_in_month"`
	CurrentGrossCents        int64   `json:"current_gross_cents"`
	PreviousGrossCents       int64   `json:"previous_gross_cents"`
	CurrentCommissionCents   int64   `json:"current_commission_cents"`
	PreviousCommissionCents  int64   `json:"previous_commission_cents"`
	ProjectedGrossCents      int64   `json:"projected_gross_cents"`
	ProjectedCommissionCents int64   `json:"projected_commission_cents"`
	GrossChangeBps           *int64  `json:"gross_change_bps"`
	CommissionChangeBps      *int64  `json:"commission_change_bps"`
}

// PortalData is everything the public portal page shows for one rep:
// the latest closed statement, the optional in-progress statement
// with its pacing, and older closed statements.
type PortalData struct {
	WorkspaceName string              `json:"workspace_name"`
	RepName       string              `json:"rep_name"`
	RepCode       string              `json:"rep_code"`
	LatestClosed  *PortalStatement    `json:"latest_closed"`
	InProgress    *PortalStatement    `json:"in_progress"`
	Pacing        *PortalPacing       `json:"pacing"`
	History       []PortalHistoryItem `json:"history"`
}

type portalDatedStatement struct {
	statement models.Statement
	period    models.Period
}

// LoadPortalData assembles the portal view for one rep from that
// rep's frozen statements only, every query scoped to the rep's
// workspace.
func LoadPortalData(ctx context.Context, rep models.Rep) (PortalData, error) {
	data := PortalData{
		RepName: rep.Name,
		RepCode: rep.Code,
		History: []PortalHistoryItem{},
	}

	workspace, err := model.Find[models.Workspace](ctx, rep.WorkspaceID)
	if err != nil {
		return PortalData{}, err
	}
	data.WorkspaceName = workspace.Name

	periods, err := model.Query[models.Period]().
		WhereEq("workspace_id", rep.WorkspaceID).
		Get(ctx)
	if err != nil {
		return PortalData{}, err
	}
	periodByID := make(map[int64]models.Period, len(periods))
	for _, period := range periods {
		periodByID[period.ID] = period
	}

	statements, err := model.Query[models.Statement]().
		WhereEq("workspace_id", rep.WorkspaceID).
		WhereEq("rep_id", rep.ID).
		Get(ctx)
	if err != nil {
		return PortalData{}, err
	}
	var dated []portalDatedStatement
	for _, stmt := range statements {
		period, ok := periodByID[stmt.PeriodID]
		if !ok {
			continue
		}
		dated = append(dated, portalDatedStatement{statement: stmt, period: period})
	}
	sort.SliceStable(dated, func(i, j int) bool {
		if dated[i].period.YearMonth != dated[j].period.YearMonth {
			return dated[i].period.YearMonth > dated[j].period.YearMonth
		}
		if dated[i].period.ID != dated[j].period.ID {
			return dated[i].period.ID > dated[j].period.ID
		}
		return dated[i].statement.ID > dated[j].statement.ID
	})

	closedIdx := -1
	for i, entry := range dated {
		if entry.period.Status == models.PeriodClosed {
			closedIdx = i
			break
		}
	}
	if closedIdx >= 0 {
		latest := toPortalStatement(dated[closedIdx].statement, dated[closedIdx].period)
		data.LatestClosed = &latest
		for _, entry := range dated[closedIdx+1:] {
			if entry.period.Status != models.PeriodClosed {
				continue
			}
			data.History = append(data.History, PortalHistoryItem{
				StatementID:    entry.statement.ID,
				YearMonth:      entry.period.YearMonth,
				PeriodLabel:    PeriodLabelES(entry.period.YearMonth),
				NetPayoutCents: entry.statement.NetPayoutCents,
			})
		}
	}

	inProgressIdx := -1
	for i, entry := range dated {
		if entry.period.Status == models.PeriodClosed {
			continue
		}
		if closedIdx >= 0 && dated[closedIdx].period.YearMonth >= entry.period.YearMonth {
			continue
		}
		inProgressIdx = i
		break
	}
	if inProgressIdx >= 0 {
		current := dated[inProgressIdx]
		portalStmt := toPortalStatement(current.statement, current.period)
		data.InProgress = &portalStmt

		var previous *portalDatedStatement
		for i := range dated {
			if dated[i].period.YearMonth < current.period.YearMonth {
				previous = &dated[i]
				break
			}
		}

		pacing, err := loadPortalPacing(ctx, rep, current, previous)
		if err != nil {
			return PortalData{}, err
		}
		data.Pacing = pacing
	}

	return data, nil
}

func toPortalStatement(stmt models.Statement, period models.Period) PortalStatement {
	groups := GroupsFromSummary(stmt.SummaryJSON)
	if groups == nil {
		groups = []SummaryGroup{}
	}
	adjustments := AdjustmentsFromSummary(stmt.SummaryJSON)
	if adjustments == nil {
		adjustments = []SnapshotAdjustment{}
	}
	hasPDF := stmt.PdfPath != nil && strings.TrimSpace(*stmt.PdfPath) != ""
	return PortalStatement{
		StatementID:      stmt.ID,
		YearMonth:        period.YearMonth,
		PeriodLabel:      PeriodLabelES(period.YearMonth),
		PeriodStatus:     string(period.Status),
		GrossVolumeCents: stmt.GrossVolumeCents,
		CommissionCents:  stmt.CommissionCents,
		AdjustmentsCents: stmt.AdjustmentsCents,
		NetPayoutCents:   stmt.NetPayoutCents,
		IvaMode:          stmt.IvaMode,
		IvaLabel:         IvaModeLabel(stmt.IvaMode),
		Groups:           groups,
		Adjustments:      adjustments,
		HasPDF:           hasPDF,
	}
}

// loadPortalPacing runs the pure commission pacing engine over the
// frozen lines of the in-progress and previous statements. The
// through-day is the latest transaction day present in the current
// period, so day 1..N of each period compares apples to apples.
func loadPortalPacing(ctx context.Context, rep models.Rep, current portalDatedStatement, previous *portalDatedStatement) (*PortalPacing, error) {
	currentLines, throughDay, err := portalLines(ctx, rep, current.statement)
	if err != nil {
		return nil, err
	}
	if throughDay == 0 {
		return nil, nil
	}

	var previousLines []commission.Line
	var previousYearMonth *string
	if previous != nil {
		previousLines, _, err = portalLines(ctx, rep, previous.statement)
		if err != nil {
			return nil, err
		}
		ym := previous.period.YearMonth
		previousYearMonth = &ym
	}

	result, err := commission.Pace(commission.PaceInput{
		Current:          currentLines,
		Previous:         previousLines,
		CurrentYearMonth: current.period.YearMonth,
		ThroughDay:       throughDay,
	})
	if err != nil {
		return nil, err
	}

	return &PortalPacing{
		CurrentYearMonth:         current.period.YearMonth,
		PreviousYearMonth:        previousYearMonth,
		ThroughDay:               result.ThroughDay,
		DaysInMonth:              result.DaysInMonth,
		CurrentGrossCents:        result.CurrentGrossCents,
		PreviousGrossCents:       result.PreviousGrossCents,
		CurrentCommissionCents:   result.CurrentCommissionCents,
		PreviousCommissionCents:  result.PreviousCommissionCents,
		ProjectedGrossCents:      result.ProjectedGrossCents,
		ProjectedCommissionCents: result.ProjectedCommissionCents,
		GrossChangeBps:           result.GrossChangeBps,
		CommissionChangeBps:      result.CommissionChangeBps,
	}, nil
}

// portalLines converts one statement's frozen lines to engine lines,
// resolving the date and gross amount from the source transaction
// when the snapshot columns are empty. It also returns the latest
// day-of-month present.
func portalLines(ctx context.Context, rep models.Rep, stmt models.Statement) ([]commission.Line, int, error) {
	lines, err := model.Query[models.StatementLine]().
		WhereEq("workspace_id", rep.WorkspaceID).
		WhereEq("statement_id", stmt.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, 0, err
	}

	txnByID := map[int64]models.Transaction{}
	var txnIDs []int64
	for _, line := range lines {
		if line.TransactionID != nil {
			txnIDs = append(txnIDs, *line.TransactionID)
		}
	}
	if len(txnIDs) > 0 {
		txns, err := model.Query[models.Transaction]().
			WhereEq("workspace_id", rep.WorkspaceID).
			WhereIn("id", txnIDs).
			Get(ctx)
		if err != nil {
			return nil, 0, err
		}
		for _, txn := range txns {
			txnByID[txn.ID] = txn
		}
	}

	engineLines := make([]commission.Line, 0, len(lines))
	throughDay := 0
	for _, line := range lines {
		var occurred int
		var occurredOn = line.OccurredOn
		if occurredOn != nil {
			occurred = occurredOn.Day
		} else if line.TransactionID != nil {
			if txn, ok := txnByID[*line.TransactionID]; ok {
				occurred = txn.OccurredOn.Day
				d := txn.OccurredOn
				occurredOn = &d
			}
		}
		if occurredOn == nil {
			continue
		}
		gross := int64(0)
		if line.GrossCents != nil {
			gross = *line.GrossCents
		} else if line.TransactionID != nil {
			if txn, ok := txnByID[*line.TransactionID]; ok {
				gross = txn.GrossCents
			}
		}
		if occurred > throughDay {
			throughDay = occurred
		}
		engineLines = append(engineLines, commission.Line{
			OccurredOn:      occurredOn.In(time.UTC),
			GrossCents:      gross,
			CommissionCents: line.CommissionCents,
		})
	}
	return engineLines, throughDay, nil
}
