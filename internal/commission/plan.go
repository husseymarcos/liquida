package commission

import (
	"errors"
	"fmt"
	"strings"
)

// IVAMode describes how a plan's rates treat IVA (VAT).
type IVAMode string

const (
	// IVAIncluded means rates already include IVA: commissions are
	// calculated on the gross amount and statements show gross volume.
	IVAIncluded IVAMode = "included"
	// IVAExcluded means IVA is stripped from the gross amount first
	// (gross ÷ (1 + IVA rate), e.g. ÷ 1.21 at 21%) and commissions are
	// calculated on the net base.
	IVAExcluded IVAMode = "excluded"
	// IVANone means no IVA treatment: commissions are calculated on
	// the gross amount.
	IVANone IVAMode = "none"
)

// ErrInvalidPlan reports a structurally invalid commission plan.
var ErrInvalidPlan = errors.New("commission: invalid plan")

// ErrNoActivePlan reports that no plan is in effect for a period.
var ErrNoActivePlan = errors.New("commission: no active plan")

// ErrAmbiguousPlan reports two plans in the same tier with the same
// latest valid_from for a period.
var ErrAmbiguousPlan = errors.New("commission: ambiguous active plan")

// RateRule is a scoped commission rate. At least one of PaymentMethod or
// Category must be set (use Plan.DefaultRateBps for the flat rate); an
// empty dimension matches any value. SplitBps, when non-nil, overrides
// the plan split for lines matching this rule.
type RateRule struct {
	PaymentMethod string
	Category      string
	RateBps       int
	SplitBps      *int
}

// Promo is an additive bonus rate (for example an extra credit-card
// bonus) on a dimension over an inclusive date range. Empty dimensions
// match any value; empty StartDate/EndDate are unbounded. Multiple
// matching promos stack.
type Promo struct {
	PaymentMethod string
	Category      string
	ExtraBps      int
	StartDate     string // YYYY-MM-DD, inclusive; empty = unbounded
	EndDate       string // YYYY-MM-DD, inclusive; empty = unbounded
}

// Plan is an effective-dated commission plan. Calculating a period uses
// the latest plan whose ValidFrom (YYYY-MM) is <= the period, so a newer
// plan never rewrites earlier months.
type Plan struct {
	ID string
	// RepID scopes the plan to one rep. Empty means the workspace
	// default plan, used for reps without their own active plan.
	RepID     string
	ValidFrom string // YYYY-MM
	IVAMode   IVAMode
	// IVARateBps is the IVA rate in basis points (2100 = 21%). It is
	// required (and must be positive) only for IVAExcluded plans.
	IVARateBps int
	// SplitBps is the default rep share (*reparto*) in basis points.
	// Nil means 100% (10_000 bps) to the rep. A rule-level SplitBps
	// overrides it for matching lines.
	SplitBps *int
	// DefaultRateBps is the flat rate for lines matching no RateRule.
	DefaultRateBps int
	RateRules      []RateRule
	Promos         []Promo
}

// Validate checks the plan's structural invariants.
func (p Plan) Validate() error {
	if err := ValidateYearMonth(p.ValidFrom); err != nil {
		return fmt.Errorf("%w: valid_from: %w", ErrInvalidPlan, err)
	}
	switch p.IVAMode {
	case IVAIncluded, IVANone:
	case IVAExcluded:
		if p.IVARateBps <= 0 {
			return fmt.Errorf("%w: iva_rate_bps must be positive for excluded IVA mode", ErrInvalidPlan)
		}
	default:
		return fmt.Errorf("%w: unknown iva_mode %q", ErrInvalidPlan, p.IVAMode)
	}
	if p.IVARateBps < 0 {
		return fmt.Errorf("%w: iva_rate_bps must not be negative", ErrInvalidPlan)
	}
	if p.DefaultRateBps < 0 {
		return fmt.Errorf("%w: default_rate_bps must not be negative", ErrInvalidPlan)
	}
	if err := validateSplit(p.SplitBps, "split_bps"); err != nil {
		return err
	}
	for i, rule := range p.RateRules {
		if rule.RateBps < 0 {
			return fmt.Errorf("%w: rate_rules[%d].rate_bps must not be negative", ErrInvalidPlan, i)
		}
		if strings.TrimSpace(rule.PaymentMethod) == "" && strings.TrimSpace(rule.Category) == "" {
			return fmt.Errorf("%w: rate_rules[%d] needs a payment method or category (use the default rate for a flat rate)", ErrInvalidPlan, i)
		}
		if err := validateSplit(rule.SplitBps, fmt.Sprintf("rate_rules[%d].split_bps", i)); err != nil {
			return err
		}
	}
	for i, promo := range p.Promos {
		if err := promo.validate(); err != nil {
			return fmt.Errorf("%w: promos[%d]: %w", ErrInvalidPlan, i, err)
		}
	}
	return nil
}

func validateSplit(split *int, field string) error {
	if split != nil && (*split < 0 || *split > bpsDenominator) {
		return fmt.Errorf("%w: %s must be between 0 and 10000 bps", ErrInvalidPlan, field)
	}
	return nil
}

func (promo Promo) validate() error {
	for _, d := range []struct{ name, value string }{
		{"start_date", promo.StartDate},
		{"end_date", promo.EndDate},
	} {
		if d.value == "" {
			continue
		}
		if _, err := parseDate(d.value); err != nil {
			return fmt.Errorf("%s: %w", d.name, err)
		}
	}
	if promo.StartDate != "" && promo.EndDate != "" && promo.EndDate < promo.StartDate {
		return fmt.Errorf("end_date %q is before start_date %q", promo.EndDate, promo.StartDate)
	}
	return nil
}

// effectiveSplit returns the plan default split in bps.
func (p Plan) effectiveSplit() int {
	if p.SplitBps == nil {
		return bpsDenominator
	}
	return *p.SplitBps
}

// matches reports whether the promo applies to a line with the given
// dimensions on the given YYYY-MM-DD date.
func (promo Promo) matches(category, paymentMethod, date string) bool {
	if promo.PaymentMethod != "" && !equalFoldTrimmed(promo.PaymentMethod, paymentMethod) {
		return false
	}
	if promo.Category != "" && !equalFoldTrimmed(promo.Category, category) {
		return false
	}
	if promo.StartDate != "" && date < promo.StartDate {
		return false
	}
	if promo.EndDate != "" && date > promo.EndDate {
		return false
	}
	return true
}

// ResolvePlan picks the plan in effect for yearMonth (YYYY-MM): the
// latest plan with valid_from <= yearMonth so calculating consecutive
// months switches plans automatically at the boundary.
//
// A rep-scoped plan always overrides the workspace default for that rep,
// even when the default plan has a newer valid_from; the default applies
// only when the rep has no active plan of their own. An empty repID
// considers only workspace-default plans. Ties on valid_from within a
// tier are ambiguous and return ErrAmbiguousPlan.
func ResolvePlan(plans []Plan, yearMonth, repID string) (Plan, error) {
	if err := ValidateYearMonth(yearMonth); err != nil {
		return Plan{}, err
	}
	repID = strings.TrimSpace(repID)

	// Tiers in winning order: the rep's own plans, then (when a rep was
	// given) the workspace-default plans.
	tiers := []func(Plan) bool{
		func(p Plan) bool { return strings.TrimSpace(p.RepID) == repID },
	}
	if repID != "" {
		tiers = append(tiers, func(p Plan) bool { return strings.TrimSpace(p.RepID) == "" })
	}
	for _, inTier := range tiers {
		var best *Plan
		bestFrom := ""
		ambiguous := false
		for i := range plans {
			p := plans[i]
			if !inTier(p) {
				continue
			}
			if err := ValidateYearMonth(p.ValidFrom); err != nil {
				return Plan{}, fmt.Errorf("%w: plan %q: %w", ErrInvalidPlan, p.ID, err)
			}
			if p.ValidFrom > yearMonth {
				continue
			}
			switch {
			case best == nil || p.ValidFrom > bestFrom:
				candidate := p
				best = &candidate
				bestFrom = p.ValidFrom
				ambiguous = false
			case p.ValidFrom == bestFrom:
				ambiguous = true
			}
		}
		if ambiguous {
			return Plan{}, fmt.Errorf("%w: period %s has multiple plans valid_from %s", ErrAmbiguousPlan, yearMonth, bestFrom)
		}
		if best != nil {
			return *best, nil
		}
	}
	return Plan{}, fmt.Errorf("%w: period %s rep %q", ErrNoActivePlan, yearMonth, repID)
}

// resolveRate returns the commission rate for a line using the plan's
// documented precedence, most specific first:
//
//  1. a rule matching both payment method and category,
//  2. a rule matching only the category,
//  3. a rule matching only the payment method,
//  4. the plan default rate.
//
// Within a tier the first matching rule in the slice wins, so rule order
// is the tie-breaker. The returned split override is non-nil only when
// the winning rule sets one.
func (p Plan) resolveRate(category, paymentMethod string) (rateBps int, split *int) {
	matches := func(rule RateRule) bool {
		if strings.TrimSpace(rule.PaymentMethod) != "" && !equalFoldTrimmed(rule.PaymentMethod, paymentMethod) {
			return false
		}
		if strings.TrimSpace(rule.Category) != "" && !equalFoldTrimmed(rule.Category, category) {
			return false
		}
		return true
	}
	// Category-only (tier 2) outranks payment-method-only (tier 3), so
	// a category rule with specificity 1 beats a method rule with
	// specificity 1; rank category-only above method-only explicitly.
	bestRank := -1
	bestRate := p.DefaultRateBps
	for _, rule := range p.RateRules {
		if !matches(rule) {
			continue
		}
		// Ranks: both dimensions=3, category-only=2, method-only=1.
		var rank int
		switch {
		case strings.TrimSpace(rule.PaymentMethod) != "" && strings.TrimSpace(rule.Category) != "":
			rank = 3
		case strings.TrimSpace(rule.Category) != "":
			rank = 2
		default:
			rank = 1
		}
		if rank > bestRank {
			bestRank = rank
			bestRate = rule.RateBps
			split = rule.SplitBps
		}
	}
	return bestRate, split
}

// promoBps sums the extra bps of every promo applying to a line.
func (p Plan) promoBps(category, paymentMethod, date string) int {
	total := 0
	for _, promo := range p.Promos {
		if promo.matches(category, paymentMethod, date) {
			total += promo.ExtraBps
		}
	}
	return total
}
