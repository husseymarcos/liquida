package commission

import (
	"slices"
	"strings"

	"app/internal/names"
)

// rateBook answers which rate and promos of a plan apply to a sale.
type rateBook struct {
	plan            Plan
	ruleCategories  names.Index
	ruleMethods     names.Index
	promoCategories names.Index
	promoMethods    names.Index
}

func newRateBook(plan Plan) rateBook {
	ruleCategories := make([]string, len(plan.RateRules))
	ruleMethods := make([]string, len(plan.RateRules))
	for i, rule := range plan.RateRules {
		ruleCategories[i], ruleMethods[i] = rule.Category, rule.PaymentMethod
	}
	promoCategories := make([]string, len(plan.Promos))
	promoMethods := make([]string, len(plan.Promos))
	for i, promo := range plan.Promos {
		promoCategories[i], promoMethods[i] = promo.Category, promo.PaymentMethod
	}
	return rateBook{
		plan:            plan,
		ruleCategories:  names.NewIndex(ruleCategories),
		ruleMethods:     names.NewIndex(ruleMethods),
		promoCategories: names.NewIndex(promoCategories),
		promoMethods:    names.NewIndex(promoMethods),
	}
}

func (b rateBook) rate(category, paymentMethod string) (rateBps int, split *int) {
	sameCategory := b.ruleCategories.Find(category)
	sameMethod := b.ruleMethods.Find(paymentMethod)
	bestTier := 0
	rateBps = b.plan.DefaultRateBps
	for i, rule := range b.plan.RateRules {
		if !applies(rule.Category, sameCategory, i) || !applies(rule.PaymentMethod, sameMethod, i) {
			continue
		}
		if tier := rule.tier(); tier > bestTier {
			bestTier = tier
			rateBps = rule.RateBps
			split = rule.SplitBps
		}
	}
	return rateBps, split
}

func (b rateBook) promoBps(category, paymentMethod, date string) int {
	sameCategory := b.promoCategories.Find(category)
	sameMethod := b.promoMethods.Find(paymentMethod)
	total := 0
	for i, promo := range b.plan.Promos {
		if !applies(promo.Category, sameCategory, i) || !applies(promo.PaymentMethod, sameMethod, i) {
			continue
		}
		if promo.StartDate != "" && date < promo.StartDate {
			continue
		}
		if promo.EndDate != "" && date > promo.EndDate {
			continue
		}
		total += promo.ExtraBps
	}
	return total
}

func applies(condition string, matches []int, i int) bool {
	return strings.TrimSpace(condition) == "" || slices.Contains(matches, i)
}

func (rule RateRule) tier() int {
	switch {
	case strings.TrimSpace(rule.PaymentMethod) != "" && strings.TrimSpace(rule.Category) != "":
		return 3
	case strings.TrimSpace(rule.Category) != "":
		return 2
	default:
		return 1
	}
}
