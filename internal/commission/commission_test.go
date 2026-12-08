package commission

import (
	"errors"
	"testing"
	"time"
)

func bpsPtr(v int) *int { return &v }

func day(month, d int) time.Time {
	return time.Date(2025, time.Month(month), d, 12, 0, 0, 0, time.UTC)
}

func mustCalculate(t *testing.T, input CalculateInput) Statement {
	t.Helper()
	stmt, err := Calculate(input)
	if err != nil {
		t.Fatalf("Calculate: %v", err)
	}
	return stmt
}

func TestCalculateIVAModes(t *testing.T) {
	tests := []struct {
		name       string
		mode       IVAMode
		ivaRateBps int
		grossCents int64
		wantBase   int64
		wantComm   int64
	}{
		{"included keeps gross base", IVAIncluded, 2100, 12100, 12100, 605},
		{"excluded strips 21 percent IVA", IVAExcluded, 2100, 12100, 10000, 500},
		{"none keeps gross base", IVANone, 0, 12100, 12100, 605},
		{"excluded rounds the stripped base to nearest cent", IVAExcluded, 2100, 10001, 8265, 413},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := Plan{
				ID: "p1", ValidFrom: "2025-01", IVAMode: tt.mode, IVARateBps: tt.ivaRateBps,
				DefaultRateBps: 500,
			}
			stmt := mustCalculate(t, CalculateInput{
				Plan: plan, YearMonth: "2025-10",
				Transactions: []Transaction{{Ref: "t1", GrossCents: tt.grossCents, OccurredOn: day(10, 5)}},
			})
			if len(stmt.Lines) != 1 {
				t.Fatalf("lines = %d, want 1", len(stmt.Lines))
			}
			line := stmt.Lines[0]
			if line.BaseCents != tt.wantBase {
				t.Errorf("base = %d, want %d", line.BaseCents, tt.wantBase)
			}
			if line.CommissionCents != tt.wantComm {
				t.Errorf("commission = %d, want %d", line.CommissionCents, tt.wantComm)
			}
			if stmt.CommissionCents != tt.wantComm || stmt.NetPayoutCents != tt.wantComm {
				t.Errorf("totals commission/net = %d/%d, want %d", stmt.CommissionCents, stmt.NetPayoutCents, tt.wantComm)
			}
		})
	}
}

func TestCalculateRatePrecedence(t *testing.T) {
	plan := Plan{
		ID: "p1", ValidFrom: "2025-01", IVAMode: IVANone, DefaultRateBps: 100,
		RateRules: []RateRule{
			{PaymentMethod: "card", RateBps: 300},
			{Category: "Phones", RateBps: 400},
			{PaymentMethod: "card", Category: "Phones", RateBps: 500},
		},
	}
	txs := []Transaction{
		{Ref: "both", Category: "Phones", PaymentMethod: "card", GrossCents: 10000, OccurredOn: day(10, 1)},
		{Ref: "cat", Category: "Phones", PaymentMethod: "cash", GrossCents: 10000, OccurredOn: day(10, 1)},
		{Ref: "method", Category: "Other", PaymentMethod: "card", GrossCents: 10000, OccurredOn: day(10, 1)},
		{Ref: "default", Category: "Other", PaymentMethod: "cash", GrossCents: 10000, OccurredOn: day(10, 1)},
	}
	wantRates := []int{500, 400, 300, 100}
	wantComms := []int64{500, 400, 300, 100}
	stmt := mustCalculate(t, CalculateInput{Plan: plan, YearMonth: "2025-10", Transactions: txs})
	for i, line := range stmt.Lines {
		if line.RateBps != wantRates[i] || line.CommissionCents != wantComms[i] {
			t.Errorf("line %s rate/commission = %d/%d, want %d/%d", line.TransactionRef, line.RateBps, line.CommissionCents, wantRates[i], wantComms[i])
		}
	}
	if stmt.CommissionCents != 1300 {
		t.Errorf("commission total = %d, want 1300", stmt.CommissionCents)
	}
	if len(stmt.Groups) != 4 {
		t.Errorf("groups = %d, want 4 (one per category+method)", len(stmt.Groups))
	}
}

func TestCalculateSplits(t *testing.T) {
	tests := []struct {
		name      string
		planSplit *int
		ruleSplit *int
		wantSplit int
		wantComm  int64
	}{
		{"nil plan split means 100 percent", nil, nil, 10000, 10000},
		{"plan split 60 percent", bpsPtr(6000), nil, 6000, 6000},
		{"rule split overrides plan split", bpsPtr(6000), bpsPtr(2500), 2500, 2500},
		{"zero split pays nothing", bpsPtr(0), nil, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := Plan{
				ID: "p1", ValidFrom: "2025-01", IVAMode: IVANone, SplitBps: tt.planSplit, DefaultRateBps: 1000,
				RateRules: []RateRule{{PaymentMethod: "card", RateBps: 1000, SplitBps: tt.ruleSplit}},
			}
			stmt := mustCalculate(t, CalculateInput{
				Plan: plan, YearMonth: "2025-10",
				Transactions: []Transaction{{Ref: "t1", PaymentMethod: "card", GrossCents: 100000, OccurredOn: day(10, 2)}},
			})
			line := stmt.Lines[0]
			if line.SplitBps != tt.wantSplit {
				t.Errorf("split = %d, want %d", line.SplitBps, tt.wantSplit)
			}
			if line.CommissionCents != tt.wantComm {
				t.Errorf("commission = %d, want %d", line.CommissionCents, tt.wantComm)
			}
		})
	}
}

func TestCalculatePromoAndAdjustments(t *testing.T) {
	plan := Plan{
		ID: "p1", ValidFrom: "2025-01", IVAMode: IVANone, DefaultRateBps: 500,
		Promos: []Promo{{PaymentMethod: "card", ExtraBps: 100, StartDate: "2025-10-01", EndDate: "2025-10-31"}},
	}
	txs := []Transaction{
		{Ref: "in-range", PaymentMethod: "card", GrossCents: 10000, OccurredOn: day(10, 15)},
		{Ref: "after-range", PaymentMethod: "card", GrossCents: 10000, OccurredOn: day(11, 1)},
		{Ref: "wrong-method", PaymentMethod: "cash", GrossCents: 10000, OccurredOn: day(10, 15)},
	}
	stmt := mustCalculate(t, CalculateInput{Plan: plan, YearMonth: "2025-10", Transactions: txs})
	wantPromos := []int{100, 0, 0}
	wantComms := []int64{600, 500, 500}
	for i, line := range stmt.Lines {
		if line.PromoBps != wantPromos[i] || line.CommissionCents != wantComms[i] {
			t.Errorf("line %s promo/commission = %d/%d, want %d/%d", line.TransactionRef, line.PromoBps, line.CommissionCents, wantPromos[i], wantComms[i])
		}
	}

	adjStmt := mustCalculate(t, CalculateInput{
		Plan: plan, YearMonth: "2025-10",
		Transactions: txs[:1],
		Adjustments: []Adjustment{
			{AmountCents: -250, Reason: "advance clawback"},
			{AmountCents: 500, Reason: "launch bonus"},
		},
	})
	if adjStmt.CommissionCents != 600 || adjStmt.AdjustmentsCents != 250 || adjStmt.NetPayoutCents != 850 {
		t.Errorf("commission/adjustments/net = %d/%d/%d, want 600/250/850",
			adjStmt.CommissionCents, adjStmt.AdjustmentsCents, adjStmt.NetPayoutCents)
	}
}

func TestCalculatePerLineRoundingHasNoDrift(t *testing.T) {
	// Each line: round(101 * 333 / 10_000) = round(3.3633) = 3 cents.
	// Ten lines must total exactly 30 (per-line rounding), never the
	// 34 a float sum-then-round would produce.
	var txs []Transaction
	for i := 0; i < 10; i++ {
		txs = append(txs, Transaction{Ref: "t", GrossCents: 101, OccurredOn: day(10, 3)})
	}
	plan := Plan{ID: "p1", ValidFrom: "2025-01", IVAMode: IVANone, DefaultRateBps: 333}
	stmt := mustCalculate(t, CalculateInput{Plan: plan, YearMonth: "2025-10", Transactions: txs})
	for _, line := range stmt.Lines {
		if line.CommissionCents != 3 {
			t.Fatalf("line commission = %d, want 3", line.CommissionCents)
		}
	}
	if stmt.CommissionCents != 30 {
		t.Errorf("total commission = %d, want 30", stmt.CommissionCents)
	}

	// Negative (credit-note) lines round half away from zero too:
	// -1050 at 5% = -52.5 -> -53.
	neg := mustCalculate(t, CalculateInput{
		Plan:         Plan{ID: "p1", ValidFrom: "2025-01", IVAMode: IVANone, DefaultRateBps: 500},
		YearMonth:    "2025-10",
		Transactions: []Transaction{{Ref: "credit", GrossCents: -1050, OccurredOn: day(10, 3)}},
	})
	if neg.Lines[0].CommissionCents != -53 {
		t.Errorf("credit-note commission = %d, want -53", neg.Lines[0].CommissionCents)
	}
}

func TestVersionedPlanSwitchBetweenConsecutiveMonths(t *testing.T) {
	plans := []Plan{
		{ID: "sep", ValidFrom: "2025-09", IVAMode: IVANone, DefaultRateBps: 500},
		{ID: "nov", ValidFrom: "2025-11", IVAMode: IVANone, DefaultRateBps: 600},
	}
	tx := []Transaction{{Ref: "t1", GrossCents: 10000, OccurredOn: day(10, 10)}}
	want := map[string]struct {
		planID string
		comm   int64
	}{
		"2025-10": {"sep", 500},
		"2025-11": {"nov", 600},
	}
	for yearMonth, w := range want {
		plan, err := ResolvePlan(plans, yearMonth, "")
		if err != nil {
			t.Fatalf("ResolvePlan(%s): %v", yearMonth, err)
		}
		if plan.ID != w.planID {
			t.Errorf("%s resolved plan = %q, want %q", yearMonth, plan.ID, w.planID)
		}
		stmt := mustCalculate(t, CalculateInput{Plan: plan, YearMonth: yearMonth, Transactions: tx})
		if stmt.CommissionCents != w.comm {
			t.Errorf("%s commission = %d, want %d", yearMonth, stmt.CommissionCents, w.comm)
		}
	}

	// Calculating October with the November plan must fail loudly
	// instead of silently applying a not-yet-effective rate.
	november, _ := ResolvePlan(plans, "2025-11", "")
	if _, err := Calculate(CalculateInput{Plan: november, YearMonth: "2025-10", Transactions: tx}); !errors.Is(err, ErrInvalidPlan) {
		t.Errorf("future plan in October: err = %v, want ErrInvalidPlan", err)
	}
}

func TestCalculateUnclassifiedAndErrors(t *testing.T) {
	plan := Plan{ID: "p1", ValidFrom: "2025-01", IVAMode: IVANone, DefaultRateBps: 500}
	stmt := mustCalculate(t, CalculateInput{
		Plan: plan, YearMonth: "2025-10",
		Transactions: []Transaction{
			{Ref: "known", Category: "Phones", GrossCents: 10000, OccurredOn: day(10, 1)},
			{Ref: "mystery", ClientName: "Nobody Co", GrossCents: 10000, OccurredOn: day(10, 1)},
		},
	})
	if stmt.Lines[1].Category != UnclassifiedCategory || !stmt.Lines[1].Unclassified {
		t.Errorf("mystery line category/unclassified = %q/%v, want Unclassified/true", stmt.Lines[1].Category, stmt.Lines[1].Unclassified)
	}
	if stmt.UnclassifiedCount != 1 || stmt.CommissionCents != 1000 {
		t.Errorf("unclassified count/commission = %d/%d, want 1/1000 (default rate still applies)", stmt.UnclassifiedCount, stmt.CommissionCents)
	}

	// A workspace-default plan still stamps the statement rep from the
	// input, and a foreign transaction is rejected against it.
	repStmt := mustCalculate(t, CalculateInput{
		Plan: plan, YearMonth: "2025-10", RepID: "rep-1",
		Transactions: []Transaction{{RepID: "rep-1", GrossCents: 10000, OccurredOn: day(10, 1)}},
	})
	if repStmt.RepID != "rep-1" {
		t.Errorf("statement rep = %q, want rep-1", repStmt.RepID)
	}

	tests := []struct {
		name    string
		input   CalculateInput
		wantErr error
	}{
		{
			"adjustment without reason",
			CalculateInput{Plan: plan, YearMonth: "2025-10", Adjustments: []Adjustment{{AmountCents: 100}}},
			ErrInvalidAdjustment,
		},
		{
			"transaction for another rep",
			CalculateInput{
				Plan:         Plan{ID: "p1", RepID: "rep-1", ValidFrom: "2025-01", IVAMode: IVANone},
				YearMonth:    "2025-10",
				Transactions: []Transaction{{RepID: "rep-2", GrossCents: 100, OccurredOn: day(10, 1)}},
			},
			ErrRepMismatch,
		},
		{
			"invalid period",
			CalculateInput{Plan: plan, YearMonth: "2025-13"},
			ErrInvalidYearMonth,
		},
		{
			"transaction for another rep than the input rep",
			CalculateInput{
				Plan: plan, YearMonth: "2025-10", RepID: "rep-1",
				Transactions: []Transaction{{RepID: "rep-2", GrossCents: 100, OccurredOn: day(10, 1)}},
			},
			ErrRepMismatch,
		},
		{
			"negative total rate via promo",
			CalculateInput{
				Plan: Plan{
					ID: "p1", ValidFrom: "2025-01", IVAMode: IVANone, DefaultRateBps: 100,
					Promos: []Promo{{PaymentMethod: "card", ExtraBps: -500}},
				},
				YearMonth:    "2025-10",
				Transactions: []Transaction{{PaymentMethod: "card", GrossCents: 10000, OccurredOn: day(10, 1)}},
			},
			ErrInvalidPlan,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Calculate(tt.input); !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
