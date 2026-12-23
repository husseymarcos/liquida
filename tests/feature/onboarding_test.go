package feature_test

import (
	"net/url"
	"strconv"
	"testing"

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

const firstSalesCSV = "Fecha;Vendedor;Cliente;Rubro;Importe;Estado\n" +
	"03/11/2026;Martín Gómez;Casa Sur;Climatización;1.210,00;Confirmada\n" +
	"04/11/2026;Lucía Fernández;Todo Luz;Bazar;2.420,00;Confirmada\n" +
	"05/11/2026;Sofía Aguirre;El Faro;Bazar;121,00;Confirmada\n" +
	"06/11/2026;Martín Gómez;El Faro;Bazar;9.999,00;Anulada\n" +
	"01/12/2026;Martín Gómez;El Faro;Bazar;121,00;Confirmada\n"

func salesFile(content string) webtest.File {
	return webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(content)}
}

func onboardingForm() url.Values {
	return url.Values{
		"default_rate_bps":            {"500"},
		"category_rates[0][category]": {"climatizacion"},
		"category_rates[0][rate_bps]": {"1000"},
		"iva_mode":                    {"excluded"},
	}
}

func TestNewWorkspacesAreOfferedOnboarding(t *testing.T) {
	client := tests.New(t)
	fix := buildAdminWorkspace(t, client)
	home := workspaceURL(fix.workspace.ID, "")

	client.Get(home + "/onboarding").AssertRedirect("/login")
	client.ActingAs(&fix.owner).Get(home).AssertOK().AssertInertia("Workspaces/Show").AssertProp("offerOnboarding", true)
	client.ActingAs(&fix.member).Get(home).AssertOK().AssertProp("offerOnboarding", false)
	client.ActingAs(&fix.owner).Get(home + "/onboarding").AssertOK().AssertInertia("Onboarding/Create")
	client.ActingAs(&fix.member).Get(home + "/onboarding").AssertForbidden()

	client.Create(factories.Rep.For("workspace", fix.workspace))
	client.ActingAs(&fix.owner).Get(home).AssertOK().AssertInertia("Workspaces/Show").AssertProp("offerOnboarding", false)
	client.ActingAs(&fix.owner).Get(home + "/onboarding").AssertRedirect(home)
}

func TestOnboardingPreviewReadsTheSalesFile(t *testing.T) {
	client := tests.New(t)
	fix := buildAdminWorkspace(t, client)
	foreign := buildAdminWorkspace(t, client)
	path := workspaceURL(fix.workspace.ID, "/onboarding-previews")

	client.ActingAs(&foreign.owner).Upload(path, nil, salesFile(firstSalesCSV)).AssertNotFound()

	owner := client.ActingAs(&fix.owner)
	got := owner.Upload(path, nil, salesFile(firstSalesCSV)).AssertOK().JSON[actions.SalesReading]()
	if got.YearMonth != "2026-11" || got.SaleCount != 3 || got.GrossCents != 375100 || got.OtherMonthCount != 1 {
		t.Errorf("reading = %+v, want 3 sales in 2026-11 and one from another month", got)
	}
	if got.ExcludedStatuses["Anulada"] != 1 || len(got.Sellers) != 3 || len(got.Missing) != 0 {
		t.Errorf("reading = %+v, want 3 sellers and one voided sale left out", got)
	}

	unknown := "Emisión,Quién,Cliente,Importe\n2026-11-03,Ana,Casa,100\n"
	got = owner.Upload(path, nil, salesFile(unknown)).AssertOK().JSON[actions.SalesReading]()
	if len(got.Missing) != 2 {
		t.Errorf("missing = %v, want date and seller", got.Missing)
	}
	got = owner.Upload(path, url.Values{
		"column_map[date]": {"Emisión"}, "column_map[rep_code]": {"Quién"},
		"column_map[client_name]": {"Cliente"}, "column_map[gross_amount]": {"Importe"},
	}, salesFile(unknown)).
		AssertOK().JSON[actions.SalesReading]()
	if got.SaleCount != 1 || got.Sellers[0] != "Ana" {
		t.Errorf("reading = %+v, want the chosen columns applied", got)
	}

	misleading := "Fecha de alta,Fecha de venta,Vendedor,Cliente,Importe\n,2026-11-03,Ana,Casa,100\n"
	got = owner.Upload(path, nil, salesFile(misleading)).AssertOK().JSON[actions.SalesReading]()
	if got.Problem == "" || got.Mapping.Date != "Fecha de alta" || len(got.Headers) != 5 {
		t.Errorf("reading = %+v, want the problem along with the guess to correct", got)
	}
}

func TestOnboardingCalculatesTheFirstClose(t *testing.T) {
	client := tests.New(t)
	fix := buildAdminWorkspace(t, client)

	owner := client.ActingAs(&fix.owner)
	owner.Upload(workspaceURL(fix.workspace.ID, "/onboarding"), onboardingForm(), salesFile(firstSalesCSV)).
		AssertRedirect(onboardingResultURL(t, client, fix.workspace))

	client.AssertDatabaseCount("reps", 3)
	client.AssertDatabaseHas("reps", db.Values{"workspace_id": fix.workspace.ID, "name": "Martín Gómez"})
	resp := owner.Get(onboardingResultURL(t, client, fix.workspace)).AssertOK().
		AssertInertia("Onboarding/Show").AssertProp("progress", "ready")

	payouts := map[string]int64{}
	dash := resp.Prop[actions.Dashboard]("dashboard")
	for _, rep := range dash.Reps {
		payouts[rep.Name] = rep.NetPayoutCents
	}
	if payouts["Martín Gómez"] != 10000 || payouts["Lucía Fernández"] != 10000 || payouts["Sofía Aguirre"] != 500 {
		t.Errorf("payouts = %v, want net-of-IVA commissions per rep", payouts)
	}
	if dash.Totals.NetPayoutCents != 20500 || !dash.Checks.Balanced {
		t.Errorf("totals = %+v balanced = %v, want 20500 and balanced", dash.Totals, dash.Checks.Balanced)
	}
}

func onboardingResultURL(t *testing.T, client *laraveltest.Client, workspace models.Workspace) string {
	t.Helper()
	period, err := model.Query[models.Period]().WhereEq("workspace_id", workspace.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return workspaceURL(workspace.ID, "/onboarding/") + strconv.FormatInt(period.ID, 10)
}

func TestOnboardingQueuesTheImportBeforeTheCalculation(t *testing.T) {
	client := tests.New(t)
	fix := buildAdminWorkspace(t, client)
	queued := queuetest.New(client)
	path := workspaceURL(fix.workspace.ID, "/onboarding")

	owner := client.ActingAs(&fix.owner)
	owner.Upload(path, onboardingForm(), salesFile(firstSalesCSV))

	queued.AssertChained[jobs.ProcessImportJob](jobs.CalculatePeriodJob{})
	owner.Get(onboardingResultURL(t, client, fix.workspace)).AssertOK().AssertProp("progress", "calculating")

	owner.Upload(path, onboardingForm(), salesFile(firstSalesCSV)).AssertRedirect(workspaceURL(fix.workspace.ID, ""))
	client.AssertDatabaseCount("imports", 1)
}

func TestOnboardingRejectsInvalidSetup(t *testing.T) {
	client := tests.New(t)
	fix := buildAdminWorkspace(t, client)
	path := workspaceURL(fix.workspace.ID, "/onboarding")

	client.ActingAs(&fix.member).Upload(path, onboardingForm(), salesFile(firstSalesCSV)).AssertForbidden()

	owner := client.ActingAs(&fix.owner)
	owner.Upload(path, url.Values{}, salesFile(firstSalesCSV)).
		AssertInvalid("default_rate_bps", "iva_mode")
	owner.Upload(path, onboardingForm(), salesFile("Fecha;Vendedor;Cliente;Importe\nayer;Ana;Casa;100\n")).AssertInvalid("file")
	owner.Upload(path, onboardingForm(), salesFile("Fecha;Vendedor;Cliente;Importe\n03/11/2026;;Casa;100\n")).AssertInvalid("file")

	repeated := onboardingForm()
	repeated.Set("category_rates[1][category]", "CLIMATIZACIÓN")
	repeated.Set("category_rates[1][rate_bps]", "800")
	owner.Upload(path, repeated, salesFile(firstSalesCSV)).AssertInvalid("category_rates.1.category")
	client.AssertDatabaseCount("reps", 0)
}

func TestOnboardingAcceptsCellsPastedFromASpreadsheet(t *testing.T) {
	client := tests.New(t)
	fix := buildAdminWorkspace(t, client)
	pasted := webtest.File{
		Field:   "file",
		Name:    "ventas-pegadas.tsv",
		Content: []byte("Fecha\tVendedor\tCliente\tRubro\tImporte\r\n03/11/2026\tMartín Gómez\tCasa Sur\t\t$ 1.210,00\r\n04/11/2026\tMARTIN GOMEZ\tEl Faro\tBazar\t$ 1.210,00"),
	}

	client.ActingAs(&fix.owner).
		Upload(workspaceURL(fix.workspace.ID, "/onboarding"), onboardingForm(), pasted).
		AssertRedirect(onboardingResultURL(t, client, fix.workspace))

	client.AssertDatabaseCount("reps", 1)
	client.AssertDatabaseHas("statements", db.Values{"net_payout_cents": 10000})
}
