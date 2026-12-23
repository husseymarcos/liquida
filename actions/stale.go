package actions

import (
	"maps"
	"slices"

	"app/models"
)

// matchesStored reports whether recalculating now would produce the statements already stored.
func matchesStored(fresh []repCalculation, statements []models.Statement, linesByStatement map[int64][]models.StatementLine) bool {
	if len(fresh) != len(statements) {
		return false
	}
	stored := make(map[int64]models.Statement, len(statements))
	for _, stmt := range statements {
		stored[stmt.RepID] = stmt
	}
	for _, result := range fresh {
		stmt, ok := stored[result.repID]
		if !ok || !sameStatement(result.statement(), stmt) || !sameLines(result.statementLines(), linesByStatement[stmt.ID]) {
			return false
		}
	}
	return true
}

func sameStatement(fresh, stored models.Statement) bool {
	return fresh.GrossVolumeCents == stored.GrossVolumeCents &&
		fresh.CommissionCents == stored.CommissionCents &&
		fresh.AdjustmentsCents == stored.AdjustmentsCents &&
		fresh.NetPayoutCents == stored.NetPayoutCents &&
		fresh.IvaMode == stored.IvaMode &&
		slices.Equal(fresh.SummaryJSON.V.Groups, stored.SummaryJSON.V.Groups) &&
		slices.EqualFunc(fresh.SummaryJSON.V.Adjustments, stored.SummaryJSON.V.Adjustments, func(a, b models.SnapshotAdjustment) bool {
			return a.AmountCents == b.AmountCents && a.Reason == b.Reason
		})
}

type lineTerms struct {
	category                             string
	baseCents, commissionCents           int64
	effectiveRateBps, splitBps, promoBps int
	ivaAdjusted                          bool
}

func sameLines(fresh, stored []models.StatementLine) bool {
	return maps.Equal(termsByTransaction(fresh), termsByTransaction(stored)) && len(fresh) == len(stored)
}

func termsByTransaction(lines []models.StatementLine) map[int64]lineTerms {
	terms := make(map[int64]lineTerms, len(lines))
	for _, line := range lines {
		if line.TransactionID == nil {
			continue
		}
		category := ""
		if line.Category != nil {
			category = *line.Category
		}
		terms[*line.TransactionID] = lineTerms{
			category:         category,
			baseCents:        line.BaseCents,
			commissionCents:  line.CommissionCents,
			effectiveRateBps: line.EffectiveRateBps,
			splitBps:         line.SplitBps,
			promoBps:         line.PromoBps,
			ivaAdjusted:      line.IvaAdjusted,
		}
	}
	return terms
}
