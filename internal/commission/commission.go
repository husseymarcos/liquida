package commission

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

type SourceKind string

const (
	SourcePrimarySales       SourceKind = "primary_sales"
	SourceSecondaryTransfers SourceKind = "secondary_transfers"
)

type Transaction struct {
	Ref           string
	RepID         string
	ClientName    string
	Category      string
	PaymentMethod string
	GrossCents    int64
	OccurredOn    time.Time
	SourceKind    SourceKind
}

type Adjustment struct {
	RepID       string
	AmountCents int64
	Reason      string
}

var ErrInvalidAdjustment = errors.New("commission: invalid adjustment")

var ErrRepMismatch = errors.New("commission: rep mismatch")

type Line struct {
	TransactionRef  string
	RepID           string
	ClientName      string
	Category        string
	Unclassified    bool
	PaymentMethod   string
	SourceKind      SourceKind
	OccurredOn      time.Time
	GrossCents      int64
	BaseCents       int64
	RateBps         int
	PromoBps        int
	SplitBps        int
	CommissionCents int64
}

type GroupSubtotal struct {
	Category        string
	PaymentMethod   string
	LineCount       int
	GrossCents      int64
	BaseCents       int64
	CommissionCents int64
}

type Statement struct {
	RepID             string
	PlanID            string
	YearMonth         string
	IVAMode           IVAMode
	Lines             []Line
	Groups            []GroupSubtotal
	GrossVolumeCents  int64
	BaseVolumeCents   int64
	CommissionCents   int64
	Adjustments       []Adjustment
	AdjustmentsCents  int64
	NetPayoutCents    int64
	UnclassifiedCount int
}

type CalculateInput struct {
	Plan         Plan
	YearMonth    string
	RepID        string
	Transactions []Transaction
	Adjustments  []Adjustment
}

func Calculate(input CalculateInput) (Statement, error) {
	plan := input.Plan
	if err := plan.Validate(); err != nil {
		return Statement{}, err
	}
	if err := ValidateYearMonth(input.YearMonth); err != nil {
		return Statement{}, err
	}
	if plan.ValidFrom > input.YearMonth {
		return Statement{}, fmt.Errorf("%w: plan valid_from %s is after period %s; resolve the plan in effect for the period first", ErrInvalidPlan, plan.ValidFrom, input.YearMonth)
	}
	repID := strings.TrimSpace(input.RepID)
	if repID == "" {
		repID = strings.TrimSpace(plan.RepID)
	} else if err := checkRep(plan.RepID, repID, "statement"); err != nil {
		return Statement{}, err
	}
	for i, adj := range input.Adjustments {
		if strings.TrimSpace(adj.Reason) == "" {
			return Statement{}, fmt.Errorf("%w: adjustments[%d] has no reason", ErrInvalidAdjustment, i)
		}
		if err := checkRep(repID, adj.RepID, "adjustment"); err != nil {
			return Statement{}, err
		}
	}

	stmt := Statement{
		RepID:     repID,
		PlanID:    plan.ID,
		YearMonth: input.YearMonth,
		IVAMode:   plan.IVAMode,
	}
	rates := newRateBook(plan)
	groupIndex := map[string]int{}
	var order []GroupSubtotal

	for _, tx := range input.Transactions {
		if err := checkRep(repID, tx.RepID, "transaction"); err != nil {
			return Statement{}, err
		}
		category := strings.TrimSpace(tx.Category)
		if category == "" {
			category = UnclassifiedCategory
		}
		unclassified := strings.EqualFold(strings.TrimSpace(category), UnclassifiedCategory)

		rateBps, splitOverride := rates.rate(category, tx.PaymentMethod)
		splitBps := plan.effectiveSplit()
		if splitOverride != nil {
			splitBps = *splitOverride
		}
		date := tx.OccurredOn.Format("2006-01-02")
		promoBps := rates.promoBps(category, tx.PaymentMethod, date)
		if rateBps+promoBps < 0 {
			return Statement{}, fmt.Errorf("%w: rate %d bps + promo %d bps is negative for transaction %q", ErrInvalidPlan, rateBps, promoBps, tx.Ref)
		}

		base := tx.GrossCents
		if plan.IVAMode == IVAExcluded {
			base = stripIVA(tx.GrossCents, plan.IVARateBps)
		}
		commission := applyRateAndSplit(base, rateBps+promoBps, splitBps)

		line := Line{
			TransactionRef:  tx.Ref,
			RepID:           tx.RepID,
			ClientName:      tx.ClientName,
			Category:        category,
			Unclassified:    unclassified,
			PaymentMethod:   tx.PaymentMethod,
			SourceKind:      tx.SourceKind,
			OccurredOn:      tx.OccurredOn,
			GrossCents:      tx.GrossCents,
			BaseCents:       base,
			RateBps:         rateBps,
			PromoBps:        promoBps,
			SplitBps:        splitBps,
			CommissionCents: commission,
		}
		stmt.Lines = append(stmt.Lines, line)
		stmt.GrossVolumeCents += tx.GrossCents
		stmt.BaseVolumeCents += base
		stmt.CommissionCents += commission
		if unclassified {
			stmt.UnclassifiedCount++
		}

		key := category + "\x00" + tx.PaymentMethod
		idx, ok := groupIndex[key]
		if !ok {
			idx = len(order)
			groupIndex[key] = idx
			order = append(order, GroupSubtotal{Category: category, PaymentMethod: tx.PaymentMethod})
		}
		order[idx].LineCount++
		order[idx].GrossCents += tx.GrossCents
		order[idx].BaseCents += base
		order[idx].CommissionCents += commission
	}
	sort.Slice(order, func(i, j int) bool {
		if order[i].Category != order[j].Category {
			return order[i].Category < order[j].Category
		}
		return order[i].PaymentMethod < order[j].PaymentMethod
	})
	stmt.Groups = order

	stmt.Adjustments = append(stmt.Adjustments, input.Adjustments...)
	for _, adj := range input.Adjustments {
		stmt.AdjustmentsCents += adj.AmountCents
	}
	stmt.NetPayoutCents = stmt.CommissionCents + stmt.AdjustmentsCents
	return stmt, nil
}

func checkRep(expectedRepID, otherRepID, what string) error {
	expectedRepID = strings.TrimSpace(expectedRepID)
	otherRepID = strings.TrimSpace(otherRepID)
	if expectedRepID != "" && otherRepID != "" && expectedRepID != otherRepID {
		return fmt.Errorf("%w: %s rep %q does not match expected rep %q", ErrRepMismatch, what, otherRepID, expectedRepID)
	}
	return nil
}
