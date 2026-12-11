package actions

import (
	"reflect"
	"testing"

	"app/internal/commission"
	"app/models"
)

func TestPlanRulesRoundTripIntoAValidEnginePlan(t *testing.T) {
	split := 5000
	rules := PlanRules{
		DefaultRateBps: 400,
		RateRules:      []PlanRateRule{{PaymentMethod: "Tarjeta", RateBps: 600, SplitBps: &split}},
		Promos:         []PlanPromo{{Category: "Software", ExtraBps: 100, StartDate: "2026-11-01", EndDate: "2026-11-30"}},
	}
	stored, err := rules.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if got := ReadPlanRules(stored); !reflect.DeepEqual(got, rules) {
		t.Fatalf("round trip = %+v, want %+v", got, rules)
	}

	repID := int64(7)
	engine := EnginePlan(models.CommissionPlan{
		ID: 3, RepID: &repID, ValidFrom: "2026-11", IvaMode: models.IvaExcluded,
		IvaRateBps: 2100, SplitBps: 9000, RulesJSON: stored,
	})
	if err := engine.Validate(); err != nil {
		t.Fatalf("engine plan invalid: %v", err)
	}
	want := commission.Plan{
		ID: "3", RepID: "7", ValidFrom: "2026-11", IVAMode: commission.IVAExcluded, IVARateBps: 2100,
		DefaultRateBps: 400,
		RateRules:      []commission.RateRule{{PaymentMethod: "Tarjeta", RateBps: 600, SplitBps: &split}},
		Promos:         []commission.Promo{{Category: "Software", ExtraBps: 100, StartDate: "2026-11-01", EndDate: "2026-11-30"}},
	}
	planSplit := 9000
	want.SplitBps = &planSplit
	if !reflect.DeepEqual(engine, want) {
		t.Errorf("engine plan = %+v, want %+v", engine, want)
	}
}

func TestReadPlanRulesNeverReturnsNilSlices(t *testing.T) {
	rules := ReadPlanRules(models.CommissionPlan{}.RulesJSON)
	if rules.RateRules == nil || rules.Promos == nil {
		t.Errorf("empty document = %+v, want non-nil slices", rules)
	}
}
