package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

// TestCalculatePeriodResolvesEffectiveDatedPlansPerRep covers the path
// from stored rows to frozen statement rows: the newest plan in effect
// for the month wins over older and future ones, a rep's own plan beats
// the workspace default, and each line keeps its own source transaction
// even when two transactions share an external reference.
func TestCalculatePeriodResolvesEffectiveDatedPlansPerRep(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	ctx := client.Context()

	cfAddPlan(t, client, w, nil, "2026-01", cfPlanRules(500, nil))
	current := cfAddPlan(t, client, w, nil, "2026-09", cfPlanRules(700, nil))
	cfAddPlan(t, client, w, nil, "2026-11", cfPlanRules(900, nil))
	anaPlan := cfAddPlan(t, client, w, &w.ana.ID, "2026-06", cfPlanRules(300, nil))

	first := cfAddTxn(t, client, w, w.imp, &w.ana, "Cliente Uno", "", "Tarjeta", 100000, "2026-10-03", string(models.SourcePrimarySales))
	second := cfAddTxn(t, client, w, w.imp, &w.ana, "Cliente Dos", "", "Efectivo", 20000, "2026-10-01", string(models.SourcePrimarySales))
	for _, txn := range []models.Transaction{first, second} {
		if err := model.Update(ctx, &txn, db.Values{"external_ref": "DUP-1"}); err != nil {
			t.Fatal(err)
		}
	}
	cfAddTxn(t, client, w, w.imp, &w.beto, "Cliente Tres", "", "Tarjeta", 50000, "2026-10-02", string(models.SourcePrimarySales))

	if err := actions.CalculatePeriod(ctx, w.period); err != nil {
		t.Fatalf("calculate: %v", err)
	}

	ana := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if ana.PlanID == nil || *ana.PlanID != anaPlan.ID {
		t.Errorf("ana plan = %v, want her own plan %d", ana.PlanID, anaPlan.ID)
	}
	if ana.CommissionCents != 3600 {
		t.Errorf("ana commission = %d, want 3600 (3%% of 120000)", ana.CommissionCents)
	}

	beto := cfLoadStatement(t, client, w.period.ID, w.beto.ID)
	if beto.PlanID == nil || *beto.PlanID != current.ID {
		t.Errorf("beto plan = %v, want the default in effect since 2026-09 (%d)", beto.PlanID, current.ID)
	}
	if beto.CommissionCents != 3500 {
		t.Errorf("beto commission = %d, want 3500 (7%% of 50000)", beto.CommissionCents)
	}

	lines, err := model.Query[models.StatementLine]().WhereEq("statement_id", ana.ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("ana lines = %d, want 2", len(lines))
	}
	for _, line := range lines {
		want := map[int64]struct {
			client string
			gross  int64
		}{
			first.ID:  {"Cliente Uno", 100000},
			second.ID: {"Cliente Dos", 20000},
		}[*line.TransactionID]
		if *line.ClientName != want.client || *line.GrossCents != want.gross {
			t.Errorf("line for txn %d = %s/%d, want %s/%d", *line.TransactionID, *line.ClientName, *line.GrossCents, want.client, want.gross)
		}
		if line.ExternalRef == nil || *line.ExternalRef != "DUP-1" {
			t.Errorf("line for txn %d external ref = %v, want DUP-1", *line.TransactionID, line.ExternalRef)
		}
	}
}

// TestCalculatedWarningsMatchLiveGuardrails pins one warning order for
// the warnings saved by a calculation and the live pre-close report.
func TestCalculatedWarningsMatchLiveGuardrails(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	ctx := client.Context()

	cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Sin regla", "", "Tarjeta", 1000, "2026-10-01", string(models.SourcePrimarySales))
	cfAddTxn(t, client, w, w.imp, &w.beto, "Sin plan", "", "Tarjeta", 1000, "2026-10-02", string(models.SourcePrimarySales))
	cfAddTxn(t, client, w, w.imp, nil, "Sin vendedor", "", "Tarjeta", 1000, "2026-10-03", string(models.SourcePrimarySales))

	if err := actions.CalculatePeriod(ctx, w.period); err != nil {
		t.Fatalf("calculate: %v", err)
	}
	live, err := actions.ComputeGuardrails(ctx, cfLoadPeriod(t, client, w.period.ID))
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"unclassified_items", "missing_plan", "unassigned_transactions", "missing_secondary"}
	var saved, liveCodes []string
	for _, warning := range cfLoadPeriod(t, client, w.period.ID).WarningsJSON.V {
		saved = append(saved, warning.Code)
	}
	for _, warning := range live.Warnings {
		liveCodes = append(liveCodes, warning.Code)
	}
	if strings.Join(saved, ",") != strings.Join(want, ",") {
		t.Errorf("saved warnings = %v, want %v", saved, want)
	}
	if strings.Join(liveCodes, ",") != strings.Join(want, ",") {
		t.Errorf("live warnings = %v, want %v", liveCodes, want)
	}
}
