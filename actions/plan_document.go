package actions

import (
	"encoding/json"
	"strconv"

	"go.laravel.com/db"

	"app/internal/commission"
	"app/models"
)

type PlanRateRule struct {
	PaymentMethod string `json:"payment_method"`
	Category      string `json:"category"`
	RateBps       int    `json:"rate_bps"`
	SplitBps      *int   `json:"split_bps"`
}

type PlanPromo struct {
	PaymentMethod string `json:"payment_method"`
	Category      string `json:"category"`
	ExtraBps      int    `json:"extra_bps"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
}

type PlanRules struct {
	DefaultRateBps int            `json:"default_rate_bps"`
	RateRules      []PlanRateRule `json:"rate_rules"`
	Promos         []PlanPromo    `json:"promos"`
}

func (r PlanRules) normalized() PlanRules {
	if r.RateRules == nil {
		r.RateRules = []PlanRateRule{}
	}
	if r.Promos == nil {
		r.Promos = []PlanPromo{}
	}
	return r
}

func ReadPlanRules(stored db.JSON[map[string]any]) PlanRules {
	var rules PlanRules
	if raw, err := json.Marshal(stored.V); err == nil {
		if err := json.Unmarshal(raw, &rules); err != nil {
			rules = PlanRules{}
		}
	}
	return rules.normalized()
}

func (r PlanRules) JSON() (db.JSON[map[string]any], error) {
	raw, err := json.Marshal(r.normalized())
	if err != nil {
		return db.JSON[map[string]any]{}, err
	}
	var asMap map[string]any
	if err := json.Unmarshal(raw, &asMap); err != nil {
		return db.JSON[map[string]any]{}, err
	}
	return db.NewJSON(asMap), nil
}

func EnginePlan(plan models.CommissionPlan) commission.Plan {
	rules := ReadPlanRules(plan.RulesJSON)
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
