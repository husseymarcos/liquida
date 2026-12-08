package commission

import (
	"errors"
	"testing"
	"time"
)

func balancedInput() ReconcileInput {
	return ReconcileInput{
		Lines: []Line{
			{Category: "Phones", PaymentMethod: "card", CommissionCents: 600},
			{Category: "Phones", PaymentMethod: "cash", CommissionCents: 900},
		},
		Groups: []GroupSubtotal{
			{Category: "Phones", PaymentMethod: "card", CommissionCents: 600},
			{Category: "Phones", PaymentMethod: "cash", CommissionCents: 900},
		},
		CommissionCents:  1500,
		AdjustmentsCents: 0,
		NetPayoutCents:   1500,
	}
}

func TestReconcileBalanced(t *testing.T) {
	report, err := Reconcile(balancedInput())
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if !report.Balanced || report.LineTotalCents != 1500 || report.GroupTotalCents != 1500 {
		t.Errorf("report = %+v, want balanced 1500/1500", report)
	}
	if len(report.Warnings) != 0 {
		t.Errorf("warnings = %v, want none", report.Warnings)
	}
}

func TestReconcileDetectsMismatch(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*ReconcileInput)
		wantLines  int64
		wantGroups int64
	}{
		{"tampered statement total", func(in *ReconcileInput) { in.CommissionCents = 1501; in.NetPayoutCents = 1501 }, 1500, 1500},
		{"tampered line", func(in *ReconcileInput) { in.Lines[1].CommissionCents = 901 }, 1501, 1500},
		{"tampered group subtotal", func(in *ReconcileInput) { in.Groups[0].CommissionCents = 599 }, 1500, 1499},
		{"net payout disagrees with commission plus adjustments", func(in *ReconcileInput) { in.NetPayoutCents = 1400 }, 1500, 1500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := balancedInput()
			tt.mutate(&input)
			report, err := Reconcile(input)
			if !errors.Is(err, ErrReconciliationMismatch) {
				t.Fatalf("err = %v, want ErrReconciliationMismatch", err)
			}
			if report.Balanced {
				t.Error("Balanced = true, want false")
			}
			if report.LineTotalCents != tt.wantLines || report.GroupTotalCents != tt.wantGroups {
				t.Errorf("line/group sums = %d/%d, want %d/%d", report.LineTotalCents, report.GroupTotalCents, tt.wantLines, tt.wantGroups)
			}
		})
	}
}

func TestReconcileStatementRoundTrip(t *testing.T) {
	plan := Plan{ID: "p1", ValidFrom: "2025-01", IVAMode: IVANone, DefaultRateBps: 1000}
	txs := []Transaction{
		{Ref: "a", Category: "Phones", PaymentMethod: "card", GrossCents: 10000, OccurredOn: day(3, 31)},
		{Ref: "b", Category: "Phones", PaymentMethod: "cash", GrossCents: 5000, OccurredOn: day(3, 31)},
		// Secondary coverage reaches the primary coverage here, but
		// is exercised in the warnings test below.
		{Ref: "s", GrossCents: 10000, OccurredOn: day(3, 31), SourceKind: SourceSecondaryTransfers},
	}
	stmt := mustCalculate(t, CalculateInput{Plan: plan, YearMonth: "2025-03", Transactions: txs})
	report, err := ReconcileStatement(stmt, txs, true)
	if err != nil || !report.Balanced {
		t.Fatalf("report = %+v, err = %v; want balanced, nil", report, err)
	}
	if report.LineTotalCents != 2500 { // (10000+5000+10000) at 10%
		t.Errorf("line total = %d, want 2500", report.LineTotalCents)
	}
}

func warningCodes(report ReconciliationReport) map[WarningCode]Warning {
	byCode := map[WarningCode]Warning{}
	for _, w := range report.Warnings {
		byCode[w.Code] = w
	}
	return byCode
}

func TestReconcileWarnings(t *testing.T) {
	t.Run("unclassified items are listed with distinct sorted subjects", func(t *testing.T) {
		input := balancedInput()
		input.Lines = []Line{
			{ClientName: "Zeta SA", Unclassified: true, CommissionCents: 100},
			{ClientName: "Alpha Ltd", Unclassified: true, CommissionCents: 100},
			{ClientName: "Zeta SA", Unclassified: true, CommissionCents: 100},
			{ClientName: "Known Co", CommissionCents: 1200},
		}
		input.Groups = []GroupSubtotal{{CommissionCents: 1500}}
		report, err := Reconcile(input)
		if err != nil {
			t.Fatalf("Reconcile: %v", err)
		}
		w, ok := warningCodes(report)[WarningUnclassifiedItems]
		if !ok {
			t.Fatalf("warnings = %v, want unclassified warning", report.Warnings)
		}
		if w.Count != 3 || len(w.Subjects) != 2 || w.Subjects[0] != "Alpha Ltd" || w.Subjects[1] != "Zeta SA" {
			t.Errorf("warning = %+v, want count 3 subjects [Alpha Ltd Zeta SA]", w)
		}
	})

	t.Run("secondary date lag", func(t *testing.T) {
		input := balancedInput()
		input.Transactions = []Transaction{
			{GrossCents: 100, OccurredOn: time.Date(2025, 3, 31, 9, 0, 0, 0, time.UTC)},
			{GrossCents: 100, OccurredOn: time.Date(2025, 3, 28, 23, 0, 0, 0, time.UTC), SourceKind: SourceSecondaryTransfers},
		}
		report, err := Reconcile(input)
		if err != nil {
			t.Fatalf("Reconcile: %v", err)
		}
		w, ok := warningCodes(report)[WarningSecondaryDateLag]
		if !ok {
			t.Fatalf("warnings = %v, want date-lag warning", report.Warnings)
		}
		if w.LagDays != 3 {
			t.Errorf("lag days = %d, want 3", w.LagDays)
		}
		if w.PrimaryMaxDate.Format("2006-01-02") != "2025-03-31" || w.SecondaryMaxDate.Format("2006-01-02") != "2025-03-28" {
			t.Errorf("coverage = %v..%v, want primary 2025-03-31 secondary 2025-03-28", w.PrimaryMaxDate, w.SecondaryMaxDate)
		}
	})

	t.Run("missing secondary when expected, silent when not expected", func(t *testing.T) {
		primaryOnly := []Transaction{{GrossCents: 100, OccurredOn: day(3, 10)}}

		input := balancedInput()
		input.Transactions = primaryOnly
		input.ExpectSecondary = true
		report, _ := Reconcile(input)
		if _, ok := warningCodes(report)[WarningMissingSecondary]; !ok {
			t.Errorf("expected missing-secondary warning, got %v", report.Warnings)
		}

		input.ExpectSecondary = false
		report, _ = Reconcile(input)
		if len(report.Warnings) != 0 {
			t.Errorf("warnings = %v, want none when secondary not expected", report.Warnings)
		}
	})

	t.Run("secondary reaching primary date raises no lag warning", func(t *testing.T) {
		input := balancedInput()
		input.ExpectSecondary = true
		input.Transactions = []Transaction{
			{GrossCents: 100, OccurredOn: day(3, 31)},
			{GrossCents: 100, OccurredOn: day(3, 31), SourceKind: SourceSecondaryTransfers},
		}
		report, err := Reconcile(input)
		if err != nil {
			t.Fatalf("Reconcile: %v", err)
		}
		if len(report.Warnings) != 0 {
			t.Errorf("warnings = %v, want none", report.Warnings)
		}
	})
}
