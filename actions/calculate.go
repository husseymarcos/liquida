package actions

import (
	"context"
	"database/sql"
	"encoding/json"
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

// periodInputs is everything a period's calculation and guardrails read:
// the workspace's effective-dated plans and category rules, and the
// period's transactions and manual adjustments.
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

// repIDs lists, in ascending order, every rep with a transaction or an
// adjustment in the period: each one is owed a statement.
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

// missingPlanRepIDs lists the reps owed a statement that have no plan in
// effect for the period.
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

// calculatedLine pairs an engine line with the transaction it came from.
type calculatedLine struct {
	commission.Line
	source models.Transaction
}

// repCalculation is one rep's calculated statement, ready to persist.
type repCalculation struct {
	repID   int64
	planID  int64
	ivaMode models.IvaMode
	engine  commission.Statement
	lines   []calculatedLine
	adjs    []models.Adjustment
}

// transactionRef identifies a transaction to the engine. It is unique
// per transaction, unlike the external reference, so each engine line
// maps back to exactly one source row.
func transactionRef(txn models.Transaction) string {
	return "txn-" + strconv.FormatInt(txn.ID, 10)
}

func engineTransaction(txn models.Transaction, category string) commission.Transaction {
	method := ""
	if txn.PaymentMethod != nil {
		method = *txn.PaymentMethod
	}
	return commission.Transaction{
		Ref:           transactionRef(txn),
		RepID:         strconv.FormatInt(*txn.RepID, 10),
		ClientName:    txn.ClientName,
		Category:      category,
		PaymentMethod: method,
		GrossCents:    txn.GrossCents,
		OccurredOn:    txn.OccurredOn.In(time.UTC),
		SourceKind:    commission.SourceKind(txn.SourceKind),
	}
}

// calculateReps runs the engine once per rep that has a plan in effect.
// categories maps each transaction ID to its resolved category.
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

// CalculatePeriod recalculates every draft statement for a period from
// its transactions, category rules, effective-dated plans and manual
// adjustments. It moves a draft period to review and persists the live
// guardrail warnings. Closed periods are never recalculated.
func CalculatePeriod(ctx context.Context, period models.Period) error {
	fresh, err := model.Find[models.Period](ctx, period.ID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("period %d: %w", period.ID, err)
	case err != nil:
		return err
	}
	period = fresh
	if period.Status == models.PeriodClosed {
		return ErrPeriodClosed
	}

	in, err := loadPeriodInputs(ctx, period)
	if err != nil {
		return err
	}
	resolved, _, warnings, _, _, _, _, unassigned := analyzeTransactions(in.txns, in.categorizer)
	results, err := calculateReps(in, resolved)
	if err != nil {
		return err
	}
	missingPlan, err := in.missingPlanRepIDs()
	if err != nil {
		return err
	}

	if len(missingPlan) > 0 {
		// Insert after any unclassified warning, mirroring guardrail order.
		w := GuardrailWarning{
			Code:    "missing_plan",
			Message: "Hay vendedores con movimientos sin un plan de comisión vigente para este mes.",
			Count:   len(missingPlan),
		}
		insertAt := 0
		if len(warnings) > 0 && warnings[0].Code == string(commission.WarningUnclassifiedItems) {
			insertAt = 1
		}
		warnings = append(warnings, GuardrailWarning{})
		copy(warnings[insertAt+1:], warnings[insertAt:])
		warnings[insertAt] = w
	}
	if unassigned > 0 {
		warnings = append(warnings, GuardrailWarning{
			Code:    "unassigned_transactions",
			Message: fmt.Sprintf("%d movimiento(s) no tienen vendedor asignado y no entran en ninguna liquidación.", unassigned),
			Count:   unassigned,
		})
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		if _, err := model.Query[models.Statement]().
			WhereEq("workspace_id", period.WorkspaceID).
			WhereEq("period_id", period.ID).
			Delete(tx); err != nil {
			return err
		}

		for i := range in.txns {
			txn := in.txns[i]
			current := ""
			if txn.ResolvedCategory != nil {
				current = *txn.ResolvedCategory
			}
			if current == resolved[txn.ID] {
				continue
			}
			if err := model.Update(tx, &txn, db.Values{"resolved_category": resolved[txn.ID]}); err != nil {
				return err
			}
		}

		for _, result := range results {
			if err := persistStatement(tx, period, result); err != nil {
				return err
			}
		}

		status := period.Status
		if status == models.PeriodDraft {
			status = models.PeriodReview
		}
		return model.Update(tx, &period, db.Values{
			"status":        status,
			"warnings_json": warningsForJSON(warnings),
		})
	})
}

// persistStatement writes one rep's calculation as a draft statement
// whose lines snapshot every source field, so later edits to the
// transaction rows never change what the statement shows.
func persistStatement(tx context.Context, period models.Period, result repCalculation) error {
	groups := make([]SummaryGroup, len(result.engine.Groups))
	for i, g := range result.engine.Groups {
		groups[i] = SummaryGroup{
			Category:        g.Category,
			PaymentMethod:   g.PaymentMethod,
			LineCount:       g.LineCount,
			GrossCents:      g.GrossCents,
			BaseCents:       g.BaseCents,
			CommissionCents: g.CommissionCents,
		}
	}
	summaryAdjs := make([]summaryAdjustment, len(result.adjs))
	for i, adj := range result.adjs {
		summaryAdjs[i] = summaryAdjustment{
			AmountCents:  adj.AmountCents,
			Reason:       adj.Reason,
			AdjustmentID: adj.ID,
		}
	}
	summaryJSON, err := summaryToJSON(statementSummary{
		Groups:            groups,
		BaseVolumeCents:   result.engine.BaseVolumeCents,
		LineCount:         len(result.lines),
		UnclassifiedCount: result.engine.UnclassifiedCount,
		Adjustments:       summaryAdjs,
	})
	if err != nil {
		return err
	}

	planID := result.planID
	stmt := models.Statement{
		WorkspaceID:      period.WorkspaceID,
		PeriodID:         period.ID,
		RepID:            result.repID,
		PlanID:           &planID,
		GrossVolumeCents: result.engine.GrossVolumeCents,
		CommissionCents:  result.engine.CommissionCents,
		AdjustmentsCents: result.engine.AdjustmentsCents,
		NetPayoutCents:   result.engine.NetPayoutCents,
		IvaMode:          result.ivaMode,
		SummaryJSON:      summaryJSON,
		Status:           models.StatementDraft,
	}
	if err := model.Create(tx, &stmt); err != nil {
		return err
	}

	for _, line := range result.lines {
		src := line.source
		txnID := src.ID
		occurredOn := src.OccurredOn
		clientName := src.ClientName
		category := line.Category
		method := line.PaymentMethod
		grossCents := line.GrossCents
		var externalRef *string
		if src.ExternalRef != nil && strings.TrimSpace(*src.ExternalRef) != "" {
			ref := strings.TrimSpace(*src.ExternalRef)
			externalRef = &ref
		}
		row := models.StatementLine{
			WorkspaceID:      period.WorkspaceID,
			StatementID:      stmt.ID,
			TransactionID:    &txnID,
			Description:      lineDescription(src, line.Category),
			BaseCents:        line.BaseCents,
			EffectiveRateBps: line.RateBps + line.PromoBps,
			SplitBps:         line.SplitBps,
			IvaAdjusted:      result.ivaMode == models.IvaExcluded,
			CommissionCents:  line.CommissionCents,
			OccurredOn:       &occurredOn,
			ClientName:       &clientName,
			Category:         &category,
			PaymentMethod:    &method,
			ExternalRef:      externalRef,
			GrossCents:       &grossCents,
			PromoBps:         line.PromoBps,
		}
		if err := model.Create(tx, &row); err != nil {
			return err
		}
	}
	return nil
}

func summaryToJSON(summary statementSummary) (db.JSON[map[string]any], error) {
	if summary.Groups == nil {
		summary.Groups = []SummaryGroup{}
	}
	if summary.Adjustments == nil {
		summary.Adjustments = []summaryAdjustment{}
	}
	raw, err := json.Marshal(summary)
	if err != nil {
		return db.JSON[map[string]any]{}, err
	}
	var asMap map[string]any
	if err := json.Unmarshal(raw, &asMap); err != nil {
		return db.JSON[map[string]any]{}, err
	}
	return db.NewJSON(asMap), nil
}
