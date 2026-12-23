package commission

import (
	"errors"
	"fmt"
	"strings"
)

type IVAMode string

const (
	IVAIncluded IVAMode = "included"
	IVAExcluded IVAMode = "excluded"
	IVANone     IVAMode = "none"
)

var ErrInvalidPlan = errors.New("commission: invalid plan")

var ErrNoActivePlan = errors.New("commission: no active plan")

var ErrAmbiguousPlan = errors.New("commission: ambiguous active plan")

type RateRule struct {
	PaymentMethod string
	Category      string
	RateBps       int
	SplitBps      *int
}

type Promo struct {
	PaymentMethod string
	Category      string
	ExtraBps      int
	StartDate     string
	EndDate       string
}

type Plan struct {
	ID             string
	RepID          string
	ValidFrom      string
	IVAMode        IVAMode
	IVARateBps     int
	SplitBps       *int
	DefaultRateBps int
	RateRules      []RateRule
	Promos         []Promo
}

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

func (p Plan) effectiveSplit() int {
	if p.SplitBps == nil {
		return bpsDenominator
	}
	return *p.SplitBps
}

func ResolvePlan(plans []Plan, yearMonth, repID string) (Plan, error) {
	if err := ValidateYearMonth(yearMonth); err != nil {
		return Plan{}, err
	}
	repID = strings.TrimSpace(repID)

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
