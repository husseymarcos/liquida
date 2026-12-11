package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// buildDashboardWorld seeds a closed October and an in-review November:
//
//	October:  Ana Software 1.000,00 @10% = 100,00; Beto Hardware 2.000,00 @5% = 100,00
//	November: Ana Software 2.000,00 @10% = 200,00; Beto Hardware 1.000,00 @5% =  50,00
func buildDashboardWorld(t *testing.T) (closeFlowWorld, models.Period, func(string) actions.Dashboard, *laraveltest.Client) {
	t.Helper()
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	cfAddPlan(t, client, w, nil, "2026-01", cfPlanRules(500, []any{
		map[string]any{"payment_method": "", "category": "Software", "rate_bps": float64(1000), "split_bps": nil},
	}))

	cfAddTxn(t, client, w, w.imp, &w.ana, "Cliente A", "Software", "Tarjeta", 100000, "2026-10-01", string(models.SourcePrimarySales))
	cfAddTxn(t, client, w, w.imp, &w.beto, "Cliente B", "Hardware", "Tarjeta", 200000, "2026-10-02", string(models.SourcePrimarySales))
	if err := actions.CalculatePeriod(client.Context(), w.period); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.ClosePeriod(client.Context(), w.period); err != nil {
		t.Fatal(err)
	}

	november := client.Create(factories.Period.For("workspace", w.fix.workspace), func(p *models.Period) {
		p.YearMonth = "2026-11"
		p.Status = models.PeriodDraft
	})
	novImport := client.Create(factories.Import.For("workspace", w.fix.workspace).For("period", november), func(m *models.Import) {
		m.SourceKind = models.SourcePrimarySales
		m.Status = models.ImportCompleted
		m.OriginalFilename = "ventas-noviembre.csv"
		m.RowCount = 2
	})
	nw := w
	nw.period = november
	cfAddTxn(t, client, nw, novImport, &w.ana, "Cliente A", "Software", "Tarjeta", 200000, "2026-11-02", string(models.SourcePrimarySales))
	cfAddTxn(t, client, nw, novImport, &w.beto, "Cliente B", "Hardware", "Tarjeta", 100000, "2026-11-03", string(models.SourcePrimarySales))
	if err := actions.CalculatePeriod(client.Context(), november); err != nil {
		t.Fatal(err)
	}

	load := func(query string) actions.Dashboard {
		t.Helper()
		resp := client.ActingAs(&w.fix.owner).
			Get(workspaceURL(w.fix.workspace.ID, query)).
			AssertOK().
			AssertInertia("Workspaces/Show")
		return resp.Prop[actions.Dashboard]("dashboard")
	}
	return w, november, load, client
}

func TestDashboardDefaultsToLatestPeriodWithPacing(t *testing.T) {
	w, november, load, _ := buildDashboardWorld(t)

	dash := load("")

	if dash.Period == nil || dash.Period.ID != november.ID || dash.Period.Label != "noviembre de 2026" {
		t.Fatalf("period = %+v, want november", dash.Period)
	}
	if len(dash.Periods) != 2 || dash.Periods[0].ID != w.period.ID || dash.Periods[1].ID != november.ID {
		t.Errorf("period chips = %+v, want october then november", dash.Periods)
	}

	totals := dash.Totals
	if totals.CommissionCents != 25000 || totals.NetPayoutCents != 25000 || totals.GrossCents != 300000 {
		t.Errorf("totals = %+v, want commission/net 25000 and gross 300000", totals)
	}
	if totals.RepCount != 2 || totals.TransactionCount != 2 {
		t.Errorf("counts = %d reps / %d txns, want 2/2", totals.RepCount, totals.TransactionCount)
	}
	if totals.PreviousCommissionCents == nil || *totals.PreviousCommissionCents != 20000 {
		t.Errorf("previous commission = %v, want 20000", totals.PreviousCommissionCents)
	}
	// November is in progress, so it compares days 1–3 of each month.
	if !totals.SameDays || totals.CommissionChangeBps == nil || *totals.CommissionChangeBps != 2500 {
		t.Errorf("commission change = %v (same days %v), want +2500 bps over the same days", totals.CommissionChangeBps, totals.SameDays)
	}
	if totals.GrossChangeBps == nil || *totals.GrossChangeBps != 0 {
		t.Errorf("gross change = %v, want 0 bps", totals.GrossChangeBps)
	}

	if len(dash.Reps) != 2 || dash.Reps[0].Name != "Ana" || dash.Reps[0].NetPayoutCents != 20000 || dash.Reps[0].ShareBps != 8000 {
		t.Errorf("reps = %+v, want Ana first with 200,00 and 80%%", dash.Reps)
	}
	if len(dash.Categories) != 2 || dash.Categories[0].Name != "Software" || dash.Categories[0].ShareBps != 8000 {
		t.Errorf("categories = %+v, want Software first at 80%%", dash.Categories)
	}

	// Through day 3 of a 30-day month: 250,00 * 30 / 3.
	if dash.Pacing == nil || dash.Pacing.ThroughDay != 3 || dash.Pacing.DaysInMonth != 30 || dash.Pacing.ProjectedCommissionCents != 250000 {
		t.Errorf("pacing = %+v, want day 3 of 30 projecting 2.500,00", dash.Pacing)
	}
	if !dash.Checks.HasStatements || !dash.Checks.Balanced || dash.Checks.Stale {
		t.Errorf("checks = %+v, want balanced and fresh", dash.Checks)
	}

	kinds := map[string]bool{}
	for _, item := range dash.Activity {
		kinds[item.Kind] = true
	}
	if !kinds["import"] || !kinds["close"] {
		t.Errorf("activity = %+v, want imports and the october close", dash.Activity)
	}
}

func TestDashboardSelectsClosedPeriodWithoutPacing(t *testing.T) {
	w, _, load, _ := buildDashboardWorld(t)

	dash := load(fmt.Sprintf("?period=%d", w.period.ID))

	if dash.Period == nil || dash.Period.Status != models.PeriodClosed || dash.Period.YearMonth != "2026-10" {
		t.Fatalf("period = %+v, want closed october", dash.Period)
	}
	if dash.Totals.CommissionCents != 20000 || dash.Totals.PreviousCommissionCents != nil || dash.Totals.SameDays {
		t.Errorf("totals = %+v, want 20000 with no previous period", dash.Totals)
	}
	if dash.Pacing != nil {
		t.Errorf("pacing = %+v, want none for a closed period", dash.Pacing)
	}
}

func TestDashboardForEmptyWorkspace(t *testing.T) {
	client := tests.New(t)
	fix := buildAdminWorkspace(t, client)

	resp := client.ActingAs(&fix.owner).Get(workspaceURL(fix.workspace.ID, "")).AssertOK().AssertInertia("Workspaces/Show")
	dash := resp.Prop[actions.Dashboard]("dashboard")
	if dash.Period != nil || len(dash.Periods) != 0 || len(dash.Reps) != 0 {
		t.Errorf("dashboard = %+v, want empty", dash)
	}
}

func TestDashboardAccess(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	foreign := buildAdminWorkspace(t, client)

	client.Get(workspaceURL(own.workspace.ID, "")).AssertRedirect("/login")
	client.ActingAs(&foreign.owner).Get(workspaceURL(own.workspace.ID, "")).AssertNotFound()
	client.ActingAs(&own.member).Get(workspaceURL(own.workspace.ID, "")).AssertOK()
}

func TestSignedInHomeAndLoginLandOnDashboard(t *testing.T) {
	client := tests.New(t)
	fix := buildAdminWorkspace(t, client)
	dashboard := workspaceURL(fix.workspace.ID, "")

	client.ActingAs(&fix.owner).Get("/").AssertRedirect(dashboard)

	client.Post("/login", url.Values{"email": {fix.member.Email}, "password": {"password"}}).
		AssertRedirect(dashboard)
}

// TestDashboardReadsLegacyLinesThroughTheSourceTransaction covers lines
// frozen before the snapshot columns existed: the dashboard falls back
// to the source transaction like every other statement reader, instead
// of dropping the lines from pacing and categories.
func TestDashboardReadsLegacyLinesThroughTheSourceTransaction(t *testing.T) {
	_, november, load, client := buildDashboardWorld(t)
	before := load("")

	if _, err := db.Exec(client.Context(), "update statement_lines set occurred_on = null, gross_cents = null, category = null, client_name = null where statement_id in (select id from statements where period_id = ?)", november.ID); err != nil {
		t.Fatal(err)
	}
	after := load("")

	if after.Pacing == nil || after.Pacing.ThroughDay != before.Pacing.ThroughDay ||
		after.Pacing.ProjectedCommissionCents != before.Pacing.ProjectedCommissionCents ||
		*after.Pacing.CommissionChangeBps != *before.Pacing.CommissionChangeBps {
		t.Errorf("legacy pacing = %+v, want %+v", after.Pacing, before.Pacing)
	}
	if len(after.Categories) != len(before.Categories) || after.Categories[0] != before.Categories[0] {
		t.Errorf("legacy categories = %+v, want %+v", after.Categories, before.Categories)
	}
}
