package actions

import (
	"encoding/json"
	"strconv"

	"go.laravel.com/db"

	"app/internal/commission"
	"app/models"
)

// PlanRateRule is one scoped rate in a plan's rules document: a payment
// method and/or a category with its rate, optionally overriding the
// plan split.
type PlanRateRule struct {
	PaymentMethod string `json:"payment_method"`
	Category      string `json:"category"`
	RateBps       int    `json:"rate_bps"`
	SplitBps      *int   `json:"split_bps"`
}

// PlanPromo is an additive bonus rate over an optional date range.
type PlanPromo struct {
	PaymentMethod string `json:"payment_method"`
	Category      string `json:"category"`
	ExtraBps      int    `json:"extra_bps"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
}

// PlanRules is the rules_json document of a commission plan: everything
// about a plan that is not a dedicated column. Its slices are never nil.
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

// ReadPlanRules parses a stored rules document. An unreadable document
// reads as empty.
func ReadPlanRules(stored db.JSON[map[string]any]) PlanRules {
	var rules PlanRules
	if raw, err := json.Marshal(stored.V); err == nil {
		if err := json.Unmarshal(raw, &rules); err != nil {
			rules = PlanRules{}
		}
	}
	return rules.normalized()
}

// JSON encodes the rules document for the rules_json column.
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

// EnginePlan translates a stored plan into the engine's plan. Saving a
// plan validates this same value, so every stored plan calculates.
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
