package commission

import (
	"errors"
	"fmt"
	"time"
)

var ErrInvalidPaceInput = errors.New("commission: invalid pacing input")

type PaceInput struct {
	Current          []Line
	Previous         []Line
	CurrentYearMonth string
	ThroughDay       int
}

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
	if change, ok := ChangeBps(result.CurrentGrossCents, result.PreviousGrossCents); ok {
		result.GrossChangeBps = &change
	}
	if change, ok := ChangeBps(result.CurrentCommissionCents, result.PreviousCommissionCents); ok {
		result.CommissionChangeBps = &change
	}
	return result, nil
}

// InMonth reports whether a sale belongs to a period's month.
func InMonth(yearMonth string, occurredOn time.Time) bool {
	return occurredOn.Format("2006-01") == yearMonth
}
