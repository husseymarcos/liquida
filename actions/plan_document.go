package actions

import (
	"strconv"

	"app/internal/commission"
	"app/models"
)

func EnginePlan(plan models.CommissionPlan) commission.Plan {
	rules := plan.RulesJSON.V
	split := plan.SplitBps
	engine := commission.Plan{
		ID:             strconv.FormatInt(plan.ID, 10),
		ValidFrom:      plan.ValidFrom,
		IVAMode:        commission.IVAMode(plan.IvaMode),
		IVARateBps:     plan.IvaRateBps,
		SplitBps:       &split,
		DefaultRateBps: rules.DefaultRateBps,
	}
	if plan.RepID != nil {
		engine.RepID = strconv.FormatInt(*plan.RepID, 10)
	}
	for _, rule := range rules.RateRules {
		engine.RateRules = append(engine.RateRules, commission.RateRule{
			PaymentMethod: rule.PaymentMethod,
			Category:      rule.Category,
			RateBps:       rule.RateBps,
			SplitBps:      rule.SplitBps,
		})
	}
	for _, promo := range rules.Promos {
		engine.Promos = append(engine.Promos, commission.Promo{
			PaymentMethod: promo.PaymentMethod,
			Category:      promo.Category,
			ExtraBps:      promo.ExtraBps,
			StartDate:     promo.StartDate,
			EndDate:       promo.EndDate,
		})
	}
	return engine
}
