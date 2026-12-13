package actions

import (
	"reflect"
	"testing"

	"go.laravel.com/db"

	"app/internal/commission"
	"app/models"
)

func TestEnginePlanFromTypedRules(t *testing.T) {
	split := 5000
	rules := models.PlanRules{
		DefaultRateBps: 400,
		RateRules:      []models.PlanRateRule{{PaymentMethod: "Tarjeta", RateBps: 600, SplitBps: &split}},
		Promos:         []models.PlanPromo{{Category: "Software", ExtraBps: 100, StartDate: "2026-11-01", EndDate: "2026-11-30"}},
	}

	repID := int64(7)
	engine := EnginePlan(models.CommissionPlan{
		ID: 3, RepID: &repID, ValidFrom: "2026-11", IvaMode: models.IvaExcluded,
		IvaRateBps: 2100, SplitBps: 9000, RulesJSON: db.NewJSON(rules),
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

func TestTypedPlanRulesJSONRoundTripPreservesEmptySlices(t *testing.T) {
	stored := db.NewJSON(models.PlanRules{
		DefaultRateBps: 400,
		RateRules:      []models.PlanRateRule{},
		Promos:         []models.PlanPromo{},
	})
	raw, err := stored.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var got db.JSON[models.PlanRules]
	if err := got.UnmarshalJSON(raw); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.V, stored.V) {
		t.Fatalf("round trip = %+v, want %+v", got.V, stored.V)
	}
	if got.V.RateRules == nil || got.V.Promos == nil {
		t.Errorf("empty document = %+v, want non-nil slices", got.V)
	}
}
