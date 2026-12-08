package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func planFormValues(overrides url.Values) url.Values {
	values := url.Values{
		"name":             {"Plan general"},
		"valid_from":       {"2026-11"},
		"iva_mode":         {"none"},
		"iva_rate_bps":     {"0"},
		"split_bps":        {"10000"},
		"default_rate_bps": {"400"},
	}
	for key, vals := range overrides {
		if len(vals) == 0 {
			delete(values, key)
		} else {
			values[key] = vals
		}
	}
	return values
}

func TestPlansIndexListsOwnWorkspacePlans(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	foreign := buildAdminWorkspace(t, client)

	rep := client.Create(factories.Rep.For("workspace", own.workspace), func(r *models.Rep) {
		r.Name = "Ana"
	})
	client.Create(factories.CommissionPlan.For("workspace", own.workspace), func(p *models.CommissionPlan) {
		p.RepID = &rep.ID
		p.Name = "Plan de Ana"
		p.ValidFrom = "2026-10"
		p.SplitBps = 9000
		p.RulesJSON = db.NewJSON(map[string]any{
			"default_rate_bps": float64(500),
			"rate_rules": []any{
				map[string]any{"payment_method": "Tarjeta", "category": "", "rate_bps": float64(600), "split_bps": nil},
			},
			"promos": []any{},
		})
	})
	client.Create(factories.CommissionPlan.For("workspace", foreign.workspace), func(p *models.CommissionPlan) {
		p.Name = "Plan ajeno"
		p.ValidFrom = "2026-01"
	})

	client.ActingAs(&own.owner).
		Get(workspaceURL(own.workspace.ID, "/plans")).
		AssertOK().
		AssertInertia("Plans/Index").
		AssertProp("canWrite", true).
		AssertProp("plans.0.name", "Plan de Ana").
		AssertProp("plans.0.rep_name", "Ana").
		AssertProp("plans.0.valid_from", "2026-10").
		AssertProp("plans.0.split_bps", 9000).
		AssertProp("plans.0.default_rate_bps", 500).
		AssertPropMissing("plans.1")
}

func TestUsersCanCreateAPlanWithRulesAndPromos(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	rep := client.Create(factories.Rep.For("workspace", own.workspace))

	values := planFormValues(url.Values{
		"name":                          {"Plan noviembre"},
		"rep_id":                        {strconv.FormatInt(rep.ID, 10)},
		"iva_mode":                      {"excluded"},
		"iva_rate_bps":                  {"2100"},
		"split_bps":                     {"9000"},
		"default_rate_bps":              {"400"},
		"rate_rules[0][payment_method]": {"Tarjeta"},
		"rate_rules[0][rate_bps]":       {"600"},
		"promos[0][payment_method]":     {"Tarjeta"},
		"promos[0][extra_bps]":          {"100"},
		"promos[0][start_date]":         {"2026-11-01"},
		"promos[0][end_date]":           {"2026-11-30"},
	})

	client.ActingAs(&own.owner).
		Post(workspaceURL(own.workspace.ID, "/plans"), values).
		AssertRedirect(workspaceURL(own.workspace.ID, "/plans")).
		AssertFlash("toast", "Plan creado.")

	client.AssertDatabaseHas("commission_plans", db.Values{
		"workspace_id": own.workspace.ID,
		"rep_id":       rep.ID,
		"name":         "Plan noviembre",
		"valid_from":   "2026-11",
		"iva_mode":     "excluded",
		"iva_rate_bps": 2100,
		"split_bps":    9000,
	})

	plan, err := model.Query[models.CommissionPlan]().
		WhereEq("workspace_id", own.workspace.ID).
		WhereEq("valid_from", "2026-11").
		First(client.Context())
	if err != nil {
		t.Fatalf("load created plan: %v", err)
	}
	if got := plan.RulesJSON.V["default_rate_bps"]; got != float64(400) {
		t.Errorf("rules_json default_rate_bps = %v, want 400", got)
	}
	rules, ok := plan.RulesJSON.V["rate_rules"].([]any)
	if !ok || len(rules) != 1 {
		t.Fatalf("rules_json rate_rules = %v, want 1 rule", plan.RulesJSON.V["rate_rules"])
	}
	promos, ok := plan.RulesJSON.V["promos"].([]any)
	if !ok || len(promos) != 1 {
		t.Fatalf("rules_json promos = %v, want 1 promo", plan.RulesJSON.V["promos"])
	}
}

func TestPlanValidationErrors(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	foreign := buildAdminWorkspace(t, client)
	rep := client.Create(factories.Rep.For("workspace", own.workspace))
	foreignRep := client.Create(factories.Rep.For("workspace", foreign.workspace))
	client.Create(factories.CommissionPlan.For("workspace", own.workspace), func(p *models.CommissionPlan) {
		p.RepID = &rep.ID
		p.ValidFrom = "2026-11"
	})

	storeURL := workspaceURL(own.workspace.ID, "/plans")
	createURL := workspaceURL(own.workspace.ID, "/plans/create")

	cases := []struct {
		name      string
		overrides url.Values
		field     string
	}{
		{
			name:      "invalid valid_from month",
			overrides: url.Values{"valid_from": {"2026-13"}},
			field:     "valid_from",
		},
		{
			name:      "excluded IVA without rate",
			overrides: url.Values{"iva_mode": {"excluded"}, "iva_rate_bps": {"0"}, "valid_from": {"2026-12"}},
			field:     "iva_rate_bps",
		},
		{
			name:      "split over 100 percent",
			overrides: url.Values{"split_bps": {"10001"}, "valid_from": {"2026-12"}},
			field:     "split_bps",
		},
		{
			name: "duplicate rep plan for same month",
			overrides: url.Values{
				"valid_from": {"2026-11"},
				"rep_id":     {strconv.FormatInt(rep.ID, 10)},
			},
			field: "valid_from",
		},
		{
			name: "rep from another workspace",
			overrides: url.Values{
				"valid_from": {"2026-12"},
				"rep_id":     {strconv.FormatInt(foreignRep.ID, 10)},
			},
			field: "rep_id",
		},
		{
			name: "rate rule without a dimension",
			overrides: url.Values{
				"valid_from":              {"2026-12"},
				"rate_rules[0][rate_bps]": {"600"},
			},
			field: "rate_rules.0.payment_method",
		},
		{
			name: "promo end before start",
			overrides: url.Values{
				"valid_from":            {"2026-12"},
				"promos[0][extra_bps]":  {"100"},
				"promos[0][start_date]": {"2026-12-10"},
				"promos[0][end_date]":   {"2026-12-01"},
			},
			field: "promos.0.end_date",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client.ActingAs(&own.owner).
				From(createURL).
				Post(storeURL, planFormValues(tc.overrides)).
				AssertRedirectBackWithErrors(tc.field).
				AssertInvalid(tc.field)
		})
	}

	// Only the pre-existing factory plan remains: every invalid case was rejected.
	client.AssertDatabaseCount("commission_plans", 1)
}

func TestNewerPlanNeverMutatesClosedPeriod(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	rep := client.Create(factories.Rep.For("workspace", own.workspace))

	planV1 := client.Create(factories.CommissionPlan.For("workspace", own.workspace), func(p *models.CommissionPlan) {
		p.RepID = &rep.ID
		p.Name = "Plan octubre"
		p.ValidFrom = "2026-10"
		p.SplitBps = 10000
	})
	closedAt := time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC)
	period := client.Create(factories.Period.For("workspace", own.workspace), func(p *models.Period) {
		p.YearMonth = "2026-10"
		p.Status = models.PeriodClosed
		p.ClosedAt = &closedAt
	})
	statement := client.Create(factories.Statement.For("workspace", own.workspace).For("period", period).For("rep", rep), func(s *models.Statement) {
		s.PlanID = &planV1.ID
		s.GrossVolumeCents = 1000000
		s.CommissionCents = 41234
		s.AdjustmentsCents = 0
		s.NetPayoutCents = 41234
		s.Status = models.StatementFinal
	})

	// Add a newer plan for the same rep.
	client.ActingAs(&own.owner).
		Post(workspaceURL(own.workspace.ID, "/plans"), planFormValues(url.Values{
			"name":       {"Plan noviembre"},
			"rep_id":     {strconv.FormatInt(rep.ID, 10)},
			"valid_from": {"2026-11"},
		})).
		AssertRedirect(workspaceURL(own.workspace.ID, "/plans"))

	// Edit the October plan's split and name.
	client.ActingAs(&own.owner).
		Patch(workspaceURL(own.workspace.ID, fmt.Sprintf("/plans/%d", planV1.ID)), planFormValues(url.Values{
			"name":       {"Plan octubre (corregido)"},
			"rep_id":     {strconv.FormatInt(rep.ID, 10)},
			"valid_from": {"2026-10"},
			"split_bps":  {"8000"},
		})).
		AssertRedirect(workspaceURL(own.workspace.ID, "/plans"))

	statementAfter, err := model.Find[models.Statement](client.Context(), statement.ID)
	if err != nil {
		t.Fatalf("load statement: %v", err)
	}
	if statementAfter.PlanID == nil || *statementAfter.PlanID != planV1.ID {
		t.Errorf("statement plan changed: %v, want %d", statementAfter.PlanID, planV1.ID)
	}
	if statementAfter.CommissionCents != 41234 || statementAfter.NetPayoutCents != 41234 || statementAfter.GrossVolumeCents != 1000000 {
		t.Errorf("statement amounts mutated: gross=%d commission=%d net=%d",
			statementAfter.GrossVolumeCents, statementAfter.CommissionCents, statementAfter.NetPayoutCents)
	}
	if statementAfter.Status != models.StatementFinal {
		t.Errorf("statement status = %s, want final", statementAfter.Status)
	}

	periodAfter, err := model.Find[models.Period](client.Context(), period.ID)
	if err != nil {
		t.Fatalf("load period: %v", err)
	}
	if periodAfter.Status != models.PeriodClosed || periodAfter.ClosedAt == nil || !periodAfter.ClosedAt.Equal(closedAt) {
		t.Errorf("closed period mutated: status=%s closed_at=%v", periodAfter.Status, periodAfter.ClosedAt)
	}

	client.AssertDatabaseCount("commission_plans", 2)
	client.AssertDatabaseHas("commission_plans", db.Values{
		"workspace_id": own.workspace.ID,
		"rep_id":       rep.ID,
		"valid_from":   "2026-11",
	})
}

func TestPlansAreWorkspaceScopedAndGuardedDeletes(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	foreign := buildAdminWorkspace(t, client)
	rep := client.Create(factories.Rep.For("workspace", own.workspace))

	plan := client.Create(factories.CommissionPlan.For("workspace", own.workspace), func(p *models.CommissionPlan) {
		p.ValidFrom = "2026-10"
	})
	referencedPlan := client.Create(factories.CommissionPlan.For("workspace", own.workspace), func(p *models.CommissionPlan) {
		p.RepID = &rep.ID
		p.ValidFrom = "2026-09"
	})
	period := client.Create(factories.Period.For("workspace", own.workspace))
	client.Create(factories.Statement.For("workspace", own.workspace).For("period", period).For("rep", rep), func(s *models.Statement) {
		s.PlanID = &referencedPlan.ID
	})

	client.Get(workspaceURL(own.workspace.ID, "/plans")).AssertForbidden()

	client.ActingAs(&foreign.owner).
		Get(workspaceURL(own.workspace.ID, "/plans")).
		AssertNotFound()
	client.ActingAs(&foreign.owner).
		Post(workspaceURL(own.workspace.ID, "/plans"), planFormValues(nil)).
		AssertNotFound()
	client.ActingAs(&foreign.owner).
		Get(workspaceURL(foreign.workspace.ID, fmt.Sprintf("/plans/%d/edit", plan.ID))).
		AssertNotFound()

	client.ActingAs(&own.member).
		Get(workspaceURL(own.workspace.ID, "/plans")).
		AssertOK().
		AssertProp("canWrite", false)
	client.ActingAs(&own.member).
		Post(workspaceURL(own.workspace.ID, "/plans"), planFormValues(nil)).
		AssertForbidden()

	// A plan already used by a statement cannot be deleted.
	client.ActingAs(&own.owner).
		Delete(workspaceURL(own.workspace.ID, fmt.Sprintf("/plans/%d", referencedPlan.ID))).
		AssertForbidden()
	client.AssertDatabaseHas("commission_plans", db.Values{"id": referencedPlan.ID})

	// An unreferenced plan can.
	client.ActingAs(&own.owner).
		Delete(workspaceURL(own.workspace.ID, fmt.Sprintf("/plans/%d", plan.ID))).
		AssertRedirect(workspaceURL(own.workspace.ID, "/plans"))
	client.AssertDatabaseMissing("commission_plans", db.Values{"id": plan.ID})
}
