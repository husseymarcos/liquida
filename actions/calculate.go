package actions

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/commission"
	"app/models"
)

type periodInputs struct {
	period      models.Period
	plans       []commission.Plan
	categorizer *commission.Categorizer
	txns        []models.Transaction
	adjs        []models.Adjustment
}

func loadPeriodInputs(ctx context.Context, period models.Period) (periodInputs, error) {
	in := periodInputs{period: period}
	var err error
	if in.plans, err = loadEnginePlans(ctx, period.WorkspaceID); err != nil {
		return in, err
	}
	if in.categorizer, err = loadCategorizer(ctx, period.WorkspaceID); err != nil {
		return in, err
	}
	in.txns, err = model.Query[models.Transaction]().
		WhereEq("workspace_id", period.WorkspaceID).
		WhereEq("period_id", period.ID).
		OrderBy("occurred_on").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return in, err
	}
	in.adjs, err = model.Query[models.Adjustment]().
		WhereEq("workspace_id", period.WorkspaceID).
		WhereEq("period_id", period.ID).
		OrderBy("id").
		Get(ctx)
	return in, err
}

func (in periodInputs) repIDs() []int64 {
	seen := map[int64]bool{}
	var ids []int64
	for _, txn := range in.txns {
		if txn.RepID != nil && !seen[*txn.RepID] {
			seen[*txn.RepID] = true
			ids = append(ids, *txn.RepID)
		}
	}
	for _, adj := range in.adjs {
		if !seen[adj.RepID] {
			seen[adj.RepID] = true
			ids = append(ids, adj.RepID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (in periodInputs) missingPlanRepIDs() ([]int64, error) {
	missing := []int64{}
	for _, repID := range in.repIDs() {
		_, err := commission.ResolvePlan(in.plans, in.period.YearMonth, strconv.FormatInt(repID, 10))
		switch {
		case errors.Is(err, commission.ErrNoActivePlan):
			missing = append(missing, repID)
		case err != nil:
			return nil, fmt.Errorf("rep %d plan: %w", repID, err)
		}
	}
	return missing, nil
}

type calculatedLine struct {
	commission.Line
	source models.Transaction
}

type repCalculation struct {
	repID   int64
	planID  int64
	ivaMode models.IvaMode
	engine  commission.Statement
	lines   []calculatedLine
	adjs    []models.Adjustment
}

func transactionRef(txn models.Transaction) string {
	return "txn-" + strconv.FormatInt(txn.ID, 10)
}

func engineTransaction(txn models.Transaction, category string) commission.Transaction {
	method := ""
	if txn.PaymentMethod != nil {
		method = *txn.PaymentMethod
	}
	repID := ""
	if txn.RepID != nil {
		repID = strconv.FormatInt(*txn.RepID, 10)
	}
	return commission.Transaction{
		Ref:           transactionRef(txn),
		RepID:         repID,
		ClientName:    txn.ClientName,
		Category:      category,
		PaymentMethod: method,
		GrossCents:    txn.GrossCents,
		OccurredOn:    txn.OccurredOn.In(time.UTC),
		SourceKind:    commission.SourceKind(txn.SourceKind),
	}
}

func calculateReps(in periodInputs, categories map[int64]string) ([]repCalculation, error) {
	var results []repCalculation
	for _, repID := range in.repIDs() {
		repIDStr := strconv.FormatInt(repID, 10)
		plan, err := commission.ResolvePlan(in.plans, in.period.YearMonth, repIDStr)
		if errors.Is(err, commission.ErrNoActivePlan) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("rep %d plan: %w", repID, err)
		}
		planID, err := strconv.ParseInt(plan.ID, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("rep %d plan id: %w", repID, err)
		}

		sources := map[string]models.Transaction{}
		var engineTxns []commission.Transaction
		for _, txn := range in.txns {
			if txn.RepID == nil || *txn.RepID != repID {
				continue
			}
			sources[transactionRef(txn)] = txn
			engineTxns = append(engineTxns, engineTransaction(txn, categories[txn.ID]))
		}

		var repAdjs []models.Adjustment
		var engineAdjs []commission.Adjustment
		for _, adj := range in.adjs {
			if adj.RepID != repID {
				continue
			}
			repAdjs = append(repAdjs, adj)
			engineAdjs = append(engineAdjs, commission.Adjustment{
				RepID:       repIDStr,
				AmountCents: adj.AmountCents,
				Reason:      adj.Reason,
			})
		}

		stmt, err := commission.Calculate(commission.CalculateInput{
			Plan:         plan,
			YearMonth:    in.period.YearMonth,
			RepID:        repIDStr,
			Transactions: engineTxns,
			Adjustments:  engineAdjs,
		})
		if err != nil {
			return nil, fmt.Errorf("rep %d calculate: %w", repID, err)
		}

		lines := make([]calculatedLine, len(stmt.Lines))
		for i, line := range stmt.Lines {
			source, ok := sources[line.TransactionRef]
			if !ok {
				return nil, fmt.Errorf("rep %d: engine line %q has no source transaction", repID, line.TransactionRef)
			}
			lines[i] = calculatedLine{Line: line, source: source}
		}

		results = append(results, repCalculation{
			repID:   repID,
			planID:  planID,
			ivaMode: models.IvaMode(plan.IVAMode),
			engine:  stmt,
			lines:   lines,
			adjs:    repAdjs,
		})
	}
	return results, nil
}

func CalculatePeriod(ctx context.Context, period models.Period) error {
	return ChangeOpenPeriod(ctx, period, func(tx context.Context, period models.Period) error {
		in, err := loadPeriodInputs(tx, period)
		if err != nil {
			return err
		}
		missingPlan, err := in.missingPlanRepIDs()
		if err != nil {
			return err
		}
		analysis := analyzeTransactions(in.txns, in.categorizer, len(missingPlan))
		results, err := calculateReps(in, analysis.categories)
		if err != nil {
			return err
		}

		if _, err := model.Query[models.Statement]().
			WhereEq("workspace_id", period.WorkspaceID).
			WhereEq("period_id", period.ID).
			Delete(tx); err != nil {
			return err
		}
		if err := saveResolvedCategories(tx, in.txns, analysis.categories); err != nil {
			return err
		}
		for _, result := range results {
			if err := persistStatement(tx, period, result); err != nil {
				return err
			}
		}

		return model.Update(tx, &period, db.Values{
			"status":        models.PeriodReview,
			"warnings_json": warningsForJSON(analysis.warnings),
		})
	})
}

func saveResolvedCategories(tx context.Context, txns []models.Transaction, resolved map[int64]string) error {
	for _, txn := range txns {
		if txn.ResolvedCategory != nil && *txn.ResolvedCategory == resolved[txn.ID] {
			continue
		}
		if err := model.Update(tx, &txn, db.Values{"resolved_category": resolved[txn.ID]}); err != nil {
			return err
		}
	}
	return nil
}

func persistStatement(tx context.Context, period models.Period, result repCalculation) error {
	stmt := result.statement()
	stmt.WorkspaceID = period.WorkspaceID
	stmt.PeriodID = period.ID
	if err := model.Create(tx, &stmt); err != nil {
		return err
	}
	for _, line := range result.statementLines() {
		line.WorkspaceID = period.WorkspaceID
		line.StatementID = stmt.ID
		if err := model.Create(tx, &line); err != nil {
			return err
		}
	}
	return nil
}

func (result repCalculation) statement() models.Statement {
	groups := make([]models.SummaryGroup, len(result.engine.Groups))
	for i, g := range result.engine.Groups {
		groups[i] = models.SummaryGroup{
			Category:        g.Category,
			PaymentMethod:   g.PaymentMethod,
			LineCount:       g.LineCount,
			GrossCents:      g.GrossCents,
			BaseCents:       g.BaseCents,
			CommissionCents: g.CommissionCents,
		}
	}
	summaryAdjs := make([]models.SnapshotAdjustment, len(result.adjs))
	for i, adj := range result.adjs {
		summaryAdjs[i] = models.SnapshotAdjustment{
			AmountCents:  adj.AmountCents,
			Reason:       adj.Reason,
			AdjustmentID: adj.ID,
		}
	}

	planID := result.planID
	return models.Statement{
		RepID:            result.repID,
		PlanID:           &planID,
		GrossVolumeCents: result.engine.GrossVolumeCents,
		CommissionCents:  result.engine.CommissionCents,
		AdjustmentsCents: result.engine.AdjustmentsCents,
		NetPayoutCents:   result.engine.NetPayoutCents,
		IvaMode:          result.ivaMode,
		SummaryJSON: db.NewJSON(models.StatementSummary{
			Groups:            groups,
			BaseVolumeCents:   result.engine.BaseVolumeCents,
			LineCount:         len(result.lines),
			UnclassifiedCount: result.engine.UnclassifiedCount,
			Adjustments:       summaryAdjs,
		}),
		Status: models.StatementDraft,
	}
}

func (result repCalculation) statementLines() []models.StatementLine {
	rows := make([]models.StatementLine, len(result.lines))
	for i, line := range result.lines {
		src := line.source
		var externalRef *string
		if src.ExternalRef != nil && strings.TrimSpace(*src.ExternalRef) != "" {
			ref := strings.TrimSpace(*src.ExternalRef)
			externalRef = &ref
		}
		rows[i] = models.StatementLine{
			TransactionID:    &src.ID,
			Description:      lineDescription(src, line.Category),
			BaseCents:        line.BaseCents,
			EffectiveRateBps: line.RateBps + line.PromoBps,
			SplitBps:         line.SplitBps,
			IvaAdjusted:      result.ivaMode == models.IvaExcluded,
			CommissionCents:  line.CommissionCents,
			OccurredOn:       &src.OccurredOn,
			ClientName:       &src.ClientName,
			Category:         &line.Category,
			PaymentMethod:    &line.PaymentMethod,
			ExternalRef:      externalRef,
			GrossCents:       &line.GrossCents,
			PromoBps:         line.PromoBps,
		}
	}
	return rows
}
