package feature_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/internal/importcsv"
	"app/models"
	"app/tests"
)

func wireMap(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("wire is not a JSON object: %v (%s)", err, raw)
	}
	return decoded
}

func TestCommissionPlanRulesJSONTypedRoundTripAndLegacyWire(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)

	split := 5000
	want := models.PlanRules{
		DefaultRateBps: 400,
		RateRules: []models.PlanRateRule{
			{PaymentMethod: "Tarjeta", RateBps: 600, SplitBps: &split},
			{Category: "Software", RateBps: 800},
		},
		Promos: []models.PlanPromo{
			{PaymentMethod: "Tarjeta", ExtraBps: 100, StartDate: "2026-11-01", EndDate: "2026-11-30"},
		},
	}
	plan := client.Create(factories.CommissionPlan.For("workspace", w.fix.workspace), func(p *models.CommissionPlan) {
		p.ValidFrom = "2026-11"
		p.RulesJSON = db.NewJSON(want)
	})

	loaded, err := model.Find[models.CommissionPlan](client.Context(), plan.ID)
	if err != nil {
		t.Fatalf("reload plan: %v", err)
	}
	if !reflect.DeepEqual(loaded.RulesJSON.V, want) {
		t.Fatalf("rules after SQLite round trip = %+v, want %+v", loaded.RulesJSON.V, want)
	}

	raw, err := loaded.RulesJSON.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	wantWire := map[string]any{
		"default_rate_bps": float64(400),
		"rate_rules": []any{
			map[string]any{"payment_method": "Tarjeta", "category": "", "rate_bps": float64(600), "split_bps": float64(5000)},
			map[string]any{"payment_method": "", "category": "Software", "rate_bps": float64(800), "split_bps": nil},
		},
		"promos": []any{
			map[string]any{"payment_method": "Tarjeta", "category": "", "extra_bps": float64(100), "start_date": "2026-11-01", "end_date": "2026-11-30"},
		},
	}
	if got := wireMap(t, raw); !reflect.DeepEqual(got, wantWire) {
		t.Errorf("rules wire = %v, want legacy shape %v", got, wantWire)
	}

	legacy := `{"default_rate_bps":700,"rate_rules":[{"payment_method":"","category":"Software","rate_bps":800,"split_bps":null}],"promos":[{"payment_method":"Tarjeta","category":"","extra_bps":50,"start_date":"2026-11-01","end_date":"2026-11-30"}]}`
	if err := model.Update(client.Context(), &plan, db.Values{"rules_json": legacy}); err != nil {
		t.Fatalf("write legacy rules_json: %v", err)
	}
	loaded, err = model.Find[models.CommissionPlan](client.Context(), plan.ID)
	if err != nil {
		t.Fatalf("reload plan with legacy rules: %v", err)
	}
	wantLegacy := models.PlanRules{
		DefaultRateBps: 700,
		RateRules:      []models.PlanRateRule{{Category: "Software", RateBps: 800}},
		Promos:         []models.PlanPromo{{PaymentMethod: "Tarjeta", ExtraBps: 50, StartDate: "2026-11-01", EndDate: "2026-11-30"}},
	}
	if !reflect.DeepEqual(loaded.RulesJSON.V, wantLegacy) {
		t.Errorf("legacy rules decoded = %+v, want %+v", loaded.RulesJSON.V, wantLegacy)
	}
}

func TestStatementSummaryJSONTypedRoundTripAndLegacyWire(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)

	want := models.StatementSummary{
		Groups: []models.SummaryGroup{
			{Category: "Software", PaymentMethod: "Tarjeta", LineCount: 2, GrossCents: 120000, BaseCents: 100000, CommissionCents: 5000},
		},
		BaseVolumeCents:   100000,
		LineCount:         2,
		UnclassifiedCount: 1,
		Adjustments: []models.SnapshotAdjustment{
			{AmountCents: -1500, Reason: "Anticipo", AdjustmentID: 9},
		},
	}
	stmt := client.Create(
		factories.Statement.For("workspace", w.fix.workspace).For("period", w.period).For("rep", w.ana),
		func(s *models.Statement) {
			s.SummaryJSON = db.NewJSON(want)
		},
	)

	loaded, err := model.Find[models.Statement](client.Context(), stmt.ID)
	if err != nil {
		t.Fatalf("reload statement: %v", err)
	}
	if !reflect.DeepEqual(loaded.SummaryJSON.V, want) {
		t.Fatalf("summary after SQLite round trip = %+v, want %+v", loaded.SummaryJSON.V, want)
	}

	raw, err := loaded.SummaryJSON.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	wantWire := map[string]any{
		"groups": []any{
			map[string]any{"category": "Software", "payment_method": "Tarjeta", "line_count": float64(2), "gross_cents": float64(120000), "base_cents": float64(100000), "commission_cents": float64(5000)},
		},
		"base_volume_cents":  float64(100000),
		"line_count":         float64(2),
		"unclassified_count": float64(1),
		"adjustments":        []any{map[string]any{"amount_cents": float64(-1500), "reason": "Anticipo", "adjustment_id": float64(9)}},
	}
	if got := wireMap(t, raw); !reflect.DeepEqual(got, wantWire) {
		t.Errorf("summary wire = %v, want legacy shape %v", got, wantWire)
	}

	legacy := `{"groups":[{"category":"Software","payment_method":"Tarjeta","line_count":2,"gross_cents":120000,"base_cents":100000,"commission_cents":5000}],"base_volume_cents":100000,"line_count":2,"unclassified_count":1,"adjustments":[{"amount_cents":-1500,"reason":"Anticipo","adjustment_id":9}]}`
	if err := model.Update(client.Context(), &stmt, db.Values{"summary_json": legacy}); err != nil {
		t.Fatalf("write legacy summary_json: %v", err)
	}
	loaded, err = model.Find[models.Statement](client.Context(), stmt.ID)
	if err != nil {
		t.Fatalf("reload statement with legacy summary: %v", err)
	}
	if !reflect.DeepEqual(loaded.SummaryJSON.V, want) {
		t.Errorf("legacy summary decoded = %+v, want %+v", loaded.SummaryJSON.V, want)
	}
}

func TestImportTemplateJSONTypedRoundTripAndLegacyWire(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)

	wantMapping := latamMapping()
	wantFilters := importcsv.FilterRules{Exclude: []importcsv.ExclusionRule{
		{Field: "status", Operator: "eq", Value: "DEMO"},
	}}
	template := client.Create(factories.ImportTemplate.For("workspace", w.fix.workspace), func(m *models.ImportTemplate) {
		m.SourceKind = models.SourcePrimarySales
		m.ColumnMapJSON = db.NewJSON(wantMapping)
		m.FilterRulesJSON = db.NewJSON(wantFilters)
	})

	loaded, err := model.Find[models.ImportTemplate](client.Context(), template.ID)
	if err != nil {
		t.Fatalf("reload template: %v", err)
	}
	if !reflect.DeepEqual(loaded.ColumnMapJSON.V, wantMapping) {
		t.Fatalf("column map after SQLite round trip = %+v, want %+v", loaded.ColumnMapJSON.V, wantMapping)
	}
	if !reflect.DeepEqual(loaded.FilterRulesJSON.V, wantFilters) {
		t.Fatalf("filter rules after SQLite round trip = %+v, want %+v", loaded.FilterRulesJSON.V, wantFilters)
	}

	rawMapping, err := loaded.ColumnMapJSON.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	wantMappingWire := map[string]any{
		"date": "Fecha", "rep_code": "Vendedor", "client_name": "Cliente",
		"category": "Categoría", "payment_method": "Método", "gross_amount": "Monto",
		"status": "Estado", "external_ref": "Ref",
	}
	if got := wireMap(t, rawMapping); !reflect.DeepEqual(got, wantMappingWire) {
		t.Errorf("column map wire = %v, want legacy shape %v", got, wantMappingWire)
	}

	rawFilters, err := loaded.FilterRulesJSON.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	wantFiltersWire := map[string]any{
		"exclude": []any{
			map[string]any{"field": "status", "operator": "eq", "value": "DEMO"},
		},
	}
	if got := wireMap(t, rawFilters); !reflect.DeepEqual(got, wantFiltersWire) {
		t.Errorf("filter rules wire = %v, want legacy shape %v", got, wantFiltersWire)
	}

	if err := model.Update(client.Context(), &template, db.Values{
		"column_map_json":   `{"date":"Fecha","client_name":"Cliente","gross_amount":"Monto"}`,
		"filter_rules_json": `{"exclude":[{"field":"status","operator":"eq","value":"DEMO"}]}`,
	}); err != nil {
		t.Fatalf("write legacy template JSON: %v", err)
	}
	loaded, err = model.Find[models.ImportTemplate](client.Context(), template.ID)
	if err != nil {
		t.Fatalf("reload template with legacy JSON: %v", err)
	}
	wantLegacyMapping := importcsv.ColumnMapping{Date: "Fecha", ClientName: "Cliente", GrossAmount: "Monto"}
	if !reflect.DeepEqual(loaded.ColumnMapJSON.V, wantLegacyMapping) {
		t.Errorf("legacy column map decoded = %+v, want %+v", loaded.ColumnMapJSON.V, wantLegacyMapping)
	}
	if !reflect.DeepEqual(loaded.FilterRulesJSON.V, wantFilters) {
		t.Errorf("legacy filter rules decoded = %+v, want %+v", loaded.FilterRulesJSON.V, wantFilters)
	}
}
