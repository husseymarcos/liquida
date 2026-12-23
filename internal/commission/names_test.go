package commission_test

import (
	"testing"
	"time"

	"app/internal/commission"
)

func TestPlanNamesIgnoreAccents(t *testing.T) {
	plan := commission.Plan{
		ID: "1", ValidFrom: "2026-01", IVAMode: commission.IVANone, DefaultRateBps: 100,
		RateRules: []commission.RateRule{{Category: "climatizacion", RateBps: 1000}, {Category: "Pena", RateBps: 200}, {Category: "Peña", RateBps: 300}},
		Promos:    []commission.Promo{{PaymentMethod: "debito", ExtraBps: 50}},
	}
	cases := []struct {
		category, method string
		want             int64
	}{
		{"Climatización", "", 1000},
		{"Climatización", "Débito", 1050},
		{"peña", "", 300},
		{"PENA", "", 200},
		{"Bazar", "", 100},
	}
	for _, tc := range cases {
		t.Run(tc.category+tc.method, func(t *testing.T) {
			stmt, err := commission.Calculate(commission.CalculateInput{Plan: plan, YearMonth: "2026-10", RepID: "7", Transactions: []commission.Transaction{
				{Ref: "a", RepID: "7", Category: tc.category, PaymentMethod: tc.method, GrossCents: 10000, OccurredOn: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)},
			}})
			if err != nil {
				t.Fatal(err)
			}
			if stmt.CommissionCents != tc.want || stmt.Groups[0].CommissionCents != tc.want || stmt.NetPayoutCents != tc.want {
				t.Errorf("commission = %d (group %d, net %d), want %d", stmt.CommissionCents, stmt.Groups[0].CommissionCents, stmt.NetPayoutCents, tc.want)
			}
		})
	}
}

func TestCategorizerIgnoresAccents(t *testing.T) {
	rules := []commission.CategoryRule{
		{MatchType: commission.MatchExact, Pattern: "Almacen Peña", Category: "Bazar"},
		{MatchType: commission.MatchContains, Pattern: "clínica", Category: "Salud"},
		{MatchType: commission.MatchRegex, Pattern: "^Café", Category: "Bebidas"},
	}
	for subject, want := range map[string]string{
		"ALMACÉN PENA":       "Bazar",
		"La Clinica del Sol": "Salud",
		"Café Uno":           "Bebidas",
		"Cafe Uno":           commission.UnclassifiedCategory,
	} {
		if got, _, err := commission.Categorize(subject, rules); err != nil || got != want {
			t.Errorf("Categorize(%q) = %q, %v, want %q", subject, got, err, want)
		}
	}
}
