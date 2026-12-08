package feature_test

import (
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func portalURL(token string) string {
	return "/s/" + token
}

func portalAuditURL(token string, statementID int64) string {
	return fmt.Sprintf("/s/%s/statements/%d/audit.csv", token, statementID)
}

func portalPDFURL(token string, statementID int64) string {
	return fmt.Sprintf("/s/%s/statements/%d/statement.pdf", token, statementID)
}

func TestPortalShowsLatestClosedStatementOnlyToItsRep(t *testing.T) {
	client := tests.New(t)
	w, anaStmt, betoStmt := stBuildWorld(t, client)
	cfClose(t, client, w)

	// No admin login: the token alone opens Ana's portal.
	resp := client.Get(portalURL(w.ana.PortalToken)).AssertOK().
		AssertInertia("Portal/Show").
		AssertHeaderContains("Cache-Control", "no-store").
		AssertProp("workspace_name", w.fix.workspace.Name).
		AssertProp("rep_name", "Ana").
		AssertProp("rep_code", "ANA1").
		AssertProp("latest_closed.statement_id", anaStmt.ID).
		AssertProp("latest_closed.year_month", "2026-10").
		AssertProp("latest_closed.period_label", "octubre de 2026").
		AssertProp("latest_closed.period_status", "closed").
		AssertProp("latest_closed.gross_volume_cents", int64(181500)).
		AssertProp("latest_closed.commission_cents", int64(13500)).
		AssertProp("latest_closed.adjustments_cents", int64(-1500)).
		AssertProp("latest_closed.net_payout_cents", int64(12000)).
		AssertProp("latest_closed.iva_label", "IVA excluido").
		AssertProp("latest_closed.groups.0.category", "Bebidas").
		AssertProp("latest_closed.groups.0.payment_method", "Tarjeta").
		AssertProp("latest_closed.groups.0.commission_cents", int64(11000)).
		AssertProp("latest_closed.groups.1.commission_cents", int64(2500)).
		AssertPropMissing("portal_token").
		AssertPropMissing("workspace")
	if strings.Contains(resp.Body, `"portal_token"`) {
		t.Error("portal page props contain a bare portal_token field")
	}
	if strings.Contains(resp.Body, "BETO1") || strings.Contains(resp.Body, "Beto") {
		t.Error("portal page leaks another rep's data")
	}
	if pacing := resp.Prop[*actions.PortalPacing]("pacing"); pacing != nil {
		t.Errorf("pacing = %+v, want nil when nothing is in progress", pacing)
	}
	if history := resp.Prop[[]actions.PortalHistoryItem]("history"); len(history) != 0 {
		t.Errorf("history = %+v, want empty", history)
	}

	// Downloads ride the same token and reuse the frozen exports.
	auditResp := client.Get(portalAuditURL(w.ana.PortalToken, anaStmt.ID)).AssertOK().
		AssertDownload("auditoria-ANA1-2026-10.csv").
		AssertHeaderContains("Cache-Control", "no-store")
	_, rows := stParseCSV(t, auditResp.Body)
	var netRow map[string]string
	for _, row := range rows {
		if row["tipo"] == "total_a_pagar" {
			netRow = row
		}
	}
	if netRow == nil {
		t.Fatalf("portal audit csv missing total_a_pagar row in %v", rows)
	}
	if got := stCents(t, netRow, "comision_cents") + stCents(t, netRow, "ajuste_cents"); got != anaStmt.NetPayoutCents {
		t.Errorf("portal audit csv net = %d, want %d", got, anaStmt.NetPayoutCents)
	}

	pdfResp := client.Get(portalPDFURL(w.ana.PortalToken, anaStmt.ID)).AssertOK().
		AssertDownload("liquidacion-ANA1-2026-10.pdf").
		AssertHeaderContains("Cache-Control", "no-store")
	if !strings.HasPrefix(pdfResp.Body, "%PDF-") {
		t.Errorf("portal PDF body does not start with %%PDF-: %q", pdfResp.Body[:min(40, len(pdfResp.Body))])
	}
	if !strings.Contains(pdfResp.Body, "$ 120,00") {
		t.Error("portal PDF missing frozen net $ 120,00")
	}

	// One rep's token can never download another rep's statement.
	client.Get(portalAuditURL(w.ana.PortalToken, betoStmt.ID)).AssertNotFound()
	client.Get(portalPDFURL(w.ana.PortalToken, betoStmt.ID)).AssertNotFound()
	client.Get(portalAuditURL(w.beto.PortalToken, anaStmt.ID)).AssertNotFound()
	client.Get(portalPDFURL(w.beto.PortalToken, anaStmt.ID)).AssertNotFound()

	// The admin export URL still requires a login; the portal does not.
	client.Get(stURL(w, fmt.Sprintf("/statements/%d/audit.csv", anaStmt.ID))).AssertRedirect("/login")
}

func TestPortalRejectsInvalidAndUnknownTokensWith404(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	rep := client.Create(factories.Rep.For("workspace", own.workspace))
	period := client.Create(factories.Period.For("workspace", own.workspace), func(p *models.Period) {
		p.YearMonth = "2026-10"
		p.Status = models.PeriodClosed
	})
	stmt := client.Create(factories.Statement.For("workspace", own.workspace).For("period", period).For("rep", rep))

	unknown := strings.Repeat("0", 64)
	client.Get(portalURL(unknown)).AssertNotFound().
		AssertHeaderContains("Cache-Control", "no-store")
	client.Get(portalURL("nope")).AssertNotFound()
	client.Get(portalAuditURL(unknown, stmt.ID)).AssertNotFound()
	client.Get(portalPDFURL(unknown, stmt.ID)).AssertNotFound()
	// A real statement ID with a non-integer statement segment is a 404 too.
	client.Get(fmt.Sprintf("/s/%s/statements/abc/audit.csv", rep.PortalToken)).AssertNotFound()
	// The valid token still works after the misses.
	client.Get(portalURL(rep.PortalToken)).AssertOK()
}

func TestPortalEmptyStateAndRevokedTokens(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	rep := client.Create(factories.Rep.For("workspace", own.workspace), func(r *models.Rep) {
		r.Name = "Sin Liquidaciones"
	})

	resp := client.Get(portalURL(rep.PortalToken)).AssertOK().
		AssertInertia("Portal/Show").
		AssertHeaderContains("Cache-Control", "no-store").
		AssertProp("rep_name", "Sin Liquidaciones")
	if latest := resp.Prop[*actions.PortalStatement]("latest_closed"); latest != nil {
		t.Errorf("latest_closed = %+v, want nil", latest)
	}
	if inProgress := resp.Prop[*actions.PortalStatement]("in_progress"); inProgress != nil {
		t.Errorf("in_progress = %+v, want nil", inProgress)
	}
	if pacing := resp.Prop[*actions.PortalPacing]("pacing"); pacing != nil {
		t.Errorf("pacing = %+v, want nil", pacing)
	}
	if history := resp.Prop[[]actions.PortalHistoryItem]("history"); len(history) != 0 {
		t.Errorf("history = %+v, want empty", history)
	}

	// Revoking the token (emptying it) kills the old URL immediately.
	if err := model.Update(client.Context(), &rep, db.Values{"portal_token": ""}); err != nil {
		t.Fatalf("revoke token: %v", err)
	}
	client.Get(portalURL(rep.PortalToken)).AssertNotFound()

	// An inactive rep's portal answers 404 as well.
	inactive := client.Create(factories.Rep.For("workspace", own.workspace))
	if err := model.Update(client.Context(), &inactive, db.Values{"active": false}); err != nil {
		t.Fatalf("deactivate rep: %v", err)
	}
	client.Get(portalURL(inactive.PortalToken)).AssertNotFound()
}

func TestPortalInProgressPacingWithoutPreviousPeriod(t *testing.T) {
	client := tests.New(t)
	w, anaStmt, _ := stBuildWorld(t, client)

	// October is calculated but not closed: it is the in-progress
	// statement, paced through its latest movement day (the 6th)
	// with no previous period to compare against.
	resp := client.Get(portalURL(w.ana.PortalToken)).AssertOK().
		AssertInertia("Portal/Show").
		AssertProp("in_progress.statement_id", anaStmt.ID).
		AssertProp("in_progress.period_status", "review").
		AssertProp("in_progress.net_payout_cents", int64(12000))
	if latest := resp.Prop[*actions.PortalStatement]("latest_closed"); latest != nil {
		t.Errorf("latest_closed = %+v, want nil before any close", latest)
	}

	pacing := resp.Prop[*actions.PortalPacing]("pacing")
	if pacing == nil {
		t.Fatal("pacing = nil, want pacing for the in-progress period")
	}
	if pacing.PreviousYearMonth != nil {
		t.Errorf("previous_year_month = %q, want nil", *pacing.PreviousYearMonth)
	}
	if pacing.ThroughDay != 6 || pacing.DaysInMonth != 31 {
		t.Errorf("through/days = %d/%d, want 6/31", pacing.ThroughDay, pacing.DaysInMonth)
	}
	if pacing.CurrentGrossCents != 181500 || pacing.PreviousGrossCents != 0 {
		t.Errorf("gross current/previous = %d/%d, want 181500/0", pacing.CurrentGrossCents, pacing.PreviousGrossCents)
	}
	if pacing.CurrentCommissionCents != 13500 || pacing.PreviousCommissionCents != 0 {
		t.Errorf("commission current/previous = %d/%d, want 13500/0", pacing.CurrentCommissionCents, pacing.PreviousCommissionCents)
	}
	// 181500 * 31 / 6 = 937750 and 13500 * 31 / 6 = 69750 exactly.
	if pacing.ProjectedGrossCents != 937750 || pacing.ProjectedCommissionCents != 69750 {
		t.Errorf("projected gross/commission = %d/%d, want 937750/69750", pacing.ProjectedGrossCents, pacing.ProjectedCommissionCents)
	}
	if pacing.GrossChangeBps != nil || pacing.CommissionChangeBps != nil {
		t.Errorf("change bps = %v/%v, want nil/nil without a previous period", pacing.GrossChangeBps, pacing.CommissionChangeBps)
	}
}

func TestPortalPacingComparesSameDayOfPreviousPeriod(t *testing.T) {
	client := tests.New(t)
	w := buildCloseFlowWorld(t, client)
	cfAddPlan(t, client, w, &w.ana.ID, "2026-01", cfPlanRules(500, nil))

	// September (closed): days 5 and 10 at 100000 each, plus a day-15
	// movement that must fall outside the through-day-10 comparison.
	sept := client.Create(factories.Period.For("workspace", w.fix.workspace), func(p *models.Period) {
		p.YearMonth = "2026-09"
		p.Status = models.PeriodDraft
	})
	septImp := client.Create(
		factories.Import.For("workspace", w.fix.workspace).For("period", sept),
		func(m *models.Import) {
			m.SourceKind = models.SourcePrimarySales
			m.Status = models.ImportCompleted
			m.OriginalFilename = "ventas-sept.csv"
		},
	)
	addSeptTxn := func(gross int64, occurred string) {
		method := "Tarjeta"
		client.Create(
			factories.Transaction.For("workspace", w.fix.workspace).For("period", sept).For("import", septImp),
			func(txn *models.Transaction) {
				txn.RepID = &w.ana.ID
				txn.ClientName = "Distribuidora Sur"
				txn.PaymentMethod = &method
				txn.GrossCents = gross
				txn.OccurredOn = cfDate(t, occurred)
				txn.SourceKind = models.SourcePrimarySales
			},
		)
	}
	addSeptTxn(100000, "2026-09-05")
	addSeptTxn(100000, "2026-09-10")
	addSeptTxn(90000, "2026-09-15")

	septURL := workspaceURL(w.fix.workspace.ID, fmt.Sprintf("/periods/%d", sept.ID))
	client.ActingAs(&w.fix.owner).
		Post(workspaceURL(w.fix.workspace.ID, fmt.Sprintf("/periods/%d/calculate", sept.ID)), url.Values{}).
		AssertRedirect(septURL)
	client.ActingAs(&w.fix.owner).
		Post(workspaceURL(w.fix.workspace.ID, fmt.Sprintf("/periods/%d/close", sept.ID)), url.Values{}).
		AssertRedirect(septURL).
		AssertFlash("toast", "Período cerrado.")

	// October (in progress): days 5 and 10 only, so through-day is 10.
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 60000, "2026-10-05", string(models.SourcePrimarySales))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "", "Tarjeta", 50000, "2026-10-10", string(models.SourcePrimarySales))
	cfCalculate(t, client, w)

	resp := client.Get(portalURL(w.ana.PortalToken)).AssertOK().
		AssertInertia("Portal/Show").
		AssertProp("latest_closed.year_month", "2026-09").
		AssertProp("latest_closed.net_payout_cents", int64(14500)).
		AssertProp("in_progress.year_month", "2026-10").
		AssertProp("in_progress.net_payout_cents", int64(5500))

	pacing := resp.Prop[*actions.PortalPacing]("pacing")
	if pacing == nil {
		t.Fatal("pacing = nil, want pacing for the in-progress period")
	}
	if pacing.PreviousYearMonth == nil || *pacing.PreviousYearMonth != "2026-09" {
		t.Errorf("previous_year_month = %v, want 2026-09", pacing.PreviousYearMonth)
	}
	if pacing.ThroughDay != 10 || pacing.DaysInMonth != 31 {
		t.Errorf("through/days = %d/%d, want 10/31", pacing.ThroughDay, pacing.DaysInMonth)
	}
	if pacing.CurrentGrossCents != 110000 || pacing.PreviousGrossCents != 200000 {
		t.Errorf("gross current/previous = %d/%d, want 110000/200000 (day 15 excluded)", pacing.CurrentGrossCents, pacing.PreviousGrossCents)
	}
	if pacing.CurrentCommissionCents != 5500 || pacing.PreviousCommissionCents != 10000 {
		t.Errorf("commission current/previous = %d/%d, want 5500/10000", pacing.CurrentCommissionCents, pacing.PreviousCommissionCents)
	}
	if pacing.ProjectedGrossCents != 341000 || pacing.ProjectedCommissionCents != 17050 {
		t.Errorf("projected gross/commission = %d/%d, want 341000/17050", pacing.ProjectedGrossCents, pacing.ProjectedCommissionCents)
	}
	if pacing.GrossChangeBps == nil || *pacing.GrossChangeBps != -4500 {
		t.Errorf("gross change bps = %v, want -4500", pacing.GrossChangeBps)
	}
	if pacing.CommissionChangeBps == nil || *pacing.CommissionChangeBps != -4500 {
		t.Errorf("commission change bps = %v, want -4500", pacing.CommissionChangeBps)
	}
	if history := resp.Prop[[]actions.PortalHistoryItem]("history"); len(history) != 0 {
		t.Errorf("history = %+v, want empty", history)
	}
}

func TestRotatingPortalTokenInvalidatesOldTokenImmediately(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	foreign := buildAdminWorkspace(t, client)
	rep := client.Create(factories.Rep.For("workspace", own.workspace), func(r *models.Rep) {
		r.Code = "ROT1"
		r.Name = "Rotativo"
	})
	oldToken := rep.PortalToken
	rotateURL := workspaceURL(own.workspace.ID, fmt.Sprintf("/reps/%d/rotate-portal-token", rep.ID))

	client.Get(portalURL(oldToken)).AssertOK()

	// Guests, plain members, and other workspaces cannot rotate.
	client.Post(rotateURL, url.Values{}).AssertForbidden()
	client.ActingAs(&own.member).Post(rotateURL, url.Values{}).AssertForbidden()
	client.ActingAs(&foreign.owner).Post(rotateURL, url.Values{}).AssertNotFound()
	client.Get(portalURL(oldToken)).AssertOK()

	client.ActingAs(&own.owner).
		Post(rotateURL, url.Values{}).
		AssertRedirect(workspaceURL(own.workspace.ID, "/reps")).
		AssertFlash("toast", "Enlace del portal actualizado. El enlace anterior dejó de funcionar.")

	updated, err := model.Find[models.Rep](client.Context(), rep.ID)
	if err != nil {
		t.Fatalf("load rep after rotation: %v", err)
	}
	if updated.PortalToken == oldToken {
		t.Fatal("portal token unchanged after rotation")
	}
	if len(updated.PortalToken) != 64 {
		t.Errorf("new portal token length = %d, want 64", len(updated.PortalToken))
	}
	if _, err := hex.DecodeString(updated.PortalToken); err != nil {
		t.Errorf("new portal token is not hex: %v", err)
	}

	// The old token dies at once; the new one opens the portal.
	client.Get(portalURL(oldToken)).AssertNotFound()
	client.Get(portalURL(updated.PortalToken)).AssertOK()

	// Rotation is repeatable at any time.
	client.ActingAs(&own.owner).Post(rotateURL, url.Values{}).AssertRedirect(workspaceURL(own.workspace.ID, "/reps"))
	again, err := model.Find[models.Rep](client.Context(), rep.ID)
	if err != nil {
		t.Fatalf("load rep after second rotation: %v", err)
	}
	client.Get(portalURL(updated.PortalToken)).AssertNotFound()
	client.Get(portalURL(again.PortalToken)).AssertOK()
}
