package plans

import (
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/shared"
	"app/models"
)

// RateRuleInput is one scoped rate: a payment method and/or a category
// with its commission rate, optionally overriding the plan split.
type RateRuleInput struct {
	PaymentMethod string `json:"payment_method"`
	Category      string `json:"category"`
	RateBps       int    `json:"rate_bps"`
	SplitBps      *int   `json:"split_bps"`
}

func (f *RateRuleInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaymentMethod, rule.Max(255)).Label("método de pago"),
		rule.Field(&f.Category, rule.Max(255)).Label("categoría"),
		rule.Field(&f.RateBps, rule.Required, rule.Min(0), rule.Max(10000)).Label("tasa"),
		rule.Field(&f.SplitBps, rule.Min(0), rule.Max(10000)).Label("reparto"),
	)
}

// PromoInput is an additive bonus rate over an optional date range.
type PromoInput struct {
	PaymentMethod string `json:"payment_method"`
	Category      string `json:"category"`
	ExtraBps      int    `json:"extra_bps"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
}

func (f *PromoInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PaymentMethod, rule.Max(255)).Label("método de pago"),
		rule.Field(&f.Category, rule.Max(255)).Label("categoría"),
		rule.Field(&f.ExtraBps, rule.Required, rule.Min(0), rule.Max(10000)).Label("extra"),
		rule.Field(&f.StartDate, rule.Date).Label("fecha de inicio"),
		rule.Field(&f.EndDate, rule.Date).Label("fecha de fin"),
	)
}

// PlanForm is the create/edit form for an effective-dated plan. A nil
// RepID means the workspace-default plan.
type PlanForm struct {
	Name           string          `json:"name"`
	RepID          *int64          `json:"rep_id"`
	ValidFrom      string          `json:"valid_from"`
	IvaMode        models.IvaMode  `json:"iva_mode"`
	IvaRateBps     int             `json:"iva_rate_bps"`
	SplitBps       int             `json:"split_bps"`
	DefaultRateBps int             `json:"default_rate_bps"`
	RateRules      []RateRuleInput `json:"rate_rules"`
	Promos         []PromoInput    `json:"promos"`
}

func (PlanForm) Authorize(r *web.Request) error {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return err
	}

	if r.PathValue("plan") == "" {
		return auth.Authorize(r, models.CreateCommissionPlan(workspace.ID))
	}

	plan, err := model.FromRoute[models.CommissionPlan](r, "plan")
	if err != nil {
		return err
	}
	if plan.WorkspaceID != workspace.ID {
		return auth.DenyAsNotFound()
	}

	return auth.Authorize(r, models.UpdateCommissionPlan(&plan))
}

func (f *PlanForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)).Label("nombre"),
		rule.Field(&f.ValidFrom,
			rule.Bail,
			rule.Required,
			rule.Regex(`^\d{4}-(0[1-9]|1[0-2])$`),
		).Label("vigente desde"),
		rule.Field(&f.IvaMode,
			rule.Required,
			rule.In(models.IvaIncluded, models.IvaExcluded, models.IvaNone),
		).Label("modo IVA"),
		rule.Field(&f.IvaRateBps,
			rule.Min(0),
			rule.Max(10000),
			rule.When(f.IvaMode == models.IvaExcluded, rule.Min(1)),
		).Label("tasa de IVA"),
		rule.Field(&f.SplitBps, rule.Required, rule.Min(0), rule.Max(10000)).Label("reparto"),
		rule.Field(&f.DefaultRateBps, rule.Required, rule.Min(0), rule.Max(10000)).Label("tasa predeterminada"),
		rule.Field(&f.RateRules, rule.Max(50)).Label("tasas por método o categoría"),
		rule.Field(&f.Promos, rule.Max(20)).Label("promociones"),
	)
}

// storedRules is the rules_json shape: everything about a plan that is
// not a dedicated column.
type storedRules struct {
	DefaultRateBps int             `json:"default_rate_bps"`
	RateRules      []RateRuleInput `json:"rate_rules"`
	Promos         []PromoInput    `json:"promos"`
}

func normalize(rules storedRules) storedRules {
	if rules.RateRules == nil {
		rules.RateRules = []RateRuleInput{}
	}
	if rules.Promos == nil {
		rules.Promos = []PromoInput{}
	}
	return rules
}

func toJSON(rules storedRules) (db.JSON[map[string]any], error) {
	raw, err := json.Marshal(normalize(rules))
	if err != nil {
		return db.JSON[map[string]any]{}, err
	}

	var asMap map[string]any
	if err := json.Unmarshal(raw, &asMap); err != nil {
		return db.JSON[map[string]any]{}, err
	}

	return db.NewJSON(asMap), nil
}

func fromJSON(stored db.JSON[map[string]any]) storedRules {
	raw, err := json.Marshal(stored.V)
	if err != nil {
		return normalize(storedRules{})
	}

	var rules storedRules
	if err := json.Unmarshal(raw, &rules); err != nil {
		return normalize(storedRules{})
	}

	return normalize(rules)
}

// planProp is the plan shape sent to Inertia pages, with rules_json
// unpacked into typed fields the form can bind directly.
type planProp struct {
	ID             int64           `json:"id"`
	Name           string          `json:"name"`
	RepID          *int64          `json:"rep_id"`
	RepName        *string         `json:"rep_name"`
	ValidFrom      string          `json:"valid_from"`
	IvaMode        models.IvaMode  `json:"iva_mode"`
	IvaRateBps     int             `json:"iva_rate_bps"`
	SplitBps       int             `json:"split_bps"`
	DefaultRateBps int             `json:"default_rate_bps"`
	RateRules      []RateRuleInput `json:"rate_rules"`
	Promos         []PromoInput    `json:"promos"`
}

func toProp(plan models.CommissionPlan) planProp {
	rules := fromJSON(plan.RulesJSON)

	prop := planProp{
		ID:             plan.ID,
		Name:           plan.Name,
		RepID:          plan.RepID,
		ValidFrom:      plan.ValidFrom,
		IvaMode:        plan.IvaMode,
		IvaRateBps:     plan.IvaRateBps,
		SplitBps:       plan.SplitBps,
		DefaultRateBps: rules.DefaultRateBps,
		RateRules:      rules.RateRules,
		Promos:         rules.Promos,
	}
	if plan.Rep != nil {
		name := plan.Rep.Name
		prop.RepName = &name
	}

	return prop
}

type repOption struct {
	ID     int64  `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

func repOptions(r *web.Request, workspaceID int64) ([]repOption, error) {
	reps, err := model.Query[models.Rep]().
		WhereEq("workspace_id", workspaceID).
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	options := make([]repOption, len(reps))
	for i, rep := range reps {
		options[i] = repOption{ID: rep.ID, Code: rep.Code, Name: rep.Name, Active: rep.Active}
	}

	return options, nil
}

func workspaceAndPlan(r *web.Request) (models.Workspace, models.CommissionPlan, *web.Response) {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return workspace, models.CommissionPlan{}, web.Fail(err)
	}

	plan, err := model.FromRoute[models.CommissionPlan](r, "plan")
	if err != nil {
		return workspace, plan, web.Fail(err)
	}
	if plan.WorkspaceID != workspace.ID {
		return workspace, plan, shared.NotFound()
	}

	return workspace, plan, nil
}

// checkPlanSemantics covers the rules field rules cannot express:
// a rate rule needs a dimension, promo dates must be ordered, the rep
// must belong to the workspace, and only one plan may cover a rep (or
// the workspace default) for a given valid_from.
func checkPlanSemantics(r *web.Request, workspace models.Workspace, form PlanForm, excludePlanID int64) *web.Response {
	var invalid validation.Errors

	for i, rateRule := range form.RateRules {
		if strings.TrimSpace(rateRule.PaymentMethod) == "" && strings.TrimSpace(rateRule.Category) == "" {
			invalid.Add(fmt.Sprintf("rate_rules.%d.payment_method", i), "Indicá un método de pago o una categoría, o usá la tasa predeterminada.")
			invalid.Add(fmt.Sprintf("rate_rules.%d.category", i), "Indicá un método de pago o una categoría, o usá la tasa predeterminada.")
		}
	}
	for i, promo := range form.Promos {
		if promo.StartDate != "" && promo.EndDate != "" && promo.EndDate < promo.StartDate {
			invalid.Add(fmt.Sprintf("promos.%d.end_date", i), "La fecha de fin no puede ser anterior a la fecha de inicio.")
		}
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	if form.RepID != nil {
		owned, err := model.Query[models.Rep]().
			WhereEq("id", *form.RepID).
			WhereEq("workspace_id", workspace.ID).
			Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !owned {
			return web.Invalid("rep_id", "El vendedor seleccionado no pertenece a este espacio.")
		}
	}

	query := model.Query[models.CommissionPlan]().
		WhereEq("workspace_id", workspace.ID).
		WhereEq("valid_from", form.ValidFrom)
	if form.RepID == nil {
		query = query.WhereNull("rep_id")
	} else {
		query = query.WhereEq("rep_id", *form.RepID)
	}
	if excludePlanID != 0 {
		query = query.WhereNe("id", excludePlanID)
	}

	duplicate, err := query.Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if duplicate {
		return web.Invalid("valid_from", "Ya existe un plan para ese vendedor desde ese mes. Editá ese plan o elegí otro mes.")
	}

	return nil
}

func applyForm(plan *models.CommissionPlan, form PlanForm) error {
	rulesJSON, err := toJSON(storedRules{
		DefaultRateBps: form.DefaultRateBps,
		RateRules:      form.RateRules,
		Promos:         form.Promos,
	})
	if err != nil {
		return err
	}

	plan.Name = form.Name
	plan.RepID = form.RepID
	plan.ValidFrom = form.ValidFrom
	plan.IvaMode = form.IvaMode
	plan.IvaRateBps = form.IvaRateBps
	plan.SplitBps = form.SplitBps
	plan.RulesJSON = rulesJSON

	return nil
}

func Index(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewWorkspace(&workspace)); err != nil {
		return web.Fail(err)
	}

	plans, err := model.Query[models.CommissionPlan]().
		WhereEq("workspace_id", workspace.ID).
		With("rep").
		OrderBy("valid_from").
		OrderBy("name").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	canWrite, err := auth.Can(r, models.CreateCommissionPlan(workspace.ID))
	if err != nil {
		return web.Fail(err)
	}

	props := make([]planProp, len(plans))
	for i, plan := range plans {
		props[i] = toProp(plan)
	}

	return inertia.Render("Plans/Index", inertia.Props{
		"workspace": shared.Prop(workspace),
		"plans":     props,
		"canWrite":  canWrite,
	})
}

func Create(r *web.Request) *web.Response {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.CreateCommissionPlan(workspace.ID)); err != nil {
		return web.Fail(err)
	}

	reps, err := repOptions(r, workspace.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Plans/Create", inertia.Props{
		"workspace": shared.Prop(workspace),
		"reps":      reps,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PlanForm]()
	if err != nil {
		return web.Fail(err)
	}

	workspace, err := shared.Workspace(r)
	if err != nil {
		return web.Fail(err)
	}

	if resp := checkPlanSemantics(r, workspace, form, 0); resp != nil {
		return resp
	}

	plan := models.CommissionPlan{WorkspaceID: workspace.ID}
	if err := applyForm(&plan, form); err != nil {
		return web.Fail(err)
	}
	if err := model.Create(r, &plan); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Plan creado.")
	return web.RedirectRoute("workspaces.plans.index", "workspace", workspace.ID)
}

func Edit(r *web.Request) *web.Response {
	workspace, plan, resp := workspaceAndPlan(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.UpdateCommissionPlan(&plan)); err != nil {
		return web.Fail(err)
	}

	plan, err := model.Query[models.CommissionPlan]().
		WhereEq("id", plan.ID).
		With("rep").
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	reps, err := repOptions(r, workspace.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Plans/Edit", inertia.Props{
		"workspace": shared.Prop(workspace),
		"plan":      toProp(plan),
		"reps":      reps,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[PlanForm]()
	if err != nil {
		return web.Fail(err)
	}

	workspace, plan, resp := workspaceAndPlan(r)
	if resp != nil {
		return resp
	}

	if resp := checkPlanSemantics(r, workspace, form, plan.ID); resp != nil {
		return resp
	}

	if err := applyForm(&plan, form); err != nil {
		return web.Fail(err)
	}
	if err := model.Save(r, &plan); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Plan actualizado.")
	return web.RedirectRoute("workspaces.plans.index", "workspace", workspace.ID)
}

func Destroy(r *web.Request) *web.Response {
	workspace, plan, resp := workspaceAndPlan(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.DeleteCommissionPlan(&plan)); err != nil {
		return web.Fail(err)
	}

	referenced, err := model.Query[models.Statement]().WhereEq("plan_id", plan.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if referenced {
		return web.Fail(auth.Deny("Este plan ya se usó en una liquidación y no se puede eliminar."))
	}

	if err := model.Delete(r, &plan); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Plan eliminado.")
	return web.RedirectRoute("workspaces.plans.index", "workspace", workspace.ID)
}
