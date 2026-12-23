package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions"
	"app/database/factories"
	"app/internal/importcsv"
	"app/jobs"
	"app/models"
	"app/tests"
)

type jobWorld struct {
	workspace models.Workspace
	period    models.Period
	repAndi   models.Rep
	template  models.ImportTemplate
	counter   int
}

func buildJobWorld(t *testing.T, client *laraveltest.Client, filters importcsv.FilterRules) jobWorld {
	t.Helper()

	w := jobWorld{}
	w.workspace = client.Create(factories.Workspace)
	w.period = client.Create(factories.Period.For("workspace", w.workspace),
		func(p *models.Period) { p.YearMonth = "2026-10" })
	w.repAndi = client.Create(factories.Rep.For("workspace", w.workspace),
		func(r *models.Rep) { r.Code = "ANDI" })
	w.template = client.Create(
		factories.ImportTemplate.For("workspace", w.workspace),
		func(m *models.ImportTemplate) {
			m.SourceKind = models.SourcePrimarySales
			m.ColumnMapJSON = db.NewJSON(latamMapping())
			m.FilterRulesJSON = db.NewJSON(filters)
		},
	)
	return w
}

func (w *jobWorld) addImport(t *testing.T, client *laraveltest.Client, filename, content string) models.Import {
	t.Helper()
	w.counter++

	path := fmt.Sprintf("imports/%d/job-test-%d.csv", w.workspace.ID, w.counter)
	if err := storage.Put(client.Context(), path, []byte(content)); err != nil {
		t.Fatalf("store test file: %v", err)
	}
	return client.Create(
		factories.Import.For("workspace", w.workspace).For("period", w.period),
		func(m *models.Import) {
			m.SourceKind = models.SourcePrimarySales
			m.OriginalFilename = filename
			m.StoragePath = &path
			m.TemplateID = &w.template.ID
			m.Status = models.ImportPending
		},
	)
}

func findImport(t *testing.T, client *laraveltest.Client, id int64) models.Import {
	t.Helper()
	imp, err := model.Find[models.Import](client.Context(), id)
	if err != nil {
		t.Fatalf("find import %d: %v", id, err)
	}
	return imp
}

func TestProcessImportJobParsesLATAMAmountsAndExclusionFilters(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, importcsv.FilterRules{Exclude: []importcsv.ExclusionRule{
		{Field: "status", Operator: "eq", Value: "DEMO"},
		{Field: "status", Operator: "neq", Value: "confirmada"},
	}})
	imp := w.addImport(t, client, "ventas.csv", latamUploadCSV)

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()

	updated := findImport(t, client, imp.ID)
	if updated.Status != models.ImportCompleted {
		t.Fatalf("status = %q, want completed (error: %v)", updated.Status, updated.ErrorMessage)
	}
	if updated.RowCount != 1 {
		t.Errorf("row_count = %d, want 1 (DEMO and pendiente excluded)", updated.RowCount)
	}
	if updated.MinDate == nil || updated.MinDate.String() != "2026-10-05" ||
		updated.MaxDate == nil || updated.MaxDate.String() != "2026-10-05" {
		t.Errorf("min/max = %v/%v, want 2026-10-05", updated.MinDate, updated.MaxDate)
	}

	txns, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(txns) != 1 {
		t.Fatalf("transactions = %d, want 1", len(txns))
	}
	txn := txns[0]
	if txn.GrossCents != 123456 {
		t.Errorf("gross_cents = %d, want 123456 (1.234,56)", txn.GrossCents)
	}
	if txn.RepID == nil || *txn.RepID != w.repAndi.ID {
		t.Errorf("rep_id = %v, want ANDI %d", txn.RepID, w.repAndi.ID)
	}
	if txn.RawCategory == nil || *txn.RawCategory != "Bebidas" ||
		txn.PaymentMethod == nil || *txn.PaymentMethod != "Tarjeta" {
		t.Errorf("category/method = %v/%v, want Bebidas/Tarjeta", txn.RawCategory, txn.PaymentMethod)
	}
}

const usUploadCSV = "Fecha,Vendedor,Cliente,Categoría,Método,Monto,Estado,Ref\n" +
	"2026-10-05,andi,\"Doe, Jane\",Bebidas,Card,\"1,234.56\",confirmed,F-1\n" +
	"2026-10-20,ANDI,Quiosco Norte,Snacks,Transfer,\"2,500.00\",confirmed,F-2\n"

func TestProcessImportJobParsesUSAmounts(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	imp := w.addImport(t, client, "sales.csv", usUploadCSV)

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()

	updated := findImport(t, client, imp.ID)
	if updated.Status != models.ImportCompleted || updated.RowCount != 2 {
		t.Fatalf("import = %+v, want completed with 2 rows", updated)
	}
	if updated.MinDate == nil || updated.MinDate.String() != "2026-10-05" ||
		updated.MaxDate == nil || updated.MaxDate.String() != "2026-10-20" {
		t.Errorf("min/max = %v/%v, want 2026-10-05..2026-10-20", updated.MinDate, updated.MaxDate)
	}
	client.AssertDatabaseHas("transactions", db.Values{
		"import_id": imp.ID, "gross_cents": 123456, "client_name": "Doe, Jane",
	})
	client.AssertDatabaseHas("transactions", db.Values{
		"import_id": imp.ID, "gross_cents": 250000, "client_name": "Quiosco Norte",
	})
	count, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).WhereEq("rep_id", w.repAndi.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("transactions for ANDI = %d, want 2", count)
	}
}

func TestProcessImportJobReportsMalformedRowsAndPersistsNothing(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())

	csvText := "Fecha;Vendedor;Cliente;Categoría;Método;Monto;Estado;Ref\n" +
		"05/10/2026;ANDI;Cliente OK;Bebidas;Tarjeta;1.234,56;confirmada;F-1\n" +
		"no-es-fecha;ANDI;Cliente Malo;Bebidas;Tarjeta;100,00;confirmada;F-2\n" +
		"07/10/2026;ANDI;Cliente Malo 2;Bebidas;Tarjeta;abc;confirmada;F-3\n"
	imp := w.addImport(t, client, "roto.csv", csvText)

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()

	updated := findImport(t, client, imp.ID)
	if updated.Status != models.ImportFailed {
		t.Fatalf("status = %q, want failed", updated.Status)
	}
	message := ""
	if updated.ErrorMessage != nil {
		message = *updated.ErrorMessage
	}
	for _, want := range []string{"fila 3", "fila 4", "monto inválido"} {
		if !strings.Contains(message, want) {
			t.Errorf("error_message %q falta %q", message, want)
		}
	}
	count, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("transactions persisted = %d, want 0 (atomic failure)", count)
	}
}

func TestProcessImportJobIsIdempotentOnRetry(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	imp := w.addImport(t, client, "ventas.csv", latamUploadCSV)

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()
	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()

	updated := findImport(t, client, imp.ID)
	count, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != updated.RowCount || count != 3 {
		t.Errorf("transactions after retry = %d, row_count = %d, want 3/3", count, updated.RowCount)
	}
}

func TestProcessImportJobFailsWhenMappedColumnMissing(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	badMapping := latamMapping()
	badMapping.GrossAmount = "Monto inexistente"
	template := client.Create(
		factories.ImportTemplate.For("workspace", w.workspace),
		func(m *models.ImportTemplate) {
			m.ColumnMapJSON = db.NewJSON(badMapping)
			m.FilterRulesJSON = db.NewJSON(emptyExclusions())
		},
	)
	w.template = template
	imp := w.addImport(t, client, "ventas.csv", latamUploadCSV)

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()

	updated := findImport(t, client, imp.ID)
	if updated.Status != models.ImportFailed {
		t.Fatalf("status = %q, want failed", updated.Status)
	}
	if updated.ErrorMessage == nil || !strings.Contains(*updated.ErrorMessage, "gross_amount") {
		t.Errorf("error_message = %v, want gross_amount named", updated.ErrorMessage)
	}
}

func TestProcessImportLeavesOutSalesOfAnotherMonth(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	header := "Fecha;Vendedor;Cliente;Categoría;Método;Monto;Estado;Ref\n"
	october := "05/10/2026;ANDI;Casa Sur;Bazar;Efectivo;100,00;ok;1\n"
	november := "01/11/2026;ANDI;Casa Sur;Bazar;Efectivo;100,00;ok;2\n"

	mixed := w.addImport(t, client, "mixto.csv", header+october+november)
	if err := actions.ProcessImport(client.Context(), mixed); err != nil {
		t.Fatal(err)
	}
	if got := findImport(t, client, mixed.ID); got.Status != models.ImportCompleted || got.RowCount != 1 || got.OutOfMonthCount != 1 {
		t.Errorf("import = %+v, want one sale in and one left out", got)
	}
	client.AssertDatabaseCount("transactions", 1)

	other := w.addImport(t, client, "noviembre.csv", header+november)
	if err := actions.ProcessImport(client.Context(), other); err != nil {
		t.Fatal(err)
	}
	if got := findImport(t, client, other.ID); got.Status != models.ImportFailed || got.ErrorMessage == nil || !strings.Contains(*got.ErrorMessage, "octubre de 2026") {
		t.Errorf("import = %+v, want it to fail naming the period's month", got)
	}
}

func TestProcessImportMatchesRepsIgnoringAccents(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	for _, code := range []string{"PEÑA", "PENA", "MARTIN GOMEZ"} {
		client.Create(factories.Rep.For("workspace", w.workspace), func(r *models.Rep) { r.Code, r.Name = code, code })
	}
	imp := w.addImport(t, client, "ventas.csv", "Fecha;Vendedor;Cliente;Categoría;Método;Monto;Estado;Ref\n"+
		"01/10/2026;Martín Gómez;A;Bazar;Efectivo;100,00;ok;1\n"+
		"02/10/2026;peña;B;Bazar;Efectivo;100,00;ok;2\n"+
		"03/10/2026;Péna;C;Bazar;Efectivo;100,00;ok;3\n")
	if err := actions.ProcessImport(client.Context(), imp); err != nil {
		t.Fatal(err)
	}

	txns, err := model.Query[models.Transaction]().With("rep").OrderBy("occurred_on").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(txns) != 3 || txns[0].Rep == nil || txns[0].Rep.Code != "MARTIN GOMEZ" || txns[1].Rep == nil || txns[1].Rep.Code != "PEÑA" {
		t.Fatalf("transactions = %+v, want accents ignored and the exact spelling preferred", txns)
	}
	if txns[2].RepID != nil {
		t.Errorf("ambiguous seller went to rep %d, want unassigned", *txns[2].RepID)
	}
}
