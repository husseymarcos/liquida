package commission

import (
	"errors"
	"testing"
)

func TestResolvePlan(t *testing.T) {
	plans := []Plan{
		{ID: "default-jan", ValidFrom: "2025-01", IVAMode: IVANone},
		{ID: "default-nov", ValidFrom: "2025-11", IVAMode: IVANone},
		{ID: "rep1-jun", RepID: "rep-1", ValidFrom: "2025-06", IVAMode: IVANone},
		{ID: "rep1-sep", RepID: "rep-1", ValidFrom: "2025-09", IVAMode: IVANone},
	}
	tests := []struct {
		name      string
		yearMonth string
		repID     string
		wantID    string
		wantErr   error
	}{
		{"default before november plan", "2025-10", "", "default-jan", nil},
		{"default switches in november", "2025-11", "", "default-nov", nil},
		{"rep latest active plan", "2025-10", "rep-1", "rep1-sep", nil},
		{"rep earlier plan", "2025-07", "rep-1", "rep1-jun", nil},
		{"rep falls back to default before own plan starts", "2025-05", "rep-1", "default-jan", nil},
		{"rep plan overrides newer default plan", "2025-12", "rep-1", "rep1-sep", nil},
		{"unknown rep uses default", "2025-12", "rep-9", "default-nov", nil},
		{"nothing active yet", "2024-12", "", "", ErrNoActivePlan},
		{"invalid period", "2025-13", "", "", ErrInvalidYearMonth},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan, err := ResolvePlan(plans, tt.yearMonth, tt.repID)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("err = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ResolvePlan: %v", err)
			}
			if plan.ID != tt.wantID {
				t.Errorf("plan = %q, want %q", plan.ID, tt.wantID)
			}
		})
	}

	t.Run("ambiguous tie on valid_from", func(t *testing.T) {
		tied := []Plan{
			{ID: "a", ValidFrom: "2025-01", IVAMode: IVANone},
			{ID: "b", ValidFrom: "2025-01", IVAMode: IVANone},
		}
		if _, err := ResolvePlan(tied, "2025-06", ""); !errors.Is(err, ErrAmbiguousPlan) {
			t.Errorf("err = %v, want ErrAmbiguousPlan", err)
		}
	})
}

func TestPlanValidate(t *testing.T) {
	valid := Plan{ID: "p1", ValidFrom: "2025-01", IVAMode: IVAExcluded, IVARateBps: 2100, DefaultRateBps: 500}
	tests := []struct {
		name    string
		mutate  func(*Plan)
		wantErr bool
	}{
		{"valid excluded plan", func(p *Plan) {}, false},
		{"excluded without IVA rate", func(p *Plan) { p.IVARateBps = 0 }, true},
		{"unknown IVA mode", func(p *Plan) { p.IVAMode = "gross-ish" }, true},
		{"invalid valid_from", func(p *Plan) { p.ValidFrom = "2025-1" }, true},
		{"split above 100 percent", func(p *Plan) { p.SplitBps = bpsPtr(10001) }, true},
		{"negative default rate", func(p *Plan) { p.DefaultRateBps = -1 }, true},
		{"dimensionless rate rule", func(p *Plan) { p.RateRules = []RateRule{{RateBps: 100}} }, true},
		{"negative rule rate", func(p *Plan) { p.RateRules = []RateRule{{PaymentMethod: "card", RateBps: -5}} }, true},
		{"promo end before start", func(p *Plan) {
			p.Promos = []Promo{{ExtraBps: 10, StartDate: "2025-11-01", EndDate: "2025-10-01"}}
		}, true},
		{"promo bad date", func(p *Plan) {
			p.Promos = []Promo{{ExtraBps: 10, StartDate: "2025-02-30"}}
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := valid
			tt.mutate(&plan)
			err := plan.Validate()
			if tt.wantErr && !errors.Is(err, ErrInvalidPlan) {
				t.Errorf("err = %v, want ErrInvalidPlan", err)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("err = %v, want nil", err)
			}
		})
	}
}

func TestDaysInMonth(t *testing.T) {
	tests := []struct {
		yearMonth string
		want      int
		wantErr   bool
	}{
		{"2024-02", 29, false}, // leap year
		{"2025-02", 28, false},
		{"2025-04", 30, false},
		{"2025-01", 31, false},
		{"2025-13", 0, true},
		{"2025-1", 0, true},
		{"202502", 0, true},
	}
	for _, tt := range tests {
		got, err := DaysInMonth(tt.yearMonth)
		if tt.wantErr {
			if !errors.Is(err, ErrInvalidYearMonth) {
				t.Errorf("DaysInMonth(%q) err = %v, want ErrInvalidYearMonth", tt.yearMonth, err)
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("DaysInMonth(%q) = %d, %v; want %d", tt.yearMonth, got, err, tt.want)
		}
	}
}
