package feature_test

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
	"app/tests"
)

func TestCloseBlockedWhenAnythingBehindAStatementChanges(t *testing.T) {
	type calculated struct {
		closeFlowWorld
		plan models.CommissionPlan
		adj  models.Adjustment
	}
	cases := []struct {
		name    string
		change  func(ctx context.Context, w calculated) error
		blocked bool
	}{
		{"plan rate", func(ctx context.Context, w calculated) error {
			return model.Update(ctx, &w.plan, db.Values{"rules_json": db.NewJSON(cfPlanRules(1000, nil))})
		}, true},
		{"plan split", func(ctx context.Context, w calculated) error {
			return model.Update(ctx, &w.plan, db.Values{"split_bps": 5000})
		}, true},
		{"category rule", func(ctx context.Context, w calculated) error {
			_, err := actions.CreateCategoryRule(ctx, w.fix.workspace.ID, actions.CategoryRuleInput{MatchType: models.MatchExact, Pattern: "Casa Sur", CategoryName: "Bazar"})
			return err
		}, true},
		{"adjustment reason", func(ctx context.Context, w calculated) error {
			return model.Update(ctx, &w.adj, db.Values{"reason": "Otro motivo"})
		}, true},
		{"plan name only", func(ctx context.Context, w calculated) error {
			return model.Update(ctx, &w.plan, db.Values{"name": "Plan renombrado"})
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := tests.New(t)
			ctx := client.Context()
			w := calculated{closeFlowWorld: buildCloseFlowWorld(t, client)}
			w.plan = cfAddPlan(t, client, w.closeFlowWorld, nil, "2026-01", cfPlanRules(500, nil))
			cfAddTxn(t, client, w.closeFlowWorld, w.imp, &w.ana, "Casa Sur", "", "Efectivo", 100000, "2026-10-05", string(models.SourcePrimarySales))
			w.adj = models.Adjustment{WorkspaceID: w.fix.workspace.ID, PeriodID: w.period.ID, RepID: w.ana.ID, AmountCents: 1000, Reason: "Premio", CreatedBy: w.fix.owner.ID}
			if err := model.Create(ctx, &w.adj); err != nil {
				t.Fatal(err)
			}
			if err := actions.CalculatePeriod(ctx, w.period); err != nil {
				t.Fatal(err)
			}
			if err := tc.change(ctx, w); err != nil {
				t.Fatal(err)
			}

			report, err := actions.ClosePeriod(ctx, w.period)
			if errors.Is(err, actions.ErrCloseBlocked) != tc.blocked || report.Stale != tc.blocked {
				t.Fatalf("close = %v, stale = %v, want blocked %v", err, report.Stale, tc.blocked)
			}
			if !tc.blocked {
				return
			}
			if err := actions.CalculatePeriod(ctx, w.period); err != nil {
				t.Fatal(err)
			}
			if _, err := actions.ClosePeriod(ctx, w.period); err != nil {
				t.Fatalf("close after recalculating = %v", err)
			}
		})
	}
}

func TestClosedPeriodNeverLooksStale(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	ctx := client.Context()
	plan := cfAddPlan(t, client, w, nil, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Casa Sur", "Bazar", "", 100000, "2026-10-05", string(models.SourcePrimarySales))
	cfCalculate(t, client, w)
	cfClose(t, client, w)
	if err := model.Update(ctx, &plan, db.Values{"rules_json": db.NewJSON(cfPlanRules(1000, nil))}); err != nil {
		t.Fatal(err)
	}

	report, err := actions.ComputeGuardrails(ctx, cfLoadPeriod(t, client, w.period.ID))
	if err != nil || report.Stale {
		t.Errorf("stale = %v, err = %v, want a closed period untouched by plan edits", report.Stale, err)
	}
}

func TestStalePeriodCopyCannotChangeAClosedPeriod(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	ctx := client.Context()
	cfAddPlan(t, client, w, nil, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Casa Sur", "Bazar", "", 100000, "2026-10-05", string(models.SourcePrimarySales))
	cfCalculate(t, client, w)
	openCopy := cfLoadPeriod(t, client, w.period.ID)
	cfClose(t, client, w)

	for name, change := range map[string]func() error{
		"calculate": func() error { return actions.CalculatePeriod(ctx, openCopy) },
		"close":     func() error { _, err := actions.ClosePeriod(ctx, openCopy); return err },
		"delete":    func() error { return actions.DeletePeriod(ctx, openCopy) },
		"adjust": func() error {
			return actions.ChangeOpenPeriod(ctx, openCopy, func(context.Context, models.Period) error {
				t.Error("change ran on a closed period")
				return nil
			})
		},
	} {
		if err := change(); !errors.Is(err, actions.ErrPeriodClosed) {
			t.Errorf("%s = %v, want ErrPeriodClosed", name, err)
		}
	}
	if stmt := cfLoadStatement(t, client, w.period.ID, w.ana.ID); stmt.Status != models.StatementFinal {
		t.Errorf("statement status = %q, want final", stmt.Status)
	}
}

func strayDateWorld(t *testing.T, client *laraveltest.Client) (closeFlowWorld, models.Period) {
	t.Helper()
	w := buildCloseFlowWorld(t, client)
	cfAddPlan(t, client, w, nil, "2026-01", cfPlanRules(500, nil))
	november := models.Period{WorkspaceID: w.fix.workspace.ID, YearMonth: "2026-11", Status: models.PeriodDraft}
	if err := model.Create(client.Context(), &november); err != nil {
		t.Fatal(err)
	}
	return w, november
}

func TestSalesOfAnotherMonthAlreadyInAPeriodDoNotBreakItsPages(t *testing.T) {
	client := tests.New(t)
	w, november := strayDateWorld(t, client)
	nov := w
	nov.period = november
	cfAddTxn(t, client, nov, w.imp, &w.ana, "Casa Sur", "Bazar", "", 100000, "2026-11-10", string(models.SourcePrimarySales))
	cfAddTxn(t, client, nov, w.imp, &w.ana, "Casa Sur", "Bazar", "", 100000, "2026-10-31", string(models.SourcePrimarySales))
	cfCalculate(t, client, nov)

	dash, err := actions.LoadDashboard(client.Context(), w.fix.workspace, november.ID)
	if err != nil {
		t.Fatal(err)
	}
	if dash.Totals.CommissionCents != 10000 {
		t.Errorf("commission = %d, want both sales still paid", dash.Totals.CommissionCents)
	}
	if dash.Pacing == nil || dash.Pacing.ThroughDay != 10 || dash.Pacing.ProjectedCommissionCents != 15000 {
		t.Errorf("pacing = %+v, want only november's sale through day 10", dash.Pacing)
	}
	portal, err := actions.LoadPortalData(client.Context(), w.ana)
	if err != nil || portal.Pacing == nil || portal.Pacing.ThroughDay != 10 {
		t.Errorf("portal pacing = %+v, err = %v, want day 10", portal.Pacing, err)
	}
}

func TestEverySurfaceSkipsEmptyMonthsWhenComparing(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	w := buildCloseFlowWorld(t, client)
	cfAddPlan(t, client, w, nil, "2026-01", cfPlanRules(500, nil))
	month := func(yearMonth string) closeFlowWorld {
		period := models.Period{WorkspaceID: w.fix.workspace.ID, YearMonth: yearMonth, Status: models.PeriodDraft}
		if err := model.Create(ctx, &period); err != nil {
			t.Fatal(err)
		}
		in := w
		in.period = period
		return in
	}
	september, november := month("2026-09"), month("2026-11")
	cfAddTxn(t, client, september, w.imp, &w.ana, "A", "Bazar", "", 100000, "2026-09-05", string(models.SourcePrimarySales))
	cfAddTxn(t, client, september, w.imp, &w.ana, "B", "Bazar", "", 900000, "2026-09-25", string(models.SourcePrimarySales))
	cfAddTxn(t, client, november, w.imp, &w.ana, "C", "Bazar", "", 200000, "2026-11-10", string(models.SourcePrimarySales))
	cfCalculate(t, client, september)
	cfClose(t, client, september)
	cfCalculate(t, client, november)

	dash, err := actions.LoadDashboard(ctx, w.fix.workspace, november.period.ID)
	if err != nil {
		t.Fatal(err)
	}
	if dash.Totals.PreviousLabel == nil || *dash.Totals.PreviousLabel != "septiembre de 2026" || *dash.Totals.CommissionChangeBps != 10000 {
		t.Errorf("dashboard totals = %+v, want +100%% against september", dash.Totals)
	}
	portal, err := actions.LoadPortalData(ctx, w.ana)
	if err != nil {
		t.Fatal(err)
	}
	if portal.Pacing.PreviousYearMonth == nil || *portal.Pacing.PreviousYearMonth != "2026-09" || *portal.Pacing.CommissionChangeBps != 10000 {
		t.Errorf("portal pacing = %+v, want +100%% against september", portal.Pacing)
	}

	draft, err := actions.LoadStatementReport(ctx, cfLoadStatement(t, client, november.period.ID, w.ana.ID))
	if err != nil {
		t.Fatal(err)
	}
	if want := (actions.PreviousStatement{YearMonth: "2026-09", ThroughDay: 10, GrossVolumeCents: 100000, CommissionCents: 5000}); draft.Previous == nil || *draft.Previous != want {
		t.Errorf("draft previous = %+v, want %+v", draft.Previous, want)
	}
	cfClose(t, client, november)
	final, err := actions.LoadStatementReport(ctx, cfLoadStatement(t, client, november.period.ID, w.ana.ID))
	if err != nil {
		t.Fatal(err)
	}
	if want := (actions.PreviousStatement{YearMonth: "2026-09", GrossVolumeCents: 1000000, CommissionCents: 50000, NetPayoutCents: 50000}); final.Previous == nil || *final.Previous != want {
		t.Errorf("final previous = %+v, want the full month %+v", final.Previous, want)
	}
}
