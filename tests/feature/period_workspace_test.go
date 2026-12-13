package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/handlers/shared"
	"app/models"
	"app/tests"
)

func TestPeriodWorkspaceMatchesComputeGuardrails(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	ctx := client.Context()

	cfAddPlan(t, client, w, nil, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 100000, "2026-10-31", string(models.SourcePrimarySales))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Misterio SA", "", "Efectivo", 50000, "2026-10-05", string(models.SourcePrimarySales))
	secondary := client.Create(
		factories.Import.For("workspace", w.fix.workspace).For("period", w.period),
		func(m *models.Import) {
			m.SourceKind = models.SourceSecondaryTransfers
			m.Status = models.ImportCompleted
		},
	)
	cfAddTxn(t, client, w, secondary, &w.ana, "Distribuidora Sur", "", "Transferencia", 40000, "2026-10-21", string(models.SourceSecondaryTransfers))

	older := client.Create(
		factories.Adjustment.For("workspace", w.fix.workspace).For("period", w.period).For("rep", w.ana).For("creator", w.fix.owner),
		func(adj *models.Adjustment) { adj.AmountCents = 100 },
	)
	newer := client.Create(
		factories.Adjustment.For("workspace", w.fix.workspace).For("period", w.period).For("rep", w.ana).For("creator", w.fix.owner),
		func(adj *models.Adjustment) { adj.AmountCents = 200 },
	)

	if err := actions.CalculatePeriod(ctx, w.period); err != nil {
		t.Fatalf("calculate: %v", err)
	}

	ws, err := actions.LoadPeriodWorkspace(ctx, w.fix.workspace, w.period)
	if err != nil {
		t.Fatalf("load workspace: %v", err)
	}
	live, err := actions.ComputeGuardrails(ctx, w.period)
	if err != nil {
		t.Fatalf("compute guardrails: %v", err)
	}

	if ws.Guardrails.Balanced != live.Balanced || ws.Guardrails.Stale != live.Stale ||
		ws.Guardrails.HasStatements != live.HasStatements ||
		ws.Guardrails.UnclassifiedCount != live.UnclassifiedCount ||
		ws.Guardrails.LineTotalCents != live.LineTotalCents ||
		ws.Guardrails.NetPayoutTotalCents != live.NetPayoutTotalCents {
		t.Errorf("workspace guardrails = %+v, want same totals as live %+v", ws.Guardrails, live)
	}
	if len(ws.Guardrails.Warnings) != len(live.Warnings) {
		t.Fatalf("workspace warnings = %+v, want same as live %+v", ws.Guardrails.Warnings, live.Warnings)
	}
	for i := range live.Warnings {
		got, want := ws.Guardrails.Warnings[i], live.Warnings[i]
		if got.Code != want.Code || got.Message != want.Message || got.Count != want.Count || got.LagDays != want.LagDays {
			t.Errorf("warning %d = %+v, want %+v", i, got, want)
		}
	}
	codes := cfWarningCodes(ws.Guardrails)
	if !codes["unclassified_items"] || !codes["secondary_date_lag"] {
		t.Errorf("workspace warning codes = %v, want unclassified_items and secondary_date_lag", codes)
	}
	if len(ws.Guardrails.Unclassified) != 2 ||
		ws.Guardrails.Unclassified[0].Subject != "Distribuidora Sur" || ws.Guardrails.Unclassified[0].TransactionCount != 2 ||
		ws.Guardrails.Unclassified[1].Subject != "Misterio SA" {
		t.Errorf("workspace inbox = %+v, want Distribuidora Sur (2 items) then Misterio SA", ws.Guardrails.Unclassified)
	}

	if len(ws.Statements) != 1 {
		t.Fatalf("workspace statements = %d, want 1", len(ws.Statements))
	}
	stmt := ws.Statements[0]
	lineCount := 0
	for _, lines := range ws.LinesByStatement {
		lineCount += len(lines)
	}
	dbLines, err := model.Query[models.StatementLine]().WhereEq("statement_id", stmt.ID).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if lineCount != dbLines {
		t.Errorf("workspace lines = %d, want %d persisted lines", lineCount, dbLines)
	}

	if len(ws.Adjustments) != 2 || ws.Adjustments[0].ID != newer.ID || ws.Adjustments[1].ID != older.ID {
		t.Errorf("workspace adjustments = %+v, want newest first (%d then %d)", ws.Adjustments, newer.ID, older.ID)
	}
	if len(ws.Imports) != 2 || len(ws.Reps) != 2 {
		t.Errorf("workspace imports/reps = %d/%d, want 2/2", len(ws.Imports), len(ws.Reps))
	}
	if ws.RepByID[w.ana.ID].Name != "Ana" {
		t.Errorf("workspace rep lookup = %+v, want Ana", ws.RepByID[w.ana.ID])
	}
}

type periodIndexRow struct {
	Period           shared.PeriodProp `json:"period"`
	ImportCount      int               `json:"import_count"`
	TransactionCount int               `json:"transaction_count"`
	NetPayoutCents   int64             `json:"net_payout_cents"`
}

func TestPeriodsIndexAggregatesCountsAndPayouts(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	ctx := client.Context()

	cfAddPlan(t, client, w, nil, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Cliente A", "", "Tarjeta", 100000, "2026-10-01", string(models.SourcePrimarySales))
	cfAddTxn(t, client, w, w.imp, &w.beto, "Cliente B", "", "Tarjeta", 40000, "2026-10-02", string(models.SourcePrimarySales))
	if err := actions.CalculatePeriod(ctx, w.period); err != nil {
		t.Fatalf("calculate october: %v", err)
	}

	november := client.Create(factories.Period.For("workspace", w.fix.workspace), func(p *models.Period) {
		p.YearMonth = "2026-11"
		p.Status = models.PeriodDraft
	})
	client.Create(
		factories.Import.For("workspace", w.fix.workspace).For("period", november),
		func(m *models.Import) {
			m.SourceKind = models.SourcePrimarySales
			m.Status = models.ImportCompleted
		},
	)

	resp := client.ActingAs(&w.fix.owner).
		Get(w.periodsURL("")).
		AssertOK().
		AssertInertia("Periods/Index")
	rows := resp.Prop[[]periodIndexRow]("periods")
	if len(rows) != 2 {
		t.Fatalf("index rows = %+v, want october and november", rows)
	}
	// Index is newest month first: november, then october.
	if rows[0].Period.YearMonth != "2026-11" || rows[0].ImportCount != 1 || rows[0].TransactionCount != 0 || rows[0].NetPayoutCents != 0 {
		t.Errorf("november row = %+v, want 1 import, 0 transactions, 0 payout", rows[0])
	}
	// October payouts: 5% of 140000 across both reps = 7000.
	if rows[1].Period.YearMonth != "2026-10" || rows[1].ImportCount != 1 || rows[1].TransactionCount != 2 || rows[1].NetPayoutCents != 7000 {
		t.Errorf("october row = %+v, want 1 import, 2 transactions, 7000 payout", rows[1])
	}
}
