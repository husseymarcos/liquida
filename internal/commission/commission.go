package commission

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// SourceKind distinguishes the primary sales/production export from the
// optional secondary transfers/collections export.
type SourceKind string

const (
	SourcePrimarySales       SourceKind = "primary_sales"
	SourceSecondaryTransfers SourceKind = "secondary_transfers"
)

// Transaction is one commissionable (or credit-note) row from an import.
// GrossCents is signed: returns and credit notes are negative.
type Transaction struct {
	// Ref is the caller's external reference, carried onto the line
	// for audit traceability.
	Ref string
	// RepID may be empty; when both the transaction and the plan name
	// a rep they must agree (a Statement covers one rep).
	RepID         string
	ClientName    string
	Category      string // pre-resolved category; empty = resolve from ClientName
	PaymentMethod string
	GrossCents    int64
	OccurredOn    time.Time
	SourceKind    SourceKind // empty is treated as primary sales
}

// Adjustment is a manual signed one-off line item (advance, clawback,
// bonus). Reason is required so every cent of a payout stays explainable.
type Adjustment struct {
	RepID       string
	AmountCents int64
	Reason      string
}

// ErrInvalidAdjustment reports a manual adjustment without a reason.
var ErrInvalidAdjustment = errors.New("commission: invalid adjustment")

// ErrRepMismatch reports a transaction or adjustment belonging to a
// different rep than the plan being calculated.
var ErrRepMismatch = errors.New("commission: rep mismatch")

// Line is one calculated, auditable statement line. Its commission can
// be reproduced exactly from BaseCents, RateBps, PromoBps and SplitBps:
//
//	commission = round(base * (rate + promo) * split / 10_000^2)
type Line struct {
	TransactionRef string
	RepID          string
	ClientName     string
	Category       string
	Unclassified   bool
	PaymentMethod  string
	SourceKind     SourceKind
	OccurredOn     time.Time
	// GrossCents is the transaction amount as imported.
	GrossCents int64
	// BaseCents is the amount the rate applies to: the gross amount,
	// or the net-of-IVA amount under the excluded IVA mode.
	BaseCents       int64
	RateBps         int
	PromoBps        int
	SplitBps        int
	CommissionCents int64
}

// GroupSubtotal aggregates lines sharing a category and payment method.
type GroupSubtotal struct {
	Category      string
	PaymentMethod string
	LineCount     int
	GrossCents    int64
	BaseCents     int64
	// CommissionCents is the sum of the group's line commissions. The
	// sum over all groups must equal the sum over all lines.
	CommissionCents int64
}

// Statement is the calculated snapshot for one rep and period. It is a
// value snapshot: later plan edits cannot change it.
type Statement struct {
	RepID     string
	PlanID    string
	YearMonth string
	IVAMode   IVAMode
	Lines     []Line
	// Groups are sorted by category, then payment method.
	Groups []GroupSubtotal
	// GrossVolumeCents sums the imported gross amounts.
	GrossVolumeCents int64
	// BaseVolumeCents sums the rate bases (net of IVA when excluded).
	BaseVolumeCents int64
	// CommissionCents sums the line commissions, before adjustments.
	CommissionCents int64
	Adjustments     []Adjustment
	// AdjustmentsCents is the signed sum of manual adjustments.
	AdjustmentsCents int64
	// NetPayoutCents = CommissionCents + AdjustmentsCents.
	NetPayoutCents    int64
	UnclassifiedCount int
}

// CalculateInput bundles everything needed to calculate one statement.
type CalculateInput struct {
	Plan      Plan
	YearMonth string // YYYY-MM, must be >= Plan.ValidFrom
	// RepID names the rep the statement is for. It may be left empty
	// when Plan.RepID names the rep (or for a company-wide statement
	// under a workspace-default plan, where each line keeps its own
	// rep). When set it must agree with Plan.RepID and with every
	// transaction/adjustment rep.
	RepID        string
	Transactions []Transaction
	Adjustments  []Adjustment
	// Categorizer resolves categories for transactions without a
	// pre-resolved Category. Nil leaves every such line unclassified.
	Categorizer *Categorizer
}

// Calculate computes a statement for one rep and period.
//
// Per line: the category is resolved (exact, then ordered
// contains/regex, then Unclassified), the rate is resolved by the
// precedence documented on Plan.resolveRate, matching promos add their
// bonus bps, the IVA mode derives the base (excluded strips IVA), and
// the commission is round(base * (rate + promo) * split / 10_000^2).
// Unclassified lines still calculate, at the rate their payment method
// or the default provides, and are flagged for the inbox. Manual
// adjustments are added after the line total, never inside it, so the
// reconciliation invariant (lines == groups == commission total) stays
// independent of adjustments.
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
	groupIndex := map[string]int{}
	var order []GroupSubtotal

	for _, tx := range input.Transactions {
		if err := checkRep(repID, tx.RepID, "transaction"); err != nil {
			return Statement{}, err
		}
		category := resolveCategory(tx, input.Categorizer)
		unclassified := strings.EqualFold(strings.TrimSpace(category), UnclassifiedCategory)

		rateBps, splitOverride := plan.resolveRate(category, tx.PaymentMethod)
		splitBps := plan.effectiveSplit()
		if splitOverride != nil {
			splitBps = *splitOverride
		}
		date := tx.OccurredOn.Format("2006-01-02")
		promoBps := plan.promoBps(category, tx.PaymentMethod, date)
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

func resolveCategory(tx Transaction, c *Categorizer) string {
	if strings.TrimSpace(tx.Category) != "" {
		return strings.TrimSpace(tx.Category)
	}
	category, _ := c.Categorize(tx.ClientName)
	return category
}
