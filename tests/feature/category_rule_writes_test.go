package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func ruleValues(matchType, pattern, category string) url.Values {
	return url.Values{
		"match_type":    {matchType},
		"pattern":       {pattern},
		"category_name": {category},
		"priority":      {"0"},
	}
}

func TestCategoryRuleWritesEnforceSameValidationAcrossSurfaces(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)

	client.Create(factories.CategoryRule.For("workspace", w.fix.workspace), func(r *models.CategoryRule) {
		r.MatchType = models.MatchExact
		r.Pattern = "acme"
		r.CategoryName = "Mayorista"
	})

	storeURL := workspaceURL(w.fix.workspace.ID, "/category-rules")
	tagURL := w.periodsURL(fmt.Sprintf("/%d/unclassified-tags", w.period.ID))
	surfaces := []struct {
		name string
		url  string
	}{
		{name: "category rules store", url: storeURL},
		{name: "period unclassified tag", url: tagURL},
	}

	cases := []struct {
		name   string
		values url.Values
		field  string
	}{
		{
			name:   "reserved category with padding and mixed case",
			values: ruleValues("exact", "nueva", "  uNcLaSsIfIeD "),
			field:  "category_name",
		},
		{
			name:   "invalid regex",
			values: ruleValues("regex", "(", "Mayorista"),
			field:  "pattern",
		},
		{
			name:   "duplicate after trimming",
			values: ruleValues("exact", "  acme  ", "Minorista"),
			field:  "pattern",
		},
	}

	for _, surface := range surfaces {
		for _, tc := range cases {
			t.Run(surface.name+"/"+tc.name, func(t *testing.T) {
				client.ActingAs(&w.fix.owner).
					From(w.showURL()).
					Post(surface.url, tc.values).
					AssertRedirectBackWithErrors(tc.field).
					AssertInvalid(tc.field)
			})
		}
	}

	client.AssertDatabaseCount("category_rules", 1)
	client.AssertDatabaseMissing("category_rules", db.Values{"pattern": "nueva"})
}

func TestCategoryRuleWritesTrimPatternAndCategory(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)

	storeURL := workspaceURL(w.fix.workspace.ID, "/category-rules")
	client.ActingAs(&w.fix.owner).
		Post(storeURL, ruleValues("contains", "  globex  ", "  Mayorista ")).
		AssertRedirect(storeURL)
	client.AssertDatabaseHas("category_rules", db.Values{
		"workspace_id":  w.fix.workspace.ID,
		"match_type":    "contains",
		"pattern":       "globex",
		"category_name": "Mayorista",
	})

	client.ActingAs(&w.fix.owner).
		Post(w.periodsURL(fmt.Sprintf("/%d/unclassified-tags", w.period.ID)), ruleValues("exact", "  initech ", " Minorista")).
		AssertRedirect(w.showURL())
	client.AssertDatabaseHas("category_rules", db.Values{
		"workspace_id":  w.fix.workspace.ID,
		"match_type":    "exact",
		"pattern":       "initech",
		"category_name": "Minorista",
	})
}

func TestCategoryRuleUpdateRejectsDuplicateButAllowsSelf(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)

	first := client.Create(factories.CategoryRule.For("workspace", own.workspace), func(r *models.CategoryRule) {
		r.MatchType = models.MatchExact
		r.Pattern = "acme"
		r.CategoryName = "Mayorista"
	})
	second := client.Create(factories.CategoryRule.For("workspace", own.workspace), func(r *models.CategoryRule) {
		r.MatchType = models.MatchExact
		r.Pattern = "globex"
		r.CategoryName = "Minorista"
	})

	storeURL := workspaceURL(own.workspace.ID, "/category-rules")
	secondURL := fmt.Sprintf("%s/%d", storeURL, second.ID)

	client.ActingAs(&own.owner).
		From(storeURL).
		Patch(secondURL, ruleValues("exact", "acme", "Minorista")).
		AssertRedirectBackWithErrors("pattern").
		AssertInvalid("pattern")

	unchanged, err := model.Find[models.CategoryRule](client.Context(), second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unchanged.Pattern != "globex" {
		t.Errorf("second rule pattern after rejected update = %q, want globex", unchanged.Pattern)
	}

	client.ActingAs(&own.owner).
		Patch(secondURL, ruleValues("exact", "globex", "Minorista premium")).
		AssertRedirect(storeURL)

	updated, err := model.Find[models.CategoryRule](client.Context(), second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.CategoryName != "Minorista premium" {
		t.Errorf("second rule category after self update = %q, want Minorista premium", updated.CategoryName)
	}
	if _, err := model.Find[models.CategoryRule](client.Context(), first.ID); err != nil {
		t.Fatal(err)
	}
}

func TestClosedPeriodGuardCoversAttachImportDestroyAndTemplateImport(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildCloseFlowWorld(t, client)
	template := client.Create(
		factories.ImportTemplate.For("workspace", w.fix.workspace),
		func(m *models.ImportTemplate) {
			m.Name = "Ventas POS"
			m.SourceKind = models.SourcePrimarySales
			m.ColumnMapJSON = db.NewJSON(latamMapping())
			m.FilterRulesJSON = db.NewJSON(emptyExclusions())
		},
	)

	closed := w.period
	if err := model.Update(client.Context(), &closed, db.Values{"status": models.PeriodClosed}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Upload(
			w.periodsURL(fmt.Sprintf("/%d/imports", w.period.ID)),
			url.Values{"template_id": {strconv.FormatInt(template.ID, 10)}},
			webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(latamUploadCSV)},
		).
		AssertRedirectBackWithErrors("period").
		AssertInvalid("period")

	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Upload(
			workspaceURL(w.fix.workspace.ID, fmt.Sprintf("/import-templates/%d/imports", template.ID)),
			url.Values{"year_month": {w.period.YearMonth}},
			webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(latamUploadCSV)},
		).
		AssertRedirectBackWithErrors("year_month").
		AssertInvalid("year_month")

	client.ActingAs(&w.fix.owner).
		Delete(w.showURL()).
		AssertForbidden()

	client.AssertDatabaseHas("periods", db.Values{"id": w.period.ID, "status": string(models.PeriodClosed)})
	client.AssertDatabaseMissing("imports", db.Values{"template_id": template.ID, "period_id": w.period.ID, "status": "pending"})
}
