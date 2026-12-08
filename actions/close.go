package actions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/commission"
	"app/models"
)

func locUTC() *time.Location { return time.UTC }

func marshalJSON(v any) ([]byte, error) { return json.Marshal(v) }

func unmarshalJSON(data []byte, v any) error { return json.Unmarshal(data, v) }

// ComputeGuardrails builds the live pre-close report for a period from
// its transactions, category rules, plans and persisted statements.
func ComputeGuardrails(ctx context.Context, period models.Period) (Guardrails, error) {
	report := Guardrails{
		MissingPlanRepIDs: []int64{},
		Warnings:          []GuardrailWarning{},
		Unclassified:      []UnclassifiedSubject{},
	}

	categorizer, err := loadCategorizer(ctx, period.WorkspaceID)
	if err != nil {
		return report, err
	}
	txns, err := model.Query[models.Transaction]().
		WhereEq("workspace_id", period.WorkspaceID).
		WhereEq("period_id", period.ID).
		OrderBy("occurred_on").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return report, err
	}
	adjs, err := model.Query[models.Adjustment]().
		WhereEq("workspace_id", period.WorkspaceID).
		WhereEq("period_id", period.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return report, err
	}

	_, inbox, warnings, primaryMax, secondaryMax, hasPrimary, hasSecondary, unassigned :=
		analyzeTransactions(txns, categorizer)
	report.Unclassified = inbox
	report.PrimaryMaxDate = primaryMax
	report.SecondaryMaxDate = secondaryMax
	report.HasPrimary = hasPrimary
	report.HasSecondary = hasSecondary
	report.UnassignedCount = unassigned
	uncCount := 0
	for _, item := range inbox {
		uncCount += item.TransactionCount
	}
	report.UnclassifiedCount = uncCount

	enginePlans, _, err := loadEnginePlans(ctx, period.WorkspaceID)
	if err != nil {
		return report, err
	}
	for _, repID := range activeRepIDs(txns, adjs) {
		if _, err := commission.ResolvePlan(enginePlans, period.YearMonth, fmt.Sprint(repID)); errors.Is(err, commission.ErrNoActivePlan) {
			report.MissingPlanRepIDs = append(report.MissingPlanRepIDs, repID)
		} else if err != nil {
			return report, err
		}
	}

	// Merge warnings in display order: unclassified, missing plan,
	// unassigned, then coverage (already ordered by analyzeTransactions
	// after its own unclassified entry).
	ordered := []GuardrailWarning{}
	coverage := []GuardrailWarning{}
	for _, w := range warnings {
		if w.Code == string(commission.WarningUnclassifiedItems) {
			ordered = append(ordered, w)
		} else {
			coverage = append(coverage, w)
		}
	}
	if len(report.MissingPlanRepIDs) > 0 {
		ordered = append(ordered, GuardrailWarning{
			Code:    "missing_plan",
			Message: "Hay vendedores con movimientos sin un plan de comisión vigente para este mes.",
			Count:   len(report.MissingPlanRepIDs),
		})
	}
	if unassigned > 0 {
		ordered = append(ordered, GuardrailWarning{
			Code:    "unassigned_transactions",
			Message: fmt.Sprintf("%d movimiento(s) no tienen vendedor asignado y no entran en ninguna liquidación.", unassigned),
			Count:   unassigned,
		})
	}
	ordered = append(ordered, coverage...)
	report.Warnings = ordered

	statements, err := model.Query[models.Statement]().
		WhereEq("workspace_id", period.WorkspaceID).
		WhereEq("period_id", period.ID).
		OrderBy("rep_id").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return report, err
	}
	report.HasStatements = len(statements) > 0
	if len(statements) == 0 {
		if len(activeRepIDs(txns, adjs)) > 0 {
			report.Stale = true
		}
		return report, nil
	}

	stmtIDs := make([]int64, len(statements))
	adjByRep := map[int64]int64{}
	for _, adj := range adjs {
		adjByRep[adj.RepID] += adj.AmountCents
	}
	txnCountByRep := map[int64]int{}
	txnGrossByRep := map[int64]int64{}
	for _, txn := range txns {
		if txn.RepID != nil {
			txnCountByRep[*txn.RepID]++
			txnGrossByRep[*txn.RepID] += txn.GrossCents
		}
	}
	repHasStatement := map[int64]bool{}
	for i, stmt := range statements {
		stmtIDs[i] = stmt.ID
		repHasStatement[stmt.RepID] = true
	}
	lines, err := model.Query[models.StatementLine]().
		WhereEq("workspace_id", period.WorkspaceID).
		WhereIn("statement_id", stmtIDs).
		Get(ctx)
	if err != nil {
		return report, err
	}
	linesByStatement := map[int64][]models.StatementLine{}
	for _, line := range lines {
		linesByStatement[line.StatementID] = append(linesByStatement[line.StatementID], line)
	}

	balanced := true
	for _, stmt := range statements {
		var lineSum int64
		for _, line := range linesByStatement[stmt.ID] {
			lineSum += line.CommissionCents
		}
		var groupSum int64
		for _, g := range parseSummary(stmt.SummaryJSON).Groups {
			groupSum += g.CommissionCents
		}
		report.LineTotalCents += lineSum
		report.GroupTotalCents += groupSum
		report.CommissionTotalCents += stmt.CommissionCents
		report.AdjustmentsTotalCents += stmt.AdjustmentsCents
		report.NetPayoutTotalCents += stmt.NetPayoutCents

		if lineSum != groupSum || groupSum != stmt.CommissionCents ||
			stmt.NetPayoutCents != stmt.CommissionCents+stmt.AdjustmentsCents {
			balanced = false
		}
		if adjByRep[stmt.RepID] != stmt.AdjustmentsCents {
			report.Stale = true
		}
		if txnCountByRep[stmt.RepID] != len(linesByStatement[stmt.ID]) ||
			txnGrossByRep[stmt.RepID] != stmt.GrossVolumeCents {
			report.Stale = true
		}
	}
	for _, repID := range activeRepIDs(txns, adjs) {
		if !repHasStatement[repID] {
			report.Stale = true
		}
	}
	report.Balanced = balanced
	return report, nil
}

// ClosePeriod freezes a period: it verifies the hard balance invariant
// and freshness of the calculated statements, then marks every statement
// final and the period closed with the current guardrail warnings. Soft
// warnings (unclassified items, secondary coverage) never block a close.
func ClosePeriod(ctx context.Context, period models.Period) (Guardrails, error) {
	fresh, err := model.Find[models.Period](ctx, period.ID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return Guardrails{}, fmt.Errorf("period %d: %w", period.ID, err)
	case err != nil:
		return Guardrails{}, err
	}
	period = fresh
	if period.Status == models.PeriodClosed {
		report, gerr := ComputeGuardrails(ctx, period)
		if gerr != nil {
			return report, gerr
		}
		return report, ErrPeriodClosed
	}

	report, err := ComputeGuardrails(ctx, period)
	if err != nil {
		return report, err
	}

	var blockers []string
	if !report.HasStatements {
		blockers = append(blockers, "Todavía no hay liquidaciones calculadas. Calculá el período antes de cerrar.")
	} else if !report.Balanced {
		blockers = append(blockers, "Las liquidaciones no balancean al centavo (líneas, subtotales y total no coinciden).")
	}
	if report.Stale && report.HasStatements {
		blockers = append(blockers, "Hay movimientos o ajustes nuevos desde el último cálculo. Recalculá antes de cerrar.")
	}
	if len(report.MissingPlanRepIDs) > 0 {
		blockers = append(blockers, "Hay vendedores con movimientos sin un plan vigente para este mes. Creá el plan y recalculá.")
	}
	if len(blockers) > 0 {
		return report, &CloseBlockedError{
			Message: strings.Join(blockers, " "),
			Report:  report,
		}
	}

	now := date.Now(ctx)
	err = db.Transaction(ctx, func(tx context.Context) error {
		statements, err := model.Query[models.Statement]().
			WhereEq("workspace_id", period.WorkspaceID).
			WhereEq("period_id", period.ID).
			Get(tx)
		if err != nil {
			return err
		}
		for i := range statements {
			stmt := statements[i]
			if err := model.Update(tx, &stmt, db.Values{"status": models.StatementFinal}); err != nil {
				return err
			}
		}
		return model.Update(tx, &period, db.Values{
			"status":        models.PeriodClosed,
			"closed_at":     &now,
			"warnings_json": warningsForJSON(report.Warnings),
		})
	})
	return report, err
}
