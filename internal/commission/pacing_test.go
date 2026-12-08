package commission

import (
	"errors"
	"testing"
	"time"
)

func paceLine(month, d int, gross, commission int64) Line {
	return Line{
		OccurredOn:      time.Date(2025, time.Month(month), d, 12, 0, 0, 0, time.UTC),
		GrossCents:      gross,
		CommissionCents: commission,
	}
}

func TestPaceComparesThroughDayAndProjectsMonthEnd(t *testing.T) {
	current := []Line{
		paceLine(2, 5, 60000, 3000),
		paceLine(2, 10, 50000, 2500),
		paceLine(2, 20, 99999, 9999), // after the cutoff: excluded
	}
	previous := []Line{
		paceLine(1, 5, 50000, 2500),
		paceLine(1, 10, 50000, 2500),
		paceLine(1, 31, 77777, 7777), // after the cutoff: excluded
	}
	result, err := Pace(PaceInput{
		Current: current, Previous: previous,
		CurrentYearMonth: "2025-02", ThroughDay: 14,
	})
	if err != nil {
		t.Fatalf("Pace: %v", err)
	}
	// February 2025 has 28 days, so the projection doubles day-1..14.
	if result.DaysInMonth != 28 {
		t.Errorf("days in month = %d, want 28", result.DaysInMonth)
	}
	if result.CurrentGrossCents != 110000 || result.PreviousGrossCents != 100000 {
		t.Errorf("gross current/previous = %d/%d, want 110000/100000", result.CurrentGrossCents, result.PreviousGrossCents)
	}
	if result.CurrentCommissionCents != 5500 || result.PreviousCommissionCents != 5000 {
		t.Errorf("commission current/previous = %d/%d, want 5500/5000", result.CurrentCommissionCents, result.PreviousCommissionCents)
	}
	if result.ProjectedGrossCents != 220000 || result.ProjectedCommissionCents != 11000 {
		t.Errorf("projected gross/commission = %d/%d, want 220000/11000", result.ProjectedGrossCents, result.ProjectedCommissionCents)
	}
	if result.GrossChangeBps == nil || *result.GrossChangeBps != 1000 {
		t.Errorf("gross change bps = %v, want 1000 (+10%%)", result.GrossChangeBps)
	}
	if result.CommissionChangeBps == nil || *result.CommissionChangeBps != 1000 {
		t.Errorf("commission change bps = %v, want 1000", result.CommissionChangeBps)
	}
}

func TestPaceEdgeCases(t *testing.T) {
	t.Run("projection rounds to nearest cent", func(t *testing.T) {
		result, err := Pace(PaceInput{
			Current:          []Line{paceLine(1, 10, 10001, 501)},
			CurrentYearMonth: "2025-01", ThroughDay: 10,
		})
		if err != nil {
			t.Fatalf("Pace: %v", err)
		}
		// 10001 * 31 / 10 = 31003.1 -> 31003; 501 * 31 / 10 = 1553.1 -> 1553.
		if result.ProjectedGrossCents != 31003 || result.ProjectedCommissionCents != 1553 {
			t.Errorf("projected = %d/%d, want 31003/1553", result.ProjectedGrossCents, result.ProjectedCommissionCents)
		}
	})

	t.Run("no previous period means no change rate", func(t *testing.T) {
		result, err := Pace(PaceInput{
			Current:          []Line{paceLine(3, 2, 5000, 250)},
			CurrentYearMonth: "2025-03", ThroughDay: 31,
		})
		if err != nil {
			t.Fatalf("Pace: %v", err)
		}
		if result.GrossChangeBps != nil || result.CommissionChangeBps != nil {
			t.Errorf("change bps = %v/%v, want nil/nil", result.GrossChangeBps, result.CommissionChangeBps)
		}
		// Through the last day of the month, projection is the actual.
		if result.ProjectedGrossCents != 5000 || result.ProjectedCommissionCents != 250 {
			t.Errorf("projected = %d/%d, want 5000/250", result.ProjectedGrossCents, result.ProjectedCommissionCents)
		}
	})
}

func TestPaceInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input PaceInput
	}{
		{"through day zero", PaceInput{CurrentYearMonth: "2025-02", ThroughDay: 0}},
		{"through day past february", PaceInput{CurrentYearMonth: "2025-02", ThroughDay: 29}},
		{"negative through day", PaceInput{CurrentYearMonth: "2025-02", ThroughDay: -1}},
		{"invalid month", PaceInput{CurrentYearMonth: "2025-13", ThroughDay: 10}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Pace(tt.input); !errors.Is(err, ErrInvalidPaceInput) {
				t.Errorf("err = %v, want ErrInvalidPaceInput", err)
			}
		})
	}
}
