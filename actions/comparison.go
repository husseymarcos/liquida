package actions

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/internal/commission"
	"app/models"
)

// previousPeriod is the one a period is compared with: the latest earlier period that has statements.
func previousPeriod(current models.Period, periods []models.Period, hasStatements func(periodID int64) (bool, error)) (*models.Period, error) {
	var latest *models.Period
	for i, period := range periods {
		if period.YearMonth >= current.YearMonth || (latest != nil && period.YearMonth <= latest.YearMonth) {
			continue
		}
		ok, err := hasStatements(period.ID)
		if err != nil {
			return nil, err
		}
		if ok {
			latest = &periods[i]
		}
	}
	return latest, nil
}

func previousStatement(current models.Period, periods []models.Period, statements []models.Statement) (*models.Period, *models.Statement) {
	byPeriod := make(map[int64]*models.Statement, len(statements))
	for i := range statements {
		byPeriod[statements[i].PeriodID] = &statements[i]
	}
	period, _ := previousPeriod(current, periods, func(periodID int64) (bool, error) {
		return byPeriod[periodID] != nil, nil
	})
	if period == nil {
		return nil, nil
	}
	return period, byPeriod[period.ID]
}

// paceSameDays compares an open period with the same days of the previous one.
// It returns nil when the period has no sales in its month yet.
func paceSameDays(yearMonth string, current []StatementLineDetail, previousYearMonth string, previous []StatementLineDetail) (*commission.PaceResult, error) {
	currentLines := linesInMonth(yearMonth, current)
	throughDay := 0
	for _, line := range currentLines {
		throughDay = max(throughDay, line.OccurredOn.Day())
	}
	if throughDay == 0 {
		return nil, nil
	}
	result, err := commission.Pace(commission.PaceInput{
		Current:          currentLines,
		Previous:         linesInMonth(previousYearMonth, previous),
		CurrentYearMonth: yearMonth,
		ThroughDay:       throughDay,
	})
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// linesInMonth leaves out sales dated in another month, which older imports could bring in.
func linesInMonth(yearMonth string, details []StatementLineDetail) []commission.Line {
	lines := make([]commission.Line, 0, len(details))
	for _, detail := range details {
		occurredOn, err := time.Parse("2006-01-02", detail.OccurredOn)
		if err != nil || !commission.InMonth(yearMonth, occurredOn) {
			continue
		}
		var gross int64
		if detail.GrossCents != nil {
			gross = *detail.GrossCents
		}
		lines = append(lines, commission.Line{
			OccurredOn:      occurredOn,
			GrossCents:      gross,
			BaseCents:       detail.Line.BaseCents,
			RateBps:         detail.Line.EffectiveRateBps,
			CommissionCents: detail.Line.CommissionCents,
		})
	}
	return lines
}

func statementDetails(ctx context.Context, statement models.Statement) ([]StatementLineDetail, error) {
	lines, err := model.Query[models.StatementLine]().
		WhereEq("workspace_id", statement.WorkspaceID).
		WhereEq("statement_id", statement.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	return frozenLineDetails(ctx, statement.WorkspaceID, lines)
}
