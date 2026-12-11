package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/commission"
	"app/models"
)

type repCalculation struct {
	repID   int64
	plan    models.CommissionPlan
	engine  commission.Statement
	repTxns []models.Transaction
	repAdjs []models.Adjustment
}

func activeRepIDs(txns []models.Transaction, adjs []models.Adjustment) []int64 {
	seen := map[int64]bool{}
	var ids []int64
	for _, txn := range txns {
		if txn.RepID != nil && !seen[*txn.RepID] {
			seen[*txn.RepID] = true
			ids = append(ids, *txn.RepID)
		}
	}
	for _, adj := range adjs {
		if !seen[adj.RepID] {
			seen[adj.RepID] = true
			ids = append(ids, adj.RepID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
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

	enginePlans, _, err := loadEnginePlans(ctx, period.WorkspaceID)
	if err != nil {
		return err
	}
	categorizer, err := loadCategorizer(ctx, period.WorkspaceID)
	if err != nil {
		return err
	}

	txns, err := model.Query[models.Transaction]().
		WhereEq("workspace_id", period.WorkspaceID).
		WhereEq("period_id", period.ID).
		OrderBy("occurred_on").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}
	adjs, err := model.Query[models.Adjustment]().
		WhereEq("workspace_id", period.WorkspaceID).
		WhereEq("period_id", period.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	resolved, _, warnings, _, _, _, _, unassigned := analyzeTransactions(txns, categorizer)

	var missingPlan []int64
	var results []repCalculation
	for _, repID := range activeRepIDs(txns, adjs) {
		repIDStr := strconv.FormatInt(repID, 10)
		plan, err := commission.ResolvePlan(enginePlans, period.YearMonth, repIDStr)
		if errors.Is(err, commission.ErrNoActivePlan) {
			missingPlan = append(missingPlan, repID)
			continue
		}
		if err != nil {
			return fmt.Errorf("rep %d plan: %w", repID, err)
		}

		var repTxns []models.Transaction
		var engineTxns []commission.Transaction
		for _, txn := range txns {
			if txn.RepID == nil || *txn.RepID != repID {
				continue
			}
			repTxns = append(repTxns, txn)
			ref := ""
			if txn.ExternalRef != nil {
				ref = strings.TrimSpace(*txn.ExternalRef)
			}
			if ref == "" {
				ref = "txn-" + strconv.FormatInt(txn.ID, 10)
			}
			method := ""
			if txn.PaymentMethod != nil {
				method = *txn.PaymentMethod
			}
			engineTxns = append(engineTxns, commission.Transaction{
				Ref:           ref,
				RepID:         repIDStr,
				ClientName:    txn.ClientName,
				Category:      resolved[txn.ID],
				PaymentMethod: method,
				GrossCents:    txn.GrossCents,
				OccurredOn:    txn.OccurredOn.In(locUTC()),
				SourceKind:    commission.SourceKind(txn.SourceKind),
			})
		}

		var repAdjs []models.Adjustment
		var engineAdjs []commission.Adjustment
		for _, adj := range adjs {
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

		planID, err := strconv.ParseInt(plan.ID, 10, 64)
		if err != nil {
			return fmt.Errorf("rep %d plan id: %w", repID, err)
		}
		planStmt, err := commission.Calculate(commission.CalculateInput{
			Plan:         plan,
			YearMonth:    period.YearMonth,
			RepID:        repIDStr,
			Transactions: engineTxns,
			Adjustments:  engineAdjs,
		})
		if err != nil {
			return fmt.Errorf("rep %d calculate: %w", repID, err)
		}

		results = append(results, repCalculation{
			repID:   repID,
			plan:    models.CommissionPlan{ID: planID, IvaMode: models.IvaMode(plan.IVAMode)},
			engine:  planStmt,
			repTxns: repTxns,
			repAdjs: repAdjs,
		})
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

		for i := range txns {
			txn := txns[i]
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
			summaryAdjs := make([]summaryAdjustment, len(result.repAdjs))
			for i, adj := range result.repAdjs {
				summaryAdjs[i] = summaryAdjustment{
					AmountCents:  adj.AmountCents,
					Reason:       adj.Reason,
					AdjustmentID: adj.ID,
				}
			}
			summary := statementSummary{
				Groups:            groups,
				BaseVolumeCents:   result.engine.BaseVolumeCents,
				LineCount:         len(result.engine.Lines),
				UnclassifiedCount: result.engine.UnclassifiedCount,
				Adjustments:       summaryAdjs,
			}
			summaryJSON, err := summaryToJSON(summary)
			if err != nil {
				return err
			}

			planID := result.plan.ID
			stmt := models.Statement{
				WorkspaceID:      period.WorkspaceID,
				PeriodID:         period.ID,
				RepID:            result.repID,
				PlanID:           &planID,
				GrossVolumeCents: result.engine.GrossVolumeCents,
				CommissionCents:  result.engine.CommissionCents,
				AdjustmentsCents: result.engine.AdjustmentsCents,
				NetPayoutCents:   result.engine.NetPayoutCents,
				IvaMode:          result.plan.IvaMode,
				SummaryJSON:      summaryJSON,
				Status:           models.StatementDraft,
			}
			if err := model.Create(tx, &stmt); err != nil {
				return err
			}

			for i, line := range result.engine.Lines {
				src := result.repTxns[i]
				txnID := src.ID
				occurredOn := src.OccurredOn
				clientName := src.ClientName
				category := line.Category
				method := line.PaymentMethod
				var externalRef *string
				if src.ExternalRef != nil && strings.TrimSpace(*src.ExternalRef) != "" {
					ref := strings.TrimSpace(*src.ExternalRef)
					externalRef = &ref
				}
				grossCents := line.GrossCents
				lineRow := models.StatementLine{
					WorkspaceID:      period.WorkspaceID,
					StatementID:      stmt.ID,
					TransactionID:    &txnID,
					Description:      lineDescription(src, line.Category),
					BaseCents:        line.BaseCents,
					EffectiveRateBps: line.RateBps + line.PromoBps,
					SplitBps:         line.SplitBps,
					IvaAdjusted:      result.plan.IvaMode == models.IvaExcluded,
					CommissionCents:  line.CommissionCents,
					OccurredOn:       &occurredOn,
					ClientName:       &clientName,
					Category:         &category,
					PaymentMethod:    &method,
					ExternalRef:      externalRef,
					GrossCents:       &grossCents,
					PromoBps:         line.PromoBps,
				}
				if err := model.Create(tx, &lineRow); err != nil {
					return err
				}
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

func summaryToJSON(summary statementSummary) (db.JSON[map[string]any], error) {
	if summary.Groups == nil {
		summary.Groups = []SummaryGroup{}
	}
	if summary.Adjustments == nil {
		summary.Adjustments = []summaryAdjustment{}
	}
	raw, err := marshalJSON(summary)
	if err != nil {
		return db.JSON[map[string]any]{}, err
	}
	var asMap map[string]any
	if err := unmarshalJSON(raw, &asMap); err != nil {
		return db.JSON[map[string]any]{}, err
	}
	return db.NewJSON(asMap), nil
}
