package actions

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/internal/commission"
	"app/models"
)

func emptyGuardrails() Guardrails {
	return Guardrails{
		MissingPlanRepIDs: []int64{},
		Warnings:          []GuardrailWarning{},
		Unclassified:      []UnclassifiedSubject{},
	}
}

func ComputeGuardrails(ctx context.Context, period models.Period) (Guardrails, error) {
	snap, err := loadPeriodSnapshot(ctx, period)
	if err != nil {
		return emptyGuardrails(), err
	}
	return snap.guardrails, nil
}

func computeGuardrails(in periodInputs, statements []models.Statement, linesByStatement map[int64][]models.StatementLine) (Guardrails, error) {
	report := emptyGuardrails()

	var err error
	report.MissingPlanRepIDs, err = in.missingPlanRepIDs()
	if err != nil {
		return report, err
	}
	analysis := analyzeTransactions(in.txns, in.categorizer, len(report.MissingPlanRepIDs))
	report.Unclassified = analysis.inbox
	report.UnclassifiedCount = analysis.unclassifiedCount
	report.PrimaryMaxDate = analysis.primaryMax
	report.SecondaryMaxDate = analysis.secondaryMax
	report.HasPrimary = analysis.hasPrimary
	report.HasSecondary = analysis.hasSecondary
	report.UnassignedCount = analysis.unassigned
	report.Warnings = analysis.warnings

	report.HasStatements = len(statements) > 0
	if len(statements) == 0 {
		report.Stale = len(in.repIDs()) > 0
		return report, nil
	}

	report.Balanced = true
	for _, stmt := range statements {
		stmtLines := linesByStatement[stmt.ID]
		reconciled, err := reconcileStatement(stmt, stmtLines, stmt.SummaryJSON.V.Groups)
		if err != nil {
			report.Balanced = false
		}
		report.LineTotalCents += reconciled.LineTotalCents
		report.GroupTotalCents += reconciled.GroupTotalCents
		report.CommissionTotalCents += stmt.CommissionCents
		report.AdjustmentsTotalCents += stmt.AdjustmentsCents
		report.NetPayoutTotalCents += stmt.NetPayoutCents
	}
	if in.period.Status != models.PeriodClosed {
		fresh, err := calculateReps(in, analysis.categories)
		// Inputs that can't be calculated can't back the stored statements either.
		report.Stale = err != nil || !matchesStored(fresh, statements, linesByStatement)
	}
	return report, nil
}

func reconcileStatement(stmt models.Statement, lines []models.StatementLine, groups []models.SummaryGroup) (commission.ReconciliationReport, error) {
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

func ClosePeriod(ctx context.Context, period models.Period) (Guardrails, error) {
	report := emptyGuardrails()
	err := ChangeOpenPeriod(ctx, period, func(tx context.Context, period models.Period) error {
		var err error
		if report, err = ComputeGuardrails(tx, period); err != nil {
			return err
		}
		if blockers := closeBlockers(report); len(blockers) > 0 {
			return &CloseBlockedError{Message: strings.Join(blockers, " "), Report: report}
		}

		statements, err := model.Query[models.Statement]().
			WhereEq("workspace_id", period.WorkspaceID).
			WhereEq("period_id", period.ID).
			Get(tx)
		if err != nil {
			return err
		}
		for i := range statements {
			if err := finalizeStatementDiscardingDraftArtifacts(tx, &statements[i]); err != nil {
				return err
			}
		}
		now := date.Now(tx)
		return model.Update(tx, &period, db.Values{
			"status":        models.PeriodClosed,
			"closed_at":     &now,
			"warnings_json": warningsForJSON(report.Warnings),
		})
	})
	return report, err
}

func closeBlockers(report Guardrails) []string {
	var blockers []string
	if !report.HasStatements {
		blockers = append(blockers, "Todavía no hay liquidaciones calculadas. Calculá el período antes de cerrar.")
	} else if !report.Balanced {
		blockers = append(blockers, "Las liquidaciones no balancean al centavo (líneas, subtotales y total no coinciden).")
	}
	if report.Stale && report.HasStatements {
		blockers = append(blockers, "Cambiaron movimientos, ajustes, planes o reglas desde el último cálculo. Recalculá antes de cerrar.")
	}
	if len(report.MissingPlanRepIDs) > 0 {
		blockers = append(blockers, "Hay vendedores con movimientos sin un plan vigente para este mes. Creá el plan y recalculá.")
	}
	return blockers
}

func finalizeStatementDiscardingDraftArtifacts(tx context.Context, stmt *models.Statement) error {
	return model.Update(tx, stmt, db.Values{
		"status":   models.StatementFinal,
		"pdf_path": nil,
		"csv_path": nil,
	})
}
