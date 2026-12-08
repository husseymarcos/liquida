package commission

import (
	"errors"
	"fmt"
)

// ErrInvalidPaceInput reports an out-of-range pacing day or an invalid
// current period.
var ErrInvalidPaceInput = errors.New("commission: invalid pacing input")

// PaceInput carries the calculated lines of the current (in-progress)
// period and of the previous period, plus the day-of-month cutoff.
// Callers pass only each period's own lines; pacing filters them to
// day 1..ThroughDay of their respective months for an apples-to-apples
// comparison.
type PaceInput struct {
	Current          []Line
	Previous         []Line
	CurrentYearMonth string // YYYY-MM of the current period
	ThroughDay       int    // 1..days in CurrentYearMonth
}

// PaceResult compares day 1..N of the current period against day 1..N of
// the previous period and projects month-end by prorating the current
// through-N totals over the days in the current month:
//
//	projected = round(currentThrough * daysInMonth / N)
//
// Change rates are basis points; a nil change means the previous-period
// total was zero, so no meaningful rate exists.
type PaceResult struct {
	ThroughDay               int
	DaysInMonth              int
	CurrentGrossCents        int64
	PreviousGrossCents       int64
	CurrentCommissionCents   int64
	PreviousCommissionCents  int64
	ProjectedGrossCents      int64
	ProjectedCommissionCents int64
	GrossChangeBps           *int64
	CommissionChangeBps      *int64
}

// Pace computes mid-month pacing for a period in progress.
func Pace(input PaceInput) (PaceResult, error) {
	daysInMonth, err := DaysInMonth(input.CurrentYearMonth)
	if err != nil {
		return PaceResult{}, fmt.Errorf("%w: current year-month: %w", ErrInvalidPaceInput, err)
	}
	if input.ThroughDay < 1 || input.ThroughDay > daysInMonth {
		return PaceResult{}, fmt.Errorf("%w: through day %d is outside 1..%d for %s", ErrInvalidPaceInput, input.ThroughDay, daysInMonth, input.CurrentYearMonth)
	}

	result := PaceResult{ThroughDay: input.ThroughDay, DaysInMonth: daysInMonth}
	for _, line := range input.Current {
		if line.OccurredOn.Day() <= input.ThroughDay {
			result.CurrentGrossCents += line.GrossCents
			result.CurrentCommissionCents += line.CommissionCents
		}
	}
	for _, line := range input.Previous {
		if line.OccurredOn.Day() <= input.ThroughDay {
			result.PreviousGrossCents += line.GrossCents
			result.PreviousCommissionCents += line.CommissionCents
		}
	}
	result.ProjectedGrossCents = projectMonthEnd(result.CurrentGrossCents, daysInMonth, input.ThroughDay)
	result.ProjectedCommissionCents = projectMonthEnd(result.CurrentCommissionCents, daysInMonth, input.ThroughDay)
	if result.PreviousGrossCents != 0 {
		change := changeBps(result.CurrentGrossCents, result.PreviousGrossCents)
		result.GrossChangeBps = &change
	}
	if result.PreviousCommissionCents != 0 {
		change := changeBps(result.CurrentCommissionCents, result.PreviousCommissionCents)
		result.CommissionChangeBps = &change
	}
	return result, nil
}
