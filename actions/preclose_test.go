package actions

import (
	"testing"
	"time"

	"go.laravel.com/date"

	"app/internal/commission"
	"app/models"
)

func mustDate(t *testing.T, s string) date.Date {
	t.Helper()
	d, err := date.Parse(s)
	if err != nil {
		t.Fatalf("parse date %q: %v", s, err)
	}
	return d
}

func strPtr(s string) *string { return &s }

func TestLocalizeWarningsSpanishCopy(t *testing.T) {
	lagPrimary := time.Date(2026, 10, 31, 0, 0, 0, 0, time.UTC)
	lagSecondary := time.Date(2026, 10, 21, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		in   commission.Warning
		want GuardrailWarning
	}{
		{
			name: "unclassified items name the count and subjects",
			in: commission.Warning{
				Code:     commission.WarningUnclassifiedItems,
				Count:    3,
				Subjects: []string{"", "Alpha Ltd"},
			},
			want: GuardrailWarning{
				Code:     "unclassified_items",
				Message:  "3 movimiento(s) siguen sin clasificar y necesitan una etiqueta antes del cierre.",
				Count:    3,
				Subjects: []string{"(sin cliente)", "Alpha Ltd"},
			},
		},
		{
			name: "missing plan",
			in:   commission.Warning{Code: commission.WarningMissingPlan, Count: 2},
			want: GuardrailWarning{
				Code:    "missing_plan",
				Message: "Hay vendedores con movimientos sin un plan de comisión vigente para este mes.",
				Count:   2,
			},
		},
		{
			name: "unassigned transactions",
			in:   commission.Warning{Code: commission.WarningUnassignedTransactions, Count: 4},
			want: GuardrailWarning{
				Code:    "unassigned_transactions",
				Message: "4 movimiento(s) no tienen vendedor asignado y no entran en ninguna liquidación.",
				Count:   4,
			},
		},
		{
			name: "missing secondary",
			in:   commission.Warning{Code: commission.WarningMissingSecondary},
			want: GuardrailWarning{
				Code:    "missing_secondary",
				Message: "Faltan los datos secundarios (transferencias/cobranzas) de este período.",
			},
		},
		{
			name: "secondary date lag carries both dates",
			in: commission.Warning{
				Code:             commission.WarningSecondaryDateLag,
				LagDays:          10,
				PrimaryMaxDate:   lagPrimary,
				SecondaryMaxDate: lagSecondary,
			},
			want: GuardrailWarning{
				Code:             "secondary_date_lag",
				Message:          "Las transferencias llegan hasta el 2026-10-21, 10 día(s) antes que las ventas (2026-10-31).",
				LagDays:          10,
				PrimaryMaxDate:   "2026-10-31",
				SecondaryMaxDate: "2026-10-21",
			},
		},
		{
			name: "unknown codes keep their structured message",
			in:   commission.Warning{Code: "calculate_failed", Message: "boom"},
			want: GuardrailWarning{Code: "calculate_failed", Message: "boom"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := localizeWarnings([]commission.Warning{tt.in})
			if len(got) != 1 {
				t.Fatalf("localized = %+v, want exactly one warning", got)
			}
			if !guardrailWarningEqual(got[0], tt.want) {
				t.Errorf("localized = %+v, want %+v", got[0], tt.want)
			}
		})
	}
}

func guardrailWarningEqual(a, b GuardrailWarning) bool {
	if a.Code != b.Code || a.Message != b.Message || a.Count != b.Count || a.LagDays != b.LagDays ||
		a.PrimaryMaxDate != b.PrimaryMaxDate || a.SecondaryMaxDate != b.SecondaryMaxDate {
		return false
	}
	if len(a.Subjects) != len(b.Subjects) {
		return false
	}
	for i := range a.Subjects {
		if a.Subjects[i] != b.Subjects[i] {
			return false
		}
	}
	return true
}

func TestAnalyzeTransactionsDelegatesDetectionToCommission(t *testing.T) {
	categorizer, err := commission.NewCategorizer([]commission.CategoryRule{
		{MatchType: commission.MatchExact, Pattern: "Bebidas", Category: "Bebidas"},
	})
	if err != nil {
		t.Fatal(err)
	}
	rep1, rep2 := int64(1), int64(2)
	txns := []models.Transaction{
		{ID: 1, RepID: &rep1, ClientName: "Misterio SA", GrossCents: 1000, OccurredOn: mustDate(t, "2026-10-05"), SourceKind: models.SourcePrimarySales},
		{ID: 2, RepID: &rep1, ClientName: "Misterio SA", GrossCents: 2000, OccurredOn: mustDate(t, "2026-10-07"), SourceKind: models.SourcePrimarySales},
		{ID: 3, RepID: &rep2, ClientName: "Distribuidora Sur", RawCategory: strPtr("Bebidas"), GrossCents: 5000, OccurredOn: mustDate(t, "2026-10-31"), SourceKind: models.SourcePrimarySales},
		{ID: 4, ClientName: "Sin vendedor", RawCategory: strPtr("Bebidas"), GrossCents: 100, OccurredOn: mustDate(t, "2026-10-03"), SourceKind: models.SourcePrimarySales},
		{ID: 5, RepID: &rep1, ClientName: "", GrossCents: 300, OccurredOn: mustDate(t, "2026-10-02"), SourceKind: models.SourcePrimarySales},
	}

	a := analyzeTransactions(txns, categorizer, 1)

	if a.categories[3] != "Bebidas" || a.categories[4] != "Bebidas" {
		t.Errorf("resolved categories = %v, want Bebidas for classified items", a.categories)
	}
	if a.categories[1] != commission.UnclassifiedCategory {
		t.Errorf("category[1] = %q, want Unclassified", a.categories[1])
	}
	if a.unclassifiedCount != 3 {
		t.Errorf("unclassified count = %d, want 3", a.unclassifiedCount)
	}
	if a.unassigned != 1 {
		t.Errorf("unassigned = %d, want 1", a.unassigned)
	}
	if a.primaryMax != "2026-10-31" || a.secondaryMax != "" || !a.hasPrimary || a.hasSecondary {
		t.Errorf("coverage = primary %q secondary %q has %v/%v, want 2026-10-31/empty true/false",
			a.primaryMax, a.secondaryMax, a.hasPrimary, a.hasSecondary)
	}

	if len(a.inbox) != 2 {
		t.Fatalf("inbox = %+v, want 2 subjects", a.inbox)
	}
	first := a.inbox[0]
	if first.Subject != "Misterio SA" || first.TransactionCount != 2 || first.GrossCents != 3000 ||
		first.LastOccurredOn != "2026-10-07" || len(first.RepIDs) != 1 || first.RepIDs[0] != 1 {
		t.Errorf("inbox[0] = %+v, want Misterio SA aggregated over 2 items", first)
	}
	if a.inbox[1].Subject != "(sin cliente)" {
		t.Errorf("inbox[1].Subject = %q, want (sin cliente)", a.inbox[1].Subject)
	}

	wantCodes := []string{"unclassified_items", "missing_plan", "unassigned_transactions", "missing_secondary"}
	if len(a.warnings) != len(wantCodes) {
		t.Fatalf("warnings = %+v, want codes %v", a.warnings, wantCodes)
	}
	for i, code := range wantCodes {
		if a.warnings[i].Code != code {
			t.Errorf("warnings[%d].Code = %q, want %q (all %+v)", i, a.warnings[i].Code, code, a.warnings)
		}
	}
	subjects := a.warnings[0].Subjects
	if len(subjects) != 2 || subjects[0] != "(sin cliente)" || subjects[1] != "Misterio SA" {
		t.Errorf("unclassified subjects = %q, want [(sin cliente) Misterio SA]", subjects)
	}
}

func TestAnalyzeTransactionsSecondaryDateLag(t *testing.T) {
	categorizer, err := commission.NewCategorizer(nil)
	if err != nil {
		t.Fatal(err)
	}
	rep1 := int64(1)
	txns := []models.Transaction{
		{ID: 1, RepID: &rep1, ClientName: "Cliente A", RawCategory: strPtr("Bebidas"), GrossCents: 1000, OccurredOn: mustDate(t, "2026-10-31"), SourceKind: models.SourcePrimarySales},
		{ID: 2, RepID: &rep1, ClientName: "Cliente A", RawCategory: strPtr("Bebidas"), GrossCents: 1000, OccurredOn: mustDate(t, "2026-10-21"), SourceKind: models.SourceSecondaryTransfers},
	}

	a := analyzeTransactions(txns, categorizer, 0)

	if len(a.warnings) != 1 || a.warnings[0].Code != "secondary_date_lag" || a.warnings[0].LagDays != 10 {
		t.Fatalf("warnings = %+v, want one secondary_date_lag of 10 days", a.warnings)
	}
	if a.warnings[0].PrimaryMaxDate != "2026-10-31" || a.warnings[0].SecondaryMaxDate != "2026-10-21" {
		t.Errorf("lag warning dates = %q/%q, want 2026-10-31/2026-10-21",
			a.warnings[0].PrimaryMaxDate, a.warnings[0].SecondaryMaxDate)
	}
}
