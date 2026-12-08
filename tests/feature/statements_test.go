package feature_test

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func stAddPlan(t *testing.T, client *laraveltest.Client, w closeFlowWorld, repID *int64, ivaMode models.IvaMode, ivaRateBps int, rules map[string]any) models.CommissionPlan {
	t.Helper()
	return client.Create(factories.CommissionPlan.For("workspace", w.fix.workspace), func(p *models.CommissionPlan) {
		p.RepID = repID
		p.Name = "Plan de prueba"
		p.ValidFrom = "2026-01"
		p.IvaMode = ivaMode
		p.IvaRateBps = ivaRateBps
		p.SplitBps = 10000
		p.RulesJSON = db.NewJSON(rules)
	})
}

func stPlanRules(defaultBps int, rateRules, promos []any) map[string]any {
	if rateRules == nil {
		rateRules = []any{}
	}
	if promos == nil {
		promos = []any{}
	}
	return map[string]any{
		"default_rate_bps": float64(defaultBps),
		"rate_rules":       rateRules,
		"promos":           promos,
	}
}

// stBuildWorld calculates October 2026 for two reps: Ana under an
// IVA-excluded plan with a Bebidas rate, a Tarjeta promo and a -1500
// adjustment (gross 181500, commission 13500, net 12000), and Beto
// under an IVA-included plan (gross 200000, commission 8000, net 8000).
func stBuildWorld(t *testing.T, client *laraveltest.Client) (closeFlowWorld, models.Statement, models.Statement) {
	t.Helper()
	w := buildCloseFlowWorld(t, client)

	stAddPlan(t, client, w, &w.ana.ID, models.IvaExcluded, 2100, stPlanRules(500,
		[]any{map[string]any{"payment_method": "", "category": "Bebidas", "rate_bps": float64(1000), "split_bps": nil}},
		[]any{map[string]any{"payment_method": "Tarjeta", "category": "", "extra_bps": float64(100), "start_date": "2026-10-01", "end_date": "2026-10-31"}},
	))
	stAddPlan(t, client, w, &w.beto.ID, models.IvaIncluded, 2100, stPlanRules(400, nil, nil))

	cfAddTxn(t, client, w, w.imp, &w.ana, "Distribuidora Sur", "Bebidas", "Tarjeta", 121000, "2026-10-05", string(models.SourcePrimarySales))
	cfAddTxn(t, client, w, w.imp, &w.ana, "Kiosco Martín", "", "Efectivo", 60500, "2026-10-06", string(models.SourcePrimarySales))
	cfAddTxn(t, client, w, w.imp, &w.beto, "Mayorista Norte", "", "Tarjeta", 200000, "2026-10-07", string(models.SourcePrimarySales))

	client.Create(
		factories.Adjustment.For("workspace", w.fix.workspace).For("period", w.period).For("rep", w.ana).For("creator", w.fix.owner),
		func(adj *models.Adjustment) {
			adj.AmountCents = -1500
			adj.Reason = "Anticipo de quincena"
		},
	)

	cfCalculate(t, client, w)

	anaStmt := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	betoStmt := cfLoadStatement(t, client, w.period.ID, w.beto.ID)
	if anaStmt.GrossVolumeCents != 181500 || anaStmt.CommissionCents != 13500 || anaStmt.AdjustmentsCents != -1500 || anaStmt.NetPayoutCents != 12000 {
		t.Fatalf("Ana statement = gross %d commission %d adjustments %d net %d, want 181500/13500/-1500/12000",
			anaStmt.GrossVolumeCents, anaStmt.CommissionCents, anaStmt.AdjustmentsCents, anaStmt.NetPayoutCents)
	}
	if betoStmt.GrossVolumeCents != 200000 || betoStmt.CommissionCents != 8000 || betoStmt.NetPayoutCents != 8000 {
		t.Fatalf("Beto statement = gross %d commission %d net %d, want 200000/8000/8000",
			betoStmt.GrossVolumeCents, betoStmt.CommissionCents, betoStmt.NetPayoutCents)
	}
	return w, anaStmt, betoStmt
}

func stURL(w closeFlowWorld, suffix string) string {
	return workspaceURL(w.fix.workspace.ID, fmt.Sprintf("/periods/%d%s", w.period.ID, suffix))
}

func stParseCSV(t *testing.T, body string) ([]string, []map[string]string) {
	t.Helper()
	records, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatalf("parse audit csv: %v\nbody:\n%s", err, body)
	}
	if len(records) == 0 {
		t.Fatal("audit csv is empty")
	}
	rows := make([]map[string]string, 0, len(records)-1)
	for _, record := range records[1:] {
		row := map[string]string{}
		for i, header := range records[0] {
			if i < len(record) {
				row[header] = record[i]
			}
		}
		rows = append(rows, row)
	}
	return records[0], rows
}

func stCents(t *testing.T, row map[string]string, column string) int64 {
	t.Helper()
	value, err := strconv.ParseInt(row[column], 10, 64)
	if err != nil {
		t.Fatalf("column %s = %q, want integer cents", column, row[column])
	}
	return value
}

func TestAuditCSVMatchesFrozenStatementToTheCent(t *testing.T) {
	client := tests.New(t)
	w, anaStmt, _ := stBuildWorld(t, client)
	csvURL := stURL(w, fmt.Sprintf("/statements/%d/audit.csv", anaStmt.ID))

	client.Get(csvURL).AssertRedirect("/login")

	resp := client.ActingAs(&w.fix.owner).Get(csvURL).AssertOK().
		AssertDownload("auditoria-ANA1-2026-10.csv").
		AssertHeaderContains("Content-Type", "text/csv")

	header, rows := stParseCSV(t, resp.Body)
	if strings.Join(header, ",") != strings.Join(actions.AuditCSVColumns, ",") {
		t.Fatalf("csv header = %v, want %v", header, actions.AuditCSVColumns)
	}

	var lineas, ajustes []map[string]string
	totals := map[string]map[string]string{}
	for _, row := range rows {
		switch row["tipo"] {
		case "linea":
			lineas = append(lineas, row)
		case "ajuste":
			ajustes = append(ajustes, row)
		default:
			totals[row["tipo"]] = row
		}
	}
	if len(lineas) != 2 || len(ajustes) != 1 {
		t.Fatalf("csv rows: %d linea, %d ajuste; want 2/1 (rows=%v)", len(lineas), len(ajustes), rows)
	}

	first := lineas[0]
	wantFirst := map[string]string{
		"fecha":             "2026-10-05",
		"cliente":           "Distribuidora Sur",
		"categoria":         "Bebidas",
		"metodo_pago":       "Tarjeta",
		"monto_bruto_cents": "121000",
		"base_cents":        "100000",
		"tasa_bps":          "1100",
		"promo_bps":         "100",
		"reparto_bps":       "10000",
		"iva_modo":          "excluded",
		"iva_ajustado":      "true",
		"comision_cents":    "11000",
	}
	for column, want := range wantFirst {
		if got := first[column]; got != want {
			t.Errorf("first line %s = %q, want %q", column, got, want)
		}
	}
	if second := lineas[1]; second["cliente"] != "Kiosco Martín" || second["base_cents"] != "50000" || second["comision_cents"] != "2500" {
		t.Errorf("second line = %v, want Kiosco Martín base 50000 commission 2500", second)
	}
	if ajustes[0]["ajuste_cents"] != "-1500" || ajustes[0]["motivo"] != "Anticipo de quincena" {
		t.Errorf("adjustment row = %v, want -1500 Anticipo de quincena", ajustes[0])
	}

	var lineSum, grossSum int64
	for _, row := range lineas {
		lineSum += stCents(t, row, "comision_cents")
		grossSum += stCents(t, row, "monto_bruto_cents")
	}
	if lineSum != anaStmt.CommissionCents {
		t.Errorf("csv line sum = %d, want statement commission %d", lineSum, anaStmt.CommissionCents)
	}
	if grossSum != anaStmt.GrossVolumeCents {
		t.Errorf("csv gross sum = %d, want statement gross %d", grossSum, anaStmt.GrossVolumeCents)
	}
	totalPagar := totals["total_a_pagar"]
	if totalPagar == nil {
		t.Fatalf("missing total_a_pagar row in %v", rows)
	}
	if got := stCents(t, totalPagar, "comision_cents"); got != anaStmt.CommissionCents {
		t.Errorf("total_a_pagar comision = %d, want %d", got, anaStmt.CommissionCents)
	}
	if got := stCents(t, totalPagar, "ajuste_cents"); got != anaStmt.AdjustmentsCents {
		t.Errorf("total_a_pagar ajuste = %d, want %d", got, anaStmt.AdjustmentsCents)
	}
	if anaStmt.CommissionCents+anaStmt.AdjustmentsCents != anaStmt.NetPayoutCents {
		t.Errorf("frozen statement does not add up: %d + %d != %d", anaStmt.CommissionCents, anaStmt.AdjustmentsCents, anaStmt.NetPayoutCents)
	}

	// Any workspace member may view; outsiders and wrong-period URLs 404.
	client.ActingAs(&w.fix.member).Get(csvURL).AssertOK()
	foreign := buildAdminWorkspace(t, client)
	client.ActingAs(&foreign.owner).Get(csvURL).AssertNotFound()
	otherPeriod := client.Create(factories.Period.For("workspace", w.fix.workspace), func(p *models.Period) {
		p.YearMonth = "2026-11"
	})
	wrongPeriodURL := workspaceURL(w.fix.workspace.ID, fmt.Sprintf("/periods/%d/statements/%d/audit.csv", otherPeriod.ID, anaStmt.ID))
	client.ActingAs(&w.fix.owner).Get(wrongPeriodURL).AssertNotFound()
}

func TestRenderStatementPDFJobRendersPDFAndCSVToTheCent(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w, anaStmt, _ := stBuildWorld(t, client)
	queued := queuetest.New(client)

	renderURL := stURL(w, fmt.Sprintf("/statements/%d/render-pdf", anaStmt.ID))
	client.ActingAs(&w.fix.owner).
		Post(renderURL, url.Values{}).
		AssertRedirect(w.showURL()).
		AssertFlash("toast", "Generación del PDF en cola. Cuando termine, vas a poder descargarlo desde la liquidación.")
	queued.AssertPushed(func(job queuetest.Job[jobs.RenderStatementPDFJob]) bool {
		return job.Job.StatementID == anaStmt.ID
	})

	// Members can view but not queue renders.
	client.ActingAs(&w.fix.member).Post(renderURL, url.Values{}).AssertForbidden()

	statement := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if statement.PdfPath != nil {
		t.Fatalf("pdf_path = %v while job is faked, want nil", *statement.PdfPath)
	}

	client.Attempt(jobs.RenderStatementPDFJob{StatementID: anaStmt.ID}).AssertSucceeded()

	statement = cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if statement.PdfPath == nil || statement.CsvPath == nil {
		t.Fatalf("after job: pdf_path=%v csv_path=%v, want both set", statement.PdfPath, statement.CsvPath)
	}

	pdfBytes, err := storage.Get(client.Context(), *statement.PdfPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatalf("stored file is not a PDF: %q", pdfBytes[:min(40, len(pdfBytes))])
	}
	pdfText := string(pdfBytes)
	for _, want := range []string{"octubre", "Ana", "$ 120,00", "$ 135,00", "$ 1.815,00", "IVA excluido", "+1 %", "Verificaci"} {
		if !strings.Contains(pdfText, want) {
			t.Errorf("rendered PDF missing %q", want)
		}
	}

	csvBytes, err := storage.Get(client.Context(), *statement.CsvPath)
	if err != nil {
		t.Fatal(err)
	}
	_, rows := stParseCSV(t, string(csvBytes))
	var netRow map[string]string
	for _, row := range rows {
		if row["tipo"] == "total_a_pagar" {
			netRow = row
		}
	}
	if netRow == nil {
		t.Fatal("stored CSV missing total_a_pagar row")
	}
	if got := stCents(t, netRow, "comision_cents") + stCents(t, netRow, "ajuste_cents"); got != statement.NetPayoutCents {
		t.Errorf("stored CSV net = %d, want frozen net %d", got, statement.NetPayoutCents)
	}

	pdfURL := stURL(w, fmt.Sprintf("/statements/%d/statement.pdf", anaStmt.ID))
	resp := client.ActingAs(&w.fix.owner).Get(pdfURL).AssertOK().
		AssertDownload("liquidacion-ANA1-2026-10.pdf").
		AssertHeaderContains("Content-Type", "application/pdf")
	if !strings.HasPrefix(resp.Body, "%PDF-") {
		t.Errorf("downloaded PDF body does not start with %%PDF-: %q", resp.Body[:min(40, len(resp.Body))])
	}
}

func TestStatementPDFDownloadRendersOnDemand(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w, anaStmt, _ := stBuildWorld(t, client)

	pdfURL := stURL(w, fmt.Sprintf("/statements/%d/statement.pdf", anaStmt.ID))
	resp := client.ActingAs(&w.fix.owner).Get(pdfURL).AssertOK().
		AssertDownload("liquidacion-ANA1-2026-10.pdf")
	if !strings.HasPrefix(resp.Body, "%PDF-") {
		t.Errorf("on-demand PDF body does not start with %%PDF-: %q", resp.Body[:min(40, len(resp.Body))])
	}
	if !strings.Contains(resp.Body, "$ 120,00") {
		t.Error("on-demand PDF missing frozen net payout $ 120,00")
	}
	statement := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if statement.PdfPath == nil {
		t.Error("pdf_path still nil after on-demand render")
	}
}

func TestTotalCompanySeparatesIVAModesAndPDFMatches(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w, anaStmt, betoStmt := stBuildWorld(t, client)
	cfClose(t, client, w)

	pageURL := stURL(w, "/total-company")
	client.Get(pageURL).AssertRedirect("/login")

	resp := client.ActingAs(&w.fix.owner).Get(pageURL).AssertOK().AssertInertia("Periods/TotalCompany")
	sections := resp.Prop[[]actions.CompanySection]("sections")
	if len(sections) != 2 {
		t.Fatalf("sections = %+v, want included and excluded sections", sections)
	}
	byMode := map[models.IvaMode]actions.CompanySection{}
	for _, section := range sections {
		byMode[section.IvaMode] = section
	}
	excluded, ok := byMode[models.IvaExcluded]
	if !ok {
		t.Fatalf("missing excluded section in %+v", sections)
	}
	if excluded.Label != "IVA excluido" || excluded.RepCount != 1 ||
		excluded.GrossVolumeCents != 181500 || excluded.CommissionCents != 13500 ||
		excluded.AdjustmentsCents != -1500 || excluded.NetPayoutCents != 12000 {
		t.Errorf("excluded section = %+v, want Ana subtotal 181500/13500/-1500/12000", excluded)
	}
	if len(excluded.Rows) != 1 || excluded.Rows[0].StatementID != anaStmt.ID || excluded.Rows[0].RepName != "Ana" {
		t.Errorf("excluded rows = %+v, want Ana row for statement %d", excluded.Rows, anaStmt.ID)
	}
	included, ok := byMode[models.IvaIncluded]
	if !ok {
		t.Fatalf("missing included section in %+v", sections)
	}
	if included.Label != "IVA incluido" || included.NetPayoutCents != 8000 || len(included.Rows) != 1 || included.Rows[0].StatementID != betoStmt.ID {
		t.Errorf("included section = %+v, want Beto subtotal net 8000", included)
	}

	foreign := buildAdminWorkspace(t, client)
	client.ActingAs(&foreign.owner).Get(pageURL).AssertNotFound()

	pdfURL := stURL(w, "/total-company.pdf")
	pdfResp := client.ActingAs(&w.fix.owner).Get(pdfURL).AssertOK().
		AssertDownload("total-empresa-2026-10.pdf").
		AssertHeaderContains("Content-Type", "application/pdf")
	if !strings.HasPrefix(pdfResp.Body, "%PDF-") {
		t.Fatalf("company PDF body does not start with %%PDF-: %q", pdfResp.Body[:min(40, len(pdfResp.Body))])
	}
	for _, want := range []string{"Total de la empresa", "IVA incluido", "IVA excluido", "$ 120,00", "$ 80,00", "Subtotal"} {
		if !strings.Contains(pdfResp.Body, want) {
			t.Errorf("company PDF missing %q", want)
		}
	}
	if strings.Contains(pdfResp.Body, "$ 200,00") {
		t.Error("company PDF silently summed across IVA modes ($ 200,00)")
	}
}

func TestExportsStayFrozenAfterPlanEditPostClose(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w, anaStmt, _ := stBuildWorld(t, client)
	cfClose(t, client, w)

	plan, err := model.Query[models.CommissionPlan]().
		WhereEq("workspace_id", w.fix.workspace.ID).
		WhereEq("rep_id", w.ana.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &plan, db.Values{
		"rules_json": db.NewJSON(stPlanRules(9900, nil, nil)),
	}); err != nil {
		t.Fatal(err)
	}

	csvURL := stURL(w, fmt.Sprintf("/statements/%d/audit.csv", anaStmt.ID))
	resp := client.ActingAs(&w.fix.owner).Get(csvURL).AssertOK()
	_, rows := stParseCSV(t, resp.Body)
	var lineSum int64
	for _, row := range rows {
		if row["tipo"] == "linea" {
			lineSum += stCents(t, row, "comision_cents")
		}
	}
	if lineSum != 13500 {
		t.Errorf("csv line sum after plan edit = %d, want frozen 13500", lineSum)
	}

	client.Attempt(jobs.RenderStatementPDFJob{StatementID: anaStmt.ID}).AssertSucceeded()
	statement := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	pdfBytes, err := storage.Get(client.Context(), *statement.PdfPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(pdfBytes), "$ 120,00") {
		t.Error("PDF after plan edit missing frozen net $ 120,00")
	}
	if strings.Contains(string(pdfBytes), "$ 1.485,00") {
		t.Error("PDF picked up the edited plan instead of the frozen snapshot")
	}
}

func TestAuditCSVRejectsUnbalancedStatement(t *testing.T) {
	client := tests.New(t)
	own := buildAdminWorkspace(t, client)
	period := client.Create(factories.Period.For("workspace", own.workspace), func(p *models.Period) {
		p.YearMonth = "2026-10"
	})
	rep := client.Create(factories.Rep.For("workspace", own.workspace))
	statement := client.Create(
		factories.Statement.For("workspace", own.workspace).For("period", period).For("rep", rep),
		func(s *models.Statement) {
			s.GrossVolumeCents = 1000
			s.CommissionCents = 999999
			s.NetPayoutCents = 999999
		},
	)
	client.Create(
		factories.StatementLine.For("workspace", own.workspace).For("statement", statement),
		func(line *models.StatementLine) {
			line.BaseCents = 1000
			line.CommissionCents = 100
		},
	)

	csvURL := workspaceURL(own.workspace.ID, fmt.Sprintf("/periods/%d/statements/%d/audit.csv", period.ID, statement.ID))
	client.ActingAs(&own.owner).Get(csvURL).AssertInternalServerError()
}
