package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

type closeFlowWorld struct {
	fix    adminFixture
	ana    models.Rep
	beto   models.Rep
	period models.Period
	imp    models.Import
}

func buildCloseFlowWorld(t *testing.T, client *laraveltest.Client) closeFlowWorld {
	t.Helper()

	w := closeFlowWorld{fix: buildAdminWorkspace(t, client)}
	w.ana = client.Create(factories.Rep.For("workspace", w.fix.workspace), func(r *models.Rep) {
		r.Code = "ANA1"
		r.Name = "Ana"
	})
	w.beto = client.Create(factories.Rep.For("workspace", w.fix.workspace), func(r *models.Rep) {
		r.Code = "BETO1"
		r.Name = "Beto"
	})
	w.period = client.Create(factories.Period.For("workspace", w.fix.workspace), func(p *models.Period) {
		p.YearMonth = "2026-10"
		p.Status = models.PeriodDraft
	})
	w.imp = client.Create(
		factories.Import.For("workspace", w.fix.workspace).For("period", w.period),
		func(m *models.Import) {
			m.SourceKind = models.SourcePrimarySales
			m.Status = models.ImportCompleted
			m.OriginalFilename = "ventas.csv"
		},
	)
	return w
}

func (w closeFlowWorld) periodsURL(suffix string) string {
	return workspaceURL(w.fix.workspace.ID, "/periods"+suffix)
}

func (w closeFlowWorld) showURL() string {
	return workspaceURL(w.fix.workspace.ID, fmt.Sprintf("/periods/%d", w.period.ID))
}

func cfStrPtr(s string) *string { return &s }

func cfDate(t *testing.T, s string) date.Date {
	t.Helper()
	d, err := date.Parse(s)
	if err != nil {
		t.Fatalf("parse date %q: %v", s, err)
	}
	return d
}

func cfPlanRules(defaultBps int, rateRules []any) map[string]any {
	if rateRules == nil {
		rateRules = []any{}
	}
	return map[string]any{
		"default_rate_bps": float64(defaultBps),
		"rate_rules":       rateRules,
		"promos":           []any{},
	}
}

func cfAddPlan(t *testing.T, client *laraveltest.Client, w closeFlowWorld, repID *int64, validFrom string, rules map[string]any) models.CommissionPlan {
	t.Helper()
	return client.Create(factories.CommissionPlan.For("workspace", w.fix.workspace), func(p *models.CommissionPlan) {
		p.RepID = repID
		p.Name = "Plan de prueba"
		p.ValidFrom = validFrom
		p.IvaMode = models.IvaNone
		p.IvaRateBps = 0
		p.SplitBps = 10000
		p.RulesJSON = db.NewJSON(rules)
	})
}

func cfAddTxn(t *testing.T, client *laraveltest.Client, w closeFlowWorld, imp models.Import, rep *models.Rep, clientName, rawCategory, method string, gross int64, occurred, kind string) models.Transaction {
	t.Helper()

	var repID *int64
	if rep != nil {
		repID = &rep.ID
	}
	var rawPtr, methodPtr *string
	if rawCategory != "" {
		rawPtr = cfStrPtr(rawCategory)
	}
	if method != "" {
		methodPtr = cfStrPtr(method)
	}
	return client.Create(
		factories.Transaction.For("workspace", w.fix.workspace).For("period", w.period).For("import", imp),
		func(txn *models.Transaction) {
			txn.RepID = repID
			txn.ClientName = clientName
			txn.RawCategory = rawPtr
			txn.PaymentMethod = methodPtr
			txn.GrossCents = gross
			txn.OccurredOn = cfDate(t, occurred)
			txn.SourceKind = models.SourceKind(kind)
		},
	)
}

func cfLoadPeriod(t *testing.T, client *laraveltest.Client, id int64) models.Period {
	t.Helper()
	period, err := model.Find[models.Period](client.Context(), id)
	if err != nil {
		t.Fatalf("load period %d: %v", id, err)
	}
	return period
}

func cfLoadStatement(t *testing.T, client *laraveltest.Client, periodID, repID int64) models.Statement {
	t.Helper()
	stmt, err := model.Query[models.Statement]().
		WhereEq("period_id", periodID).
		WhereEq("rep_id", repID).
		First(client.Context())
	if err != nil {
		t.Fatalf("load statement period %d rep %d: %v", periodID, repID, err)
	}
	return stmt
}

func cfWarningCodes(g actions.Guardrails) map[string]bool {
	codes := map[string]bool{}
	for _, warning := range g.Warnings {
		codes[warning.Code] = true
	}
	return codes
}

func TestPeriodCreateValidationAndGuestRedirect(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)

	client.Get(workspaceURL(own.workspace.ID, "/periods")).AssertRedirect("/login")

	client.ActingAs(&own.owner).
		Post(workspaceURL(own.workspace.ID, "/periods"), url.Values{"year_month": {"2026-10"}}).
		AssertRedirect(workspaceURL(own.workspace.ID, "/periods")).
		AssertFlash("toast", "Período creado.")
	client.AssertDatabaseHas("periods", db.Values{
		"workspace_id": own.workspace.ID,
		"year_month":   "2026-10",
		"status":       "draft",
	})

	createURL := workspaceURL(own.workspace.ID, "/periods/create")
	client.ActingAs(&own.owner).
		From(createURL).
		Post(workspaceURL(own.workspace.ID, "/periods"), url.Values{"year_month": {"2026-10"}}).
		AssertRedirectBackWithErrors("year_month").
		AssertInvalid("year_month")
	client.ActingAs(&own.owner).
		From(createURL).
		Post(workspaceURL(own.workspace.ID, "/periods"), url.Values{"year_month": {"2026-13"}}).
		AssertRedirectBackWithErrors("year_month").
		AssertInvalid("year_month")

	client.ActingAs(&own.member).
		Post(workspaceURL(own.workspace.ID, "/periods"), url.Values{"year_month": {"2026-11"}}).
		AssertForbidden()
	client.AssertDatabaseCount("periods", 1)
}

func TestPeriodShowGuardrailWarnings(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))

	// Primary reaches Oct 20, an unclassified client on Oct 5.
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "Bebidas", "Tarjeta", 100000, "2026-10-20", string(models.SourcePrimarySales))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Misterio SA", "", "Efectivo", 50000, "2026-10-05", string(models.SourcePrimarySales))

	resp := client.ActingAs(&w.fix.owner).
		Get(w.showURL()).
		AssertOK().
		AssertInertia("Periods/Show")
	g := resp.Prop[actions.Guardrails]("guardrails")
	codes := cfWarningCodes(g)
	if !codes["unclassified_items"] {
		t.Errorf("warnings = %v, want unclassified_items", g.Warnings)
	}
	if !codes["missing_secondary"] {
		t.Errorf("warnings = %v, want missing_secondary (primary only)", g.Warnings)
	}
	if len(g.Unclassified) != 1 || g.Unclassified[0].Subject != "Misterio SA" {
		t.Errorf("inbox = %+v, want Misterio SA", g.Unclassified)
	}
	if g.HasStatements || g.Balanced {
		t.Errorf("guardrails has_statements/balanced = %v/%v, want false/false before calculation", g.HasStatements, g.Balanced)
	}
	if g.PrimaryMaxDate != "2026-10-20" {
		t.Errorf("primary_max = %q, want 2026-10-20", g.PrimaryMaxDate)
	}

	// A secondary import lagging behind primary sales flips the warning.
	secondary := client.Create(
		factories.Import.For("workspace", w.fix.workspace).For("period", w.period),
		func(m *models.Import) {
			m.SourceKind = models.SourceSecondaryTransfers
			m.Status = models.ImportCompleted
		},
	)
	cfAddTxn(t, client, w, secondary, &w.ana, "Distribuidora Sur", "", "Transferencia", 40000, "2026-10-10", string(models.SourceSecondaryTransfers))

	resp = client.ActingAs(&w.fix.owner).
		Get(w.showURL()).
		AssertOK().
		AssertInertia("Periods/Show")
	g = resp.Prop[actions.Guardrails]("guardrails")
	codes = cfWarningCodes(g)
	if !codes["secondary_date_lag"] {
		t.Errorf("warnings = %v, want secondary_date_lag", g.Warnings)
	}
	if codes["missing_secondary"] {
		t.Errorf("warnings = %v, must not also say missing_secondary", g.Warnings)
	}
	for _, warning := range g.Warnings {
		if warning.Code == "secondary_date_lag" && warning.LagDays != 10 {
			t.Errorf("lag days = %d, want 10", warning.LagDays)
		}
	}
}

func TestCalculatePeriodViaHTTPMovesToReviewWithBalancedStatement(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	plan := cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 100000, "2026-10-05", string(models.SourcePrimarySales))

	client.ActingAs(&w.fix.owner).
		Post(w.periodsURL(fmt.Sprintf("/%d/calculate", w.period.ID)), url.Values{}).
		AssertRedirect(w.showURL()).
		AssertFlash("toast", "Cálculo en cola.")

	period := cfLoadPeriod(t, client, w.period.ID)
	if period.Status != models.PeriodReview {
		t.Errorf("period status = %q, want review after calculate", period.Status)
	}

	stmt := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if stmt.PlanID == nil || *stmt.PlanID != plan.ID {
		t.Errorf("statement plan = %v, want %d", stmt.PlanID, plan.ID)
	}
	if stmt.GrossVolumeCents != 100000 || stmt.CommissionCents != 5000 || stmt.AdjustmentsCents != 0 || stmt.NetPayoutCents != 5000 {
		t.Errorf("statement = gross %d commission %d adjustments %d net %d, want 100000/5000/0/5000",
			stmt.GrossVolumeCents, stmt.CommissionCents, stmt.AdjustmentsCents, stmt.NetPayoutCents)
	}
	if stmt.Status != models.StatementDraft {
		t.Errorf("statement status = %q, want draft before close", stmt.Status)
	}

	lines, err := model.Query[models.StatementLine]().WhereEq("statement_id", stmt.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 {
		t.Fatalf("lines = %d, want 1", len(lines))
	}
	line := lines[0]
	if line.BaseCents != 100000 || line.EffectiveRateBps != 500 || line.SplitBps != 10000 || line.CommissionCents != 5000 {
		t.Errorf("line = base %d rate %d split %d commission %d, want 100000/500/10000/5000",
			line.BaseCents, line.EffectiveRateBps, line.SplitBps, line.CommissionCents)
	}
	if !strings.Contains(line.Description, "Distribuidora Sur") {
		t.Errorf("line description = %q, want client name", line.Description)
	}

	resp := client.ActingAs(&w.fix.owner).Get(w.showURL()).AssertOK().AssertInertia("Periods/Show")
	g := resp.Prop[actions.Guardrails]("guardrails")
	if !g.HasStatements || !g.Balanced || g.Stale {
		t.Errorf("guardrails after calculate = %+v, want balanced and fresh", g)
	}
}

func TestCalculateEndpointQueuesCalculatePeriodJob(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	queued := queuetest.New(client)
	cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 100000, "2026-10-05", string(models.SourcePrimarySales))

	client.ActingAs(&w.fix.owner).
		Post(w.periodsURL(fmt.Sprintf("/%d/calculate", w.period.ID)), url.Values{}).
		AssertRedirect(w.showURL())

	queued.AssertPushed(func(job queuetest.Job[jobs.CalculatePeriodJob]) bool {
		return job.Job.PeriodID == w.period.ID
	})
	if period := cfLoadPeriod(t, client, w.period.ID); period.Status != models.PeriodDraft {
		t.Fatalf("period status = %q, want still draft while job is faked", period.Status)
	}

	client.Attempt(jobs.CalculatePeriodJob{PeriodID: w.period.ID}).AssertSucceeded()
	stmt := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if stmt.CommissionCents != 5000 {
		t.Errorf("statement commission after Attempt = %d, want 5000", stmt.CommissionCents)
	}
}

func TestUnclassifiedTaggingSavesRuleAndRecalcAppliesCategoryRate(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, []any{
		map[string]any{"payment_method": "", "category": "Bebidas", "rate_bps": float64(1000), "split_bps": nil},
	}))
	txn := cfAddTxn(t, client, w, w.imp, &w.ana, "Misterio SA", "", "Tarjeta", 100000, "2026-10-05", string(models.SourcePrimarySales))
	tagURL := w.periodsURL(fmt.Sprintf("/%d/unclassified-tags", w.period.ID))

	// Tagging as Unclassified itself is rejected.
	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(tagURL, url.Values{
			"pattern":       {"Misterio SA"},
			"category_name": {"Unclassified"},
			"match_type":    {"exact"},
			"priority":      {"0"},
		}).
		AssertRedirectBackWithErrors("category_name").
		AssertInvalid("category_name")

	client.ActingAs(&w.fix.owner).
		Post(tagURL, url.Values{
			"pattern":       {"Misterio SA"},
			"category_name": {"Bebidas"},
			"match_type":    {"exact"},
			"priority":      {"0"},
		}).
		AssertRedirect(w.showURL()).
		AssertFlash("toast", "Regla creada. Recalculá el período para aplicar la nueva categoría.")
	client.AssertDatabaseHas("category_rules", db.Values{
		"workspace_id":  w.fix.workspace.ID,
		"match_type":    "exact",
		"pattern":       "Misterio SA",
		"category_name": "Bebidas",
	})

	client.ActingAs(&w.fix.owner).
		Post(w.periodsURL(fmt.Sprintf("/%d/calculate", w.period.ID)), url.Values{}).
		AssertRedirect(w.showURL())

	updated, err := model.Find[models.Transaction](client.Context(), txn.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ResolvedCategory == nil || *updated.ResolvedCategory != "Bebidas" {
		t.Errorf("resolved_category = %v, want Bebidas after tagging + recalc", updated.ResolvedCategory)
	}
	stmt := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if stmt.CommissionCents != 10000 {
		t.Errorf("statement commission = %d, want 10000 (Bebidas rate 1000 bps on 100000)", stmt.CommissionCents)
	}
}

func cfCalculate(t *testing.T, client *laraveltest.Client, w closeFlowWorld) {
	t.Helper()
	client.ActingAs(&w.fix.owner).
		Post(w.periodsURL(fmt.Sprintf("/%d/calculate", w.period.ID)), url.Values{}).
		AssertRedirect(w.showURL())
}

func cfClose(t *testing.T, client *laraveltest.Client, w closeFlowWorld) {
	t.Helper()
	client.ActingAs(&w.fix.owner).
		Post(w.periodsURL(fmt.Sprintf("/%d/close", w.period.ID)), url.Values{}).
		AssertRedirect(w.showURL()).
		AssertFlash("toast", "Período cerrado.")
}

func TestAdjustmentValidationAndNetPayoutAfterRecalc(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	foreign := buildAdminWorkspace(t, client)
	foreignRep := client.Create(factories.Rep.For("workspace", foreign.workspace))
	cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 100000, "2026-10-05", string(models.SourcePrimarySales))
	adjURL := w.periodsURL(fmt.Sprintf("/%d/adjustments", w.period.ID))
	valid := url.Values{
		"rep_id":       {strconv.FormatInt(w.ana.ID, 10)},
		"amount_cents": {"-1000"},
		"reason":       {"Anticipo de quincena"},
	}

	noReason := url.Values{"rep_id": valid["rep_id"], "amount_cents": {"-1000"}}
	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(adjURL, noReason).
		AssertRedirectBackWithErrors("reason").
		AssertInvalid("reason")

	zero := url.Values{"rep_id": valid["rep_id"], "amount_cents": {"0"}, "reason": {"Nada"}}
	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(adjURL, zero).
		AssertRedirectBackWithErrors("amount_cents").
		AssertInvalid("amount_cents")

	foreignVals := url.Values{
		"rep_id":       {strconv.FormatInt(foreignRep.ID, 10)},
		"amount_cents": {"-1000"},
		"reason":       {"Ajeno"},
	}
	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(adjURL, foreignVals).
		AssertRedirectBackWithErrors("rep_id").
		AssertInvalid("rep_id")

	client.AssertDatabaseCount("adjustments", 0)

	client.ActingAs(&w.fix.owner).
		Post(adjURL, valid).
		AssertRedirect(w.showURL())
	client.AssertDatabaseHas("adjustments", db.Values{
		"workspace_id": w.fix.workspace.ID,
		"period_id":    w.period.ID,
		"rep_id":       w.ana.ID,
		"amount_cents": -1000,
		"reason":       "Anticipo de quincena",
		"created_by":   w.fix.owner.ID,
	})

	cfCalculate(t, client, w)
	stmt := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if stmt.CommissionCents != 5000 || stmt.AdjustmentsCents != -1000 || stmt.NetPayoutCents != 4000 {
		t.Errorf("statement = commission %d adjustments %d net %d, want 5000/-1000/4000",
			stmt.CommissionCents, stmt.AdjustmentsCents, stmt.NetPayoutCents)
	}
}

func TestCloseBlockedWhenStaleAndWithoutCalculation(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 100000, "2026-10-05", string(models.SourcePrimarySales))
	closeURL := w.periodsURL(fmt.Sprintf("/%d/close", w.period.ID))

	// No calculation yet: close must be blocked.
	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(closeURL, url.Values{}).
		AssertRedirectBackWithErrors("period").
		AssertInvalid("period")
	if period := cfLoadPeriod(t, client, w.period.ID); period.Status == models.PeriodClosed {
		t.Fatal("period closed without calculation")
	}

	cfCalculate(t, client, w)

	// Adjustment after calculate makes the draft stale.
	client.ActingAs(&w.fix.owner).
		Post(w.periodsURL(fmt.Sprintf("/%d/adjustments", w.period.ID)), url.Values{
			"rep_id":       {strconv.FormatInt(w.ana.ID, 10)},
			"amount_cents": {"500"},
			"reason":       {"Bono lanzamiento"},
		}).
		AssertRedirect(w.showURL())

	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(closeURL, url.Values{}).
		AssertRedirectBackWithErrors("period").
		AssertInvalid("period")
	if period := cfLoadPeriod(t, client, w.period.ID); period.Status == models.PeriodClosed {
		t.Fatal("stale period closed before recalculation")
	}

	// Recalculate, then delete the adjustment, recalculate again, close.
	cfCalculate(t, client, w)
	adj, err := model.Query[models.Adjustment]().WhereEq("period_id", w.period.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&w.fix.owner).
		Delete(w.periodsURL(fmt.Sprintf("/%d/adjustments/%d", w.period.ID, adj.ID))).
		AssertRedirect(w.showURL())
	client.AssertDatabaseMissing("adjustments", db.Values{"id": adj.ID})

	cfCalculate(t, client, w)
	cfClose(t, client, w)
	if period := cfLoadPeriod(t, client, w.period.ID); period.Status != models.PeriodClosed {
		t.Errorf("period status = %q, want closed after recalc + close", period.Status)
	}
}

func TestCloseFreezesStatementsAndBlocksAllMutations(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	plan := cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 100000, "2026-10-05", string(models.SourcePrimarySales))

	// Adjustment before close so the frozen statement carries it.
	client.ActingAs(&w.fix.owner).
		Post(w.periodsURL(fmt.Sprintf("/%d/adjustments", w.period.ID)), url.Values{
			"rep_id":       {strconv.FormatInt(w.ana.ID, 10)},
			"amount_cents": {"250"},
			"reason":       {"Bono"},
		}).
		AssertRedirect(w.showURL())

	cfCalculate(t, client, w)
	cfClose(t, client, w)

	period := cfLoadPeriod(t, client, w.period.ID)
	if period.Status != models.PeriodClosed || period.ClosedAt == nil {
		t.Fatalf("period = status %q closed_at %v, want closed with timestamp", period.Status, period.ClosedAt)
	}
	stmt := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if stmt.Status != models.StatementFinal {
		t.Fatalf("statement status = %q, want final", stmt.Status)
	}
	shown := client.ActingAs(&w.fix.owner).Get(w.showURL()).AssertOK().
		Prop[[]struct {
		StatusLabel string `json:"status_label"`
	}]("statements")
	if len(shown) != 1 || shown[0].StatusLabel != models.StatementFinal.Label() {
		t.Errorf("period screen statements = %+v, want the PDF's label %q", shown, models.StatementFinal.Label())
	}
	if stmt.CommissionCents != 5000 || stmt.AdjustmentsCents != 250 || stmt.NetPayoutCents != 5250 {
		t.Fatalf("frozen statement = %d/%d/%d, want 5000/250/5250", stmt.CommissionCents, stmt.AdjustmentsCents, stmt.NetPayoutCents)
	}
	adj, err := model.Query[models.Adjustment]().WhereEq("period_id", w.period.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Every mutation is blocked on a closed period.
	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(w.periodsURL(fmt.Sprintf("/%d/calculate", w.period.ID)), url.Values{}).
		AssertRedirectBackWithErrors("period").
		AssertInvalid("period")
	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(w.periodsURL(fmt.Sprintf("/%d/close", w.period.ID)), url.Values{}).
		AssertRedirectBackWithErrors("period").
		AssertInvalid("period")
	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(w.periodsURL(fmt.Sprintf("/%d/adjustments", w.period.ID)), url.Values{
			"rep_id":       {strconv.FormatInt(w.ana.ID, 10)},
			"amount_cents": {"100"},
			"reason":       {"Tarde"},
		}).
		AssertRedirectBackWithErrors("period").
		AssertInvalid("period")
	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Delete(w.periodsURL(fmt.Sprintf("/%d/adjustments/%d", w.period.ID, adj.ID))).
		AssertRedirectBackWithErrors("period").
		AssertInvalid("period")
	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(w.periodsURL(fmt.Sprintf("/%d/unclassified-tags", w.period.ID)), url.Values{
			"pattern":       {"Nuevo SA"},
			"category_name": {"Bebidas"},
			"match_type":    {"exact"},
			"priority":      {"0"},
		}).
		AssertRedirectBackWithErrors("period").
		AssertInvalid("period")

	// Later plan edits and job attempts cannot mutate the frozen snapshot.
	if err := model.Update(client.Context(), &plan, db.Values{
		"split_bps":  5000,
		"rules_json": db.NewJSON(cfPlanRules(9000, nil)),
	}); err != nil {
		t.Fatal(err)
	}
	client.Attempt(jobs.CalculatePeriodJob{PeriodID: w.period.ID}).AssertSucceeded()

	after := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if after.CommissionCents != stmt.CommissionCents || after.NetPayoutCents != stmt.NetPayoutCents || after.Status != models.StatementFinal {
		t.Errorf("frozen statement mutated: before %+v after %+v", stmt, after)
	}
	lines, err := model.Query[models.StatementLine]().WhereEq("statement_id", stmt.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0].CommissionCents != 5000 || lines[0].EffectiveRateBps != 500 {
		t.Errorf("frozen lines = %+v, want one 5000-cent line at 500 bps", lines)
	}
	client.AssertDatabaseCount("adjustments", 1)
}

func TestAttachImportToPeriodProcessesIntoThatPeriod(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildCloseFlowWorld(t, client)
	template := client.Create(
		factories.ImportTemplate.For("workspace", w.fix.workspace),
		func(m *models.ImportTemplate) {
			m.Name = "Ventas POS"
			m.SourceKind = models.SourcePrimarySales
			m.ColumnMapJSON = db.NewJSON(latamMappingMap())
			m.FilterRulesJSON = db.NewJSON(map[string]any{"exclude": []any{}})
		},
	)

	client.ActingAs(&w.fix.owner).Upload(
		w.periodsURL(fmt.Sprintf("/%d/imports", w.period.ID)),
		url.Values{"template_id": {strconv.FormatInt(template.ID, 10)}},
		webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(latamUploadCSV)},
	).AssertRedirect(w.showURL())

	client.AssertDatabaseHas("imports", db.Values{
		"workspace_id": w.fix.workspace.ID,
		"period_id":    w.period.ID,
		"template_id":  template.ID,
		"source_kind":  "primary_sales",
		"status":       "completed",
	})
	count, err := model.Query[models.Transaction]().WhereEq("period_id", w.period.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Errorf("transactions in period = %d, want 3 (template has no exclusion filters)", count)
	}
}

func TestPeriodIsolationAndMemberReadOnly(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	foreign := buildAdminWorkspace(t, client)

	client.ActingAs(&foreign.owner).Get(w.showURL()).AssertNotFound()
	client.ActingAs(&foreign.owner).
		Post(w.periodsURL(fmt.Sprintf("/%d/calculate", w.period.ID)), url.Values{}).
		AssertNotFound()
	client.ActingAs(&foreign.owner).
		Post(w.periodsURL(fmt.Sprintf("/%d/adjustments", w.period.ID)), url.Values{
			"rep_id":       {strconv.FormatInt(w.ana.ID, 10)},
			"amount_cents": {"100"},
			"reason":       {"Ajeno"},
		}).
		AssertNotFound()

	client.ActingAs(&w.fix.member).
		Get(w.showURL()).
		AssertOK().
		AssertInertia("Periods/Show").
		AssertProp("canWrite", false)
	client.ActingAs(&w.fix.member).
		Post(w.periodsURL(fmt.Sprintf("/%d/calculate", w.period.ID)), url.Values{}).
		AssertForbidden()
	client.ActingAs(&w.fix.member).
		Post(w.periodsURL(fmt.Sprintf("/%d/close", w.period.ID)), url.Values{}).
		AssertForbidden()
}

func TestDestroyPeriodGuards(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)

	// Period with an import cannot be deleted.
	client.ActingAs(&w.fix.owner).
		Delete(w.showURL()).
		AssertForbidden()
	client.AssertDatabaseHas("periods", db.Values{"id": w.period.ID, "workspace_id": w.fix.workspace.ID})

	empty := client.Create(factories.Period.For("workspace", w.fix.workspace), func(p *models.Period) {
		p.YearMonth = "2026-11"
		p.Status = models.PeriodDraft
	})
	client.ActingAs(&w.fix.owner).
		Delete(workspaceURL(w.fix.workspace.ID, fmt.Sprintf("/periods/%d", empty.ID))).
		AssertRedirect(workspaceURL(w.fix.workspace.ID, "/periods"))
	client.AssertDatabaseMissing("periods", db.Values{"id": empty.ID})
}

func TestMissingPlanBlocksCloseUntilPlanExists(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	// Ana has a transaction but no plan in effect for 2026-10.
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 100000, "2026-10-05", string(models.SourcePrimarySales))

	cfCalculate(t, client, w)
	if period := cfLoadPeriod(t, client, w.period.ID); period.Status != models.PeriodReview {
		t.Fatalf("period status = %q, want review with missing-plan warning", period.Status)
	}
	resp := client.ActingAs(&w.fix.owner).Get(w.showURL()).AssertOK().AssertInertia("Periods/Show")
	g := resp.Prop[actions.Guardrails]("guardrails")
	if !cfWarningCodes(g)["missing_plan"] {
		t.Errorf("warnings = %v, want missing_plan", g.Warnings)
	}

	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(w.periodsURL(fmt.Sprintf("/%d/close", w.period.ID)), url.Values{}).
		AssertRedirectBackWithErrors("period").
		AssertInvalid("period")

	cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))
	cfCalculate(t, client, w)
	cfClose(t, client, w)
	stmt := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if stmt.CommissionCents != 5000 {
		t.Errorf("statement commission = %d, want 5000 after plan created", stmt.CommissionCents)
	}
}

func TestCloseBlockedWhenTransactionAddedAfterCalculate(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 100000, "2026-10-05", string(models.SourcePrimarySales))
	cfCalculate(t, client, w)

	// A late transaction (e.g. from a second import) stales the draft.
	cfAddTxn(t, client, w, w.imp, &w.ana, "Quiosco Norte", "", "Tarjeta", 20000, "2026-10-06", string(models.SourcePrimarySales))

	client.ActingAs(&w.fix.owner).
		From(w.showURL()).
		Post(w.periodsURL(fmt.Sprintf("/%d/close", w.period.ID)), url.Values{}).
		AssertRedirectBackWithErrors("period").
		AssertInvalid("period")

	cfCalculate(t, client, w)
	cfClose(t, client, w)
	stmt := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if stmt.GrossVolumeCents != 120000 || stmt.CommissionCents != 6000 {
		t.Errorf("statement = gross %d commission %d, want 120000/6000 after recalc", stmt.GrossVolumeCents, stmt.CommissionCents)
	}
}
