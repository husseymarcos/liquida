package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCategoryRulesIndexOrdersByPriority(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	foreign := buildAdminWorkspace(t, client)

	client.Create(factories.CategoryRule.For("workspace", own.workspace), func(r *models.CategoryRule) {
		r.MatchType = models.MatchContains
		r.Pattern = "tercera"
		r.CategoryName = "C"
		r.Priority = 10
	})
	client.Create(factories.CategoryRule.For("workspace", own.workspace), func(r *models.CategoryRule) {
		r.MatchType = models.MatchExact
		r.Pattern = "primera"
		r.CategoryName = "A"
		r.Priority = 1
	})
	client.Create(factories.CategoryRule.For("workspace", own.workspace), func(r *models.CategoryRule) {
		r.MatchType = models.MatchRegex
		r.Pattern = "segunda"
		r.CategoryName = "B"
		r.Priority = 5
	})
	client.Create(factories.CategoryRule.For("workspace", foreign.workspace), func(r *models.CategoryRule) {
		r.Pattern = "ajena"
		r.Priority = 0
	})

	client.ActingAs(&own.owner).
		Get(workspaceURL(own.workspace.ID, "/category-rules")).
		AssertOK().
		AssertInertia("CategoryRules/Index").
		AssertProp("canWrite", true).
		AssertProp("rules.0.pattern", "primera").
		AssertProp("rules.0.match_type", "exact").
		AssertProp("rules.1.pattern", "segunda").
		AssertProp("rules.2.pattern", "tercera").
		AssertPropMissing("rules.3")
}

func TestUsersCanCreateUpdateAndDeleteACategoryRule(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)

	storeURL := workspaceURL(own.workspace.ID, "/category-rules")

	client.ActingAs(&own.owner).
		Post(storeURL, url.Values{
			"match_type":    {"contains"},
			"pattern":       {"acme"},
			"category_name": {"Mayorista"},
			"priority":      {"3"},
		}).
		AssertRedirect(storeURL).
		AssertFlash("toast", "Regla creada.")

	client.AssertDatabaseHas("category_rules", db.Values{
		"workspace_id":  own.workspace.ID,
		"match_type":    "contains",
		"pattern":       "acme",
		"category_name": "Mayorista",
		"priority":      3,
	})

	rule, err := model.Query[models.CategoryRule]().
		WhereEq("workspace_id", own.workspace.ID).
		WhereEq("pattern", "acme").
		First(client.Context())
	if err != nil {
		t.Fatalf("load created rule: %v", err)
	}

	ruleURL := fmt.Sprintf("%s/%d", storeURL, rule.ID)
	client.ActingAs(&own.owner).
		Patch(ruleURL, url.Values{
			"match_type":    {"regex"},
			"pattern":       {"^acme.*"},
			"category_name": {"Mayorista premium"},
			"priority":      {"1"},
		}).
		AssertRedirect(storeURL)

	updated, err := model.Find[models.CategoryRule](client.Context(), rule.ID)
	if err != nil {
		t.Fatalf("load updated rule: %v", err)
	}
	if updated.MatchType != models.MatchRegex || updated.Pattern != "^acme.*" ||
		updated.CategoryName != "Mayorista premium" || updated.Priority != 1 {
		t.Errorf("updated rule = %+v, want regex/^acme.*/Mayorista premium/1", updated)
	}

	client.ActingAs(&own.owner).
		Delete(ruleURL).
		AssertRedirect(storeURL)
	client.AssertDatabaseMissing("category_rules", db.Values{"id": rule.ID})
}

func TestCategoryRuleValidationErrors(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)

	createURL := workspaceURL(own.workspace.ID, "/category-rules/create")
	storeURL := workspaceURL(own.workspace.ID, "/category-rules")

	cases := []struct {
		name   string
		values url.Values
		field  string
	}{
		{
			name: "unknown match type",
			values: url.Values{
				"match_type":    {"startswith"},
				"pattern":       {"acme"},
				"category_name": {"Mayorista"},
				"priority":      {"0"},
			},
			field: "match_type",
		},
		{
			name: "missing pattern",
			values: url.Values{
				"match_type":    {"exact"},
				"category_name": {"Mayorista"},
				"priority":      {"0"},
			},
			field: "pattern",
		},
		{
			name: "invalid regex",
			values: url.Values{
				"match_type":    {"regex"},
				"pattern":       {"("},
				"category_name": {"Mayorista"},
				"priority":      {"0"},
			},
			field: "pattern",
		},
		{
			name: "negative priority",
			values: url.Values{
				"match_type":    {"exact"},
				"pattern":       {"acme"},
				"category_name": {"Mayorista"},
				"priority":      {"-1"},
			},
			field: "priority",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client.ActingAs(&own.owner).
				From(createURL).
				Post(storeURL, tc.values).
				AssertRedirectBackWithErrors(tc.field).
				AssertInvalid(tc.field)
		})
	}

	client.AssertDatabaseEmpty("category_rules")
}

func TestCategoryRulesAreWorkspaceScoped(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	foreign := buildAdminWorkspace(t, client)
	rule := client.Create(factories.CategoryRule.For("workspace", own.workspace))

	client.Get(workspaceURL(own.workspace.ID, "/category-rules")).AssertRedirect("/login")

	client.ActingAs(&foreign.owner).
		Get(workspaceURL(own.workspace.ID, "/category-rules")).
		AssertNotFound()
	client.ActingAs(&foreign.owner).
		Get(workspaceURL(foreign.workspace.ID, fmt.Sprintf("/category-rules/%d/edit", rule.ID))).
		AssertNotFound()
	client.ActingAs(&foreign.owner).
		Post(workspaceURL(own.workspace.ID, "/category-rules"), url.Values{
			"match_type":    {"exact"},
			"pattern":       {"hack"},
			"category_name": {"Hack"},
			"priority":      {"0"},
		}).
		AssertNotFound()

	client.ActingAs(&own.member).
		Get(workspaceURL(own.workspace.ID, "/category-rules")).
		AssertOK().
		AssertProp("canWrite", false)
	client.ActingAs(&own.member).
		Post(workspaceURL(own.workspace.ID, "/category-rules"), url.Values{
			"match_type":    {"exact"},
			"pattern":       {"hack"},
			"category_name": {"Hack"},
			"priority":      {"0"},
		}).
		AssertForbidden()

	client.AssertDatabaseMissing("category_rules", db.Values{"pattern": "hack"})
}
