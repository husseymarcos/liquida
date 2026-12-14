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
		{Ref: "s", GrossCents: 10000, OccurredOn: day(3, 31), SourceKind: SourceSecondaryTransfers},
	}
	stmt := mustCalculate(t, CalculateInput{Plan: plan, YearMonth: "2025-03", Transactions: txs})
	report, err := ReconcileStatement(stmt, txs, true)
	if err != nil || !report.Balanced {
		t.Fatalf("report = %+v, err = %v; want balanced, nil", report, err)
	}
	if report.LineTotalCents != 2500 {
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

	t.Run("missing secondary when expected or primary-only, silent when empty", func(t *testing.T) {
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
		if _, ok := warningCodes(report)[WarningMissingSecondary]; !ok {
			t.Errorf("primary-only sales must warn even when secondary is not expected, got %v", report.Warnings)
		}

		input = balancedInput()
		input.ExpectSecondary = true
		report, _ = Reconcile(input)
		if _, ok := warningCodes(report)[WarningMissingSecondary]; !ok {
			t.Errorf("expected missing-secondary warning for an empty period when expected, got %v", report.Warnings)
		}

		input.ExpectSecondary = false
		report, _ = Reconcile(input)
		if len(report.Warnings) != 0 {
			t.Errorf("warnings = %v, want none when empty and secondary not expected", report.Warnings)
		}
	})

	t.Run("secondary reaching primary date raises no lag warning", func(t *testing.T) {
		input := balancedInput()
		input.ExpectSecondary = true
		input.Transactions = []Transaction{
			{RepID: "1", GrossCents: 100, OccurredOn: day(3, 31)},
			{RepID: "1", GrossCents: 100, OccurredOn: day(3, 31), SourceKind: SourceSecondaryTransfers},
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

func warningCodesOf(warnings []Warning) []WarningCode {
	codes := make([]WarningCode, len(warnings))
	for i, w := range warnings {
		codes[i] = w.Code
	}
	return codes
}

func TestAnalyzePreClose(t *testing.T) {
	at := func(month, d int) time.Time { return time.Date(2025, time.Month(month), d, 15, 0, 0, 0, time.UTC) }

	tests := []struct {
		name           string
		input          PreCloseInput
		wantCodes      []WarningCode
		wantCounts     map[WarningCode]int
		wantSubjects   []string
		wantLagDays    int
		wantPrimary    string
		wantSecondary  string
		wantUnassigned int
		wantBuckets    []UnclassifiedBucket
	}{
		{
			name: "all warnings in stable order with bucket aggregation",
			input: PreCloseInput{
				MissingPlanCount: 2,
				Transactions: []Transaction{
					{RepID: "1", ClientName: "Zeta SA", Category: "Unclassified", GrossCents: 1000, OccurredOn: at(3, 5)},
					{RepID: "1", ClientName: "Alpha Ltd", Category: "Unclassified", GrossCents: 2000, OccurredOn: at(3, 7)},
					{RepID: "2", ClientName: "Zeta SA", Category: " unclassified ", GrossCents: 500, OccurredOn: at(3, 6)},
					{ClientName: "Known Co", Category: "Phones", GrossCents: 900, OccurredOn: at(3, 31)},
					{RepID: "3", ClientName: "Known Co", Category: "Phones", GrossCents: 900, OccurredOn: at(3, 20)},
				},
			},
			wantCodes:      []WarningCode{WarningUnclassifiedItems, WarningMissingPlan, WarningUnassignedTransactions, WarningMissingSecondary},
			wantCounts:     map[WarningCode]int{WarningUnclassifiedItems: 3, WarningMissingPlan: 2, WarningUnassignedTransactions: 1},
			wantSubjects:   []string{"Alpha Ltd", "Zeta SA"},
			wantPrimary:    "2025-03-31",
			wantUnassigned: 1,
			wantBuckets: []UnclassifiedBucket{
				{Subject: "Alpha Ltd", TransactionCount: 1, GrossCents: 2000, LastOccurredOn: time.Date(2025, 3, 7, 0, 0, 0, 0, time.UTC), RepIDs: []string{"1"}},
				{Subject: "Zeta SA", TransactionCount: 2, GrossCents: 1500, LastOccurredOn: time.Date(2025, 3, 6, 0, 0, 0, 0, time.UTC), RepIDs: []string{"1", "2"}},
			},
		},
		{
			name: "calculated lines take precedence for unclassified detection",
			input: PreCloseInput{
				UnclassifiedLines: []Line{
					{ClientName: "Zeta SA", Unclassified: true, GrossCents: 100, OccurredOn: at(3, 4), RepID: "9"},
					{ClientName: "Alpha Ltd", Unclassified: true, GrossCents: 200, OccurredOn: at(3, 8), RepID: "9"},
					{ClientName: "Known Co", GrossCents: 300, OccurredOn: at(3, 9), RepID: "9"},
				},
				Transactions: []Transaction{
					{RepID: "1", ClientName: "Known Co", Category: "Phones", GrossCents: 100, OccurredOn: at(3, 10)},
				},
			},
			wantCodes:    []WarningCode{WarningUnclassifiedItems, WarningMissingSecondary},
			wantCounts:   map[WarningCode]int{WarningUnclassifiedItems: 2},
			wantSubjects: []string{"Alpha Ltd", "Zeta SA"},
			wantPrimary:  "2025-03-10",
			wantBuckets: []UnclassifiedBucket{
				{Subject: "Alpha Ltd", TransactionCount: 1, GrossCents: 200, LastOccurredOn: time.Date(2025, 3, 8, 0, 0, 0, 0, time.UTC), RepIDs: []string{"9"}},
				{Subject: "Zeta SA", TransactionCount: 1, GrossCents: 100, LastOccurredOn: time.Date(2025, 3, 4, 0, 0, 0, 0, time.UTC), RepIDs: []string{"9"}},
			},
		},
		{
			name: "unnamed unclassified items keep an empty subject bucket",
			input: PreCloseInput{
				Transactions: []Transaction{
					{RepID: "1", ClientName: "  ", Category: "Unclassified", GrossCents: 700, OccurredOn: at(3, 3)},
					{RepID: "1", ClientName: "Known Co", Category: "Phones", GrossCents: 100, OccurredOn: at(3, 31), SourceKind: SourceSecondaryTransfers},
				},
			},
			wantCodes:     []WarningCode{WarningUnclassifiedItems},
			wantCounts:    map[WarningCode]int{WarningUnclassifiedItems: 1},
			wantSubjects:  []string{""},
			wantSecondary: "2025-03-31",
			wantBuckets: []UnclassifiedBucket{
				{Subject: "", TransactionCount: 1, GrossCents: 700, LastOccurredOn: time.Date(2025, 3, 3, 0, 0, 0, 0, time.UTC), RepIDs: []string{"1"}},
			},
		},
		{
			name: "secondary date lag carries lag days and both coverage dates",
			input: PreCloseInput{
				ExpectSecondary: true,
				Transactions: []Transaction{
					{RepID: "1", Category: "Phones", GrossCents: 100, OccurredOn: at(3, 31)},
					{RepID: "1", Category: "Phones", GrossCents: 100, OccurredOn: at(3, 28), SourceKind: SourceSecondaryTransfers},
				},
			},
			wantCodes:     []WarningCode{WarningSecondaryDateLag},
			wantLagDays:   3,
			wantPrimary:   "2025-03-31",
			wantSecondary: "2025-03-28",
		},
		{
			name: "secondary reaching the primary date raises no coverage warning",
			input: PreCloseInput{
				ExpectSecondary: true,
				Transactions: []Transaction{
					{RepID: "1", Category: "Phones", GrossCents: 100, OccurredOn: at(3, 31)},
					{RepID: "1", Category: "Phones", GrossCents: 100, OccurredOn: at(3, 31), SourceKind: SourceSecondaryTransfers},
				},
			},
			wantCodes:     []WarningCode{},
			wantPrimary:   "2025-03-31",
			wantSecondary: "2025-03-31",
		},
		{
			name:      "empty period without expectation stays silent",
			input:     PreCloseInput{},
			wantCodes: []WarningCode{},
		},
		{
			name: "expected secondary data warns on an empty period",
			input: PreCloseInput{
				ExpectSecondary: true,
			},
			wantCodes: []WarningCode{WarningMissingSecondary},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := AnalyzePreClose(tt.input)

			gotCodes := warningCodesOf(report.Warnings)
			if len(gotCodes) != len(tt.wantCodes) {
				t.Fatalf("codes = %v, want %v (warnings %+v)", gotCodes, tt.wantCodes, report.Warnings)
			}
			for i := range gotCodes {
				if gotCodes[i] != tt.wantCodes[i] {
					t.Fatalf("codes = %v, want %v", gotCodes, tt.wantCodes)
				}
			}

			byCode := warningCodes(ReconciliationReport{Warnings: report.Warnings})
			for code, want := range tt.wantCounts {
				if got := byCode[code].Count; got != want {
					t.Errorf("warning %s count = %d, want %d", code, got, want)
				}
			}
			if tt.wantSubjects != nil {
				got := byCode[WarningUnclassifiedItems].Subjects
				if len(got) != len(tt.wantSubjects) {
					t.Errorf("subjects = %q, want %q", got, tt.wantSubjects)
				} else {
					for i := range got {
						if got[i] != tt.wantSubjects[i] {
							t.Errorf("subjects = %q, want %q", got, tt.wantSubjects)
							break
						}
					}
				}
			}
			if lag := byCode[WarningSecondaryDateLag].LagDays; lag != tt.wantLagDays {
				t.Errorf("lag days = %d, want %d", lag, tt.wantLagDays)
			}
			if got := report.PrimaryMaxDate.Format("2006-01-02"); tt.wantPrimary != "" && got != tt.wantPrimary {
				t.Errorf("primary max = %s, want %s", got, tt.wantPrimary)
			}
			if got := report.SecondaryMaxDate.Format("2006-01-02"); tt.wantSecondary != "" && got != tt.wantSecondary {
				t.Errorf("secondary max = %s, want %s", got, tt.wantSecondary)
			}
			if report.UnassignedCount != tt.wantUnassigned {
				t.Errorf("unassigned = %d, want %d", report.UnassignedCount, tt.wantUnassigned)
			}
			if len(report.Unclassified) != len(tt.wantBuckets) {
				t.Fatalf("buckets = %+v, want %+v", report.Unclassified, tt.wantBuckets)
			}
			for i, want := range tt.wantBuckets {
				got := report.Unclassified[i]
				if got.Subject != want.Subject || got.TransactionCount != want.TransactionCount ||
					got.GrossCents != want.GrossCents || !got.LastOccurredOn.Equal(want.LastOccurredOn) ||
					len(got.RepIDs) != len(want.RepIDs) {
					t.Errorf("bucket %d = %+v, want %+v", i, got, want)
					continue
				}
				for j := range got.RepIDs {
					if got.RepIDs[j] != want.RepIDs[j] {
						t.Errorf("bucket %d rep ids = %v, want %v", i, got.RepIDs, want.RepIDs)
						break
					}
				}
			}
		})
	}
}
