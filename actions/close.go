package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/commission"
	"app/models"
)

// ComputeGuardrails builds the live pre-close report for a period from
// its transactions, category rules, plans and persisted statements.
func ComputeGuardrails(ctx context.Context, period models.Period) (Guardrails, error) {
	report := Guardrails{
		MissingPlanRepIDs: []int64{},
		Warnings:          []GuardrailWarning{},
		Unclassified:      []UnclassifiedSubject{},
	}

	in, err := loadPeriodInputs(ctx, period)
	if err != nil {
		return report, err
	}
	analysis := analyzeTransactions(in.txns, in.categorizer)
	report.Unclassified = analysis.inbox
	report.UnclassifiedCount = analysis.unclassifiedCount
	report.PrimaryMaxDate = analysis.primaryMax
	report.SecondaryMaxDate = analysis.secondaryMax
	report.HasPrimary = analysis.hasPrimary
	report.HasSecondary = analysis.hasSecondary
	report.UnassignedCount = analysis.unassigned

	report.MissingPlanRepIDs, err = in.missingPlanRepIDs()
	if err != nil {
		return report, err
	}
	report.Warnings = periodWarnings(analysis, len(report.MissingPlanRepIDs))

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
		report.Stale = len(in.repIDs()) > 0
		return report, nil
	}

	stmtIDs := make([]int64, len(statements))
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

	adjByRep := map[int64]int64{}
	for _, adj := range in.adjs {
		adjByRep[adj.RepID] += adj.AmountCents
	}
	txnCountByRep := map[int64]int{}
	txnGrossByRep := map[int64]int64{}
	for _, txn := range in.txns {
		if txn.RepID != nil {
			txnCountByRep[*txn.RepID]++
			txnGrossByRep[*txn.RepID] += txn.GrossCents
		}
	}

	report.Balanced = true
	for _, stmt := range statements {
		stmtLines := linesByStatement[stmt.ID]
		reconciled, err := reconcileStatement(stmt, stmtLines, parseSummary(stmt.SummaryJSON).Groups)
		if err != nil {
			report.Balanced = false
		}
		report.LineTotalCents += reconciled.LineTotalCents
		report.GroupTotalCents += reconciled.GroupTotalCents
		report.CommissionTotalCents += stmt.CommissionCents
		report.AdjustmentsTotalCents += stmt.AdjustmentsCents
		report.NetPayoutTotalCents += stmt.NetPayoutCents

		if adjByRep[stmt.RepID] != stmt.AdjustmentsCents ||
			txnCountByRep[stmt.RepID] != len(stmtLines) ||
			txnGrossByRep[stmt.RepID] != stmt.GrossVolumeCents {
			report.Stale = true
		}
	}
	for _, repID := range in.repIDs() {
		if !repHasStatement[repID] {
			report.Stale = true
		}
	}
	return report, nil
}

// reconcileStatement applies the engine's balance invariant to one
// persisted statement: line commissions == group subtotals == statement
// commission, and net payout == commission + adjustments, to the cent.
func reconcileStatement(stmt models.Statement, lines []models.StatementLine, groups []SummaryGroup) (commission.ReconciliationReport, error) {
	input := commission.ReconcileInput{
		Lines:            make([]commission.Line, len(lines)),
		Groups:           make([]commission.GroupSubtotal, len(groups)),
		CommissionCents:  stmt.CommissionCents,
		AdjustmentsCents: stmt.AdjustmentsCents,
		NetPayoutCents:   stmt.NetPayoutCents,
	}
	for i, line := range lines {
		input.Lines[i] = commission.Line{CommissionCents: line.CommissionCents}
	}
	for i, group := range groups {
		input.Groups[i] = commission.GroupSubtotal{CommissionCents: group.CommissionCents}
	}
	return commission.Reconcile(input)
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
