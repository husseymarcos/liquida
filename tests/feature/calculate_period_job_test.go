package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestCalculatePeriodJobIsIdempotentAndClosedPeriodIsNoOp(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	plan := cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 100000, "2026-10-05", string(models.SourcePrimarySales))

	client.Attempt(jobs.CalculatePeriodJob{PeriodID: w.period.ID}).AssertSucceeded()
	client.Attempt(jobs.CalculatePeriodJob{PeriodID: w.period.ID}).AssertSucceeded()

	count, err := model.Query[models.Statement]().WhereEq("period_id", w.period.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("statements after two attempts = %d, want 1 (idempotent)", count)
	}
	stmt := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if stmt.CommissionCents != 5000 {
		t.Fatalf("commission = %d, want 5000", stmt.CommissionCents)
	}

	// A plan edit before close is picked up by the next calculation.
	if err := model.Update(client.Context(), &plan, db.Values{
		"rules_json": db.NewJSON(cfPlanRules(1000, nil)),
	}); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.CalculatePeriodJob{PeriodID: w.period.ID}).AssertSucceeded()
	stmt = cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if stmt.CommissionCents != 10000 {
		t.Fatalf("commission after plan edit + recalc = %d, want 10000", stmt.CommissionCents)
	}

	// Close, then edit the plan again: the job must not touch the freeze.
	cfClose(t, client, w)
	if err := model.Update(client.Context(), &plan, db.Values{
		"rules_json": db.NewJSON(cfPlanRules(2000, nil)),
	}); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.CalculatePeriodJob{PeriodID: w.period.ID}).AssertSucceeded()
	stmt = cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if stmt.CommissionCents != 10000 || stmt.Status != models.StatementFinal {
		t.Errorf("closed statement after job = commission %d status %q, want 10000/final", stmt.CommissionCents, stmt.Status)
	}
	count, err = model.Query[models.Statement]().WhereEq("period_id", w.period.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("statements after closed job attempt = %d, want 1", count)
	}
}

func TestCalculatePeriodJobMissingPeriodIsDeleted(t *testing.T) {
	client := tests.New(t)
	_ = buildCloseFlowWorld(t, client)
	_ = factories.Workspace

	client.Attempt(jobs.CalculatePeriodJob{PeriodID: 999999}).AssertDeleted()
}
