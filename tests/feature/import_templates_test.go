package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/internal/importcsv"
	"app/jobs"
	"app/models"
	"app/tests"
)

type importWorld struct {
	workspace models.Workspace
	owner     models.User
	member    models.User
	foreign   models.Workspace
	foreignUs models.User
}

func buildImportWorld(t *testing.T, client *laraveltest.Client) importWorld {
	t.Helper()

	w := importWorld{}
	w.workspace = client.Create(factories.Workspace)
	w.owner = client.Create(factories.User)
	client.Create(
		factories.WorkspaceMember.For("workspace", w.workspace).For("user", w.owner),
		func(m *models.WorkspaceMember) { m.Role = models.WorkspaceRoleOwner },
	)
	w.member = client.Create(factories.User)
	client.Create(
		factories.WorkspaceMember.For("workspace", w.workspace).For("user", w.member),
		func(m *models.WorkspaceMember) { m.Role = models.WorkspaceRoleMember },
	)
	w.foreign = client.Create(factories.Workspace)
	w.foreignUs = client.Create(factories.User)
	client.Create(
		factories.WorkspaceMember.For("workspace", w.foreign).For("user", w.foreignUs),
		func(m *models.WorkspaceMember) { m.Role = models.WorkspaceRoleOwner },
	)
	return w
}

func latamMappingJSON() string {
	return `{"date":"Fecha","rep_code":"Vendedor","client_name":"Cliente",` +
		`"category":"Categoría","payment_method":"Método","gross_amount":"Monto",` +
		`"status":"Estado","external_ref":"Ref"}`
}

func latamMapping() importcsv.ColumnMapping {
	return importcsv.ColumnMapping{
		Date: "Fecha", RepCode: "Vendedor", ClientName: "Cliente",
		Category: "Categoría", PaymentMethod: "Método", GrossAmount: "Monto",
		Status: "Estado", ExternalRef: "Ref",
	}
}

func emptyExclusions() importcsv.FilterRules {
	return importcsv.FilterRules{Exclude: []importcsv.ExclusionRule{}}
}

const latamUploadCSV = "Fecha;Vendedor;Cliente;Categoría;Método;Monto;Estado;Ref\n" +
	"05/10/2026;ANDI;Distribuidora Sur;Bebidas;Tarjeta;1.234,56;confirmada;F-1\n" +
	"06/10/2026;ANDI;Cliente Demo;Bebidas;Efectivo;100,00;DEMO;F-2\n" +
	"07/10/2026;mroi;Quiosco Norte;Snacks;Transferencia;2.500,00;pendiente;F-3\n"

func TestGuestIsRedirectedToLoginForImportTemplates(t *testing.T) {
	client := tests.New(t)
	w := buildImportWorld(t, client)

	client.Get(fmt.Sprintf("/workspaces/%d/import-templates", w.workspace.ID)).
		AssertRedirect("/login")
}

func TestTemplatesIndexListsOnlyOwnWorkspaceTemplates(t *testing.T) {
	client := tests.New(t)
	w := buildImportWorld(t, client)

	mine := client.Create(factories.ImportTemplate.For("workspace", w.workspace),
		func(m *models.ImportTemplate) { m.Name = "Ventas POS" })
	client.Create(factories.ImportTemplate.For("workspace", w.workspace))
	client.Create(factories.ImportTemplate.For("workspace", w.foreign),
		func(m *models.ImportTemplate) { m.Name = "Ajena" })

	resp := client.ActingAs(&w.owner).
		Get(fmt.Sprintf("/workspaces/%d/import-templates", w.workspace.ID)).
		AssertOK().
		AssertInertia("ImportTemplates/Index")

	templates := resp.Prop[[]models.ImportTemplate]("templates")
	if len(templates) != 2 {
		t.Fatalf("templates = %d, want 2 own-workspace templates", len(templates))
	}
	for _, template := range templates {
		if template.WorkspaceID != w.workspace.ID {
			t.Errorf("leaked foreign template %d", template.ID)
		}
	}
	found := false
	for _, template := range templates {
		if template.ID == mine.ID {
			found = true
		}
	}
	if !found {
		t.Errorf("own template %d missing from index props", mine.ID)
	}
}

type previewProp struct {
	Mapping     importcsv.ColumnMapping `json:"mapping"`
	Headers     []string                `json:"headers"`
	Rows        [][]string              `json:"rows"`
	StoragePath string                  `json:"storage_path"`
	FileName    string                  `json:"file_name"`
}

func TestPreviewShowsHeaderAndFirstFiveRows(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)

	var sb strings.Builder
	sb.WriteString("Fecha;Vendedor;Cliente;Categoría;Método;Monto;Estado;Ref\n")
	for i := 1; i <= 7; i++ {
		fmt.Fprintf(&sb, "0%d/10/2026;ANDI;Cliente %d;Bebidas;Tarjeta;100,00;confirmada;F-%d\n", i, i, i)
	}

	resp := client.ActingAs(&w.owner).Upload(
		fmt.Sprintf("/workspaces/%d/import-template-previews", w.workspace.ID),
		url.Values{"source_kind": {"primary_sales"}},
		webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(sb.String())},
	).AssertOK().AssertInertia("ImportTemplates/Create")

	preview := resp.Prop[previewProp]("preview")
	if len(preview.Headers) != 8 || preview.Headers[5] != "Monto" {
		t.Errorf("preview headers = %v, want 8 with Monto at index 5", preview.Headers)
	}
	if want := (importcsv.ColumnMapping{Date: "Fecha", RepCode: "Vendedor", ClientName: "Cliente", Category: "Categoría", PaymentMethod: "Método", GrossAmount: "Monto", Status: "Estado"}); preview.Mapping != want {
		t.Errorf("suggested mapping = %+v, want %+v", preview.Mapping, want)
	}
	if len(preview.Rows) != 5 {
		t.Errorf("preview rows = %d, want first 5", len(preview.Rows))
	}
	if !strings.HasPrefix(preview.StoragePath, fmt.Sprintf("imports/previews/%d/", w.workspace.ID)) {
		t.Errorf("storage path = %q, want workspace preview prefix", preview.StoragePath)
	}
	client.Disk("local").AssertExists(preview.StoragePath)
}

func TestCreateTemplateSavesMappingAndFilters(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)

	resp := client.ActingAs(&w.owner).Upload(
		fmt.Sprintf("/workspaces/%d/import-templates", w.workspace.ID),
		url.Values{
			"name":              {"Ventas POS"},
			"source_kind":       {"primary_sales"},
			"column_map_json":   {latamMappingJSON()},
			"filter_rules_json": {`{"exclude":[{"field":"status","operator":"eq","value":"DEMO"}]}`},
		},
		webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(latamUploadCSV)},
	)
	if len(resp.Redirects) == 0 || !strings.Contains(resp.Redirects[0].Header.Get("Location"), "/import-templates/") {
		t.Fatalf("expected redirect to template show, redirects = %d", len(resp.Redirects))
	}
	resp.AssertInertia("ImportTemplates/Show")

	template, err := model.Query[models.ImportTemplate]().
		WhereEq("workspace_id", w.workspace.ID).
		WhereEq("name", "Ventas POS").
		First(client.Context())
	if err != nil {
		t.Fatalf("saved template not found: %v", err)
	}
	if template.ColumnMapJSON.V.GrossAmount != "Monto" || template.ColumnMapJSON.V.Date != "Fecha" {
		t.Errorf("column map = %+v", template.ColumnMapJSON.V)
	}
	if rules := template.FilterRulesJSON.V.Exclude; len(rules) != 1 || rules[0].Field != "status" || rules[0].Operator != "eq" || rules[0].Value != "DEMO" {
		t.Errorf("filter rules = %+v, want one DEMO exclusion", template.FilterRulesJSON.V)
	}
	client.AssertDatabaseCount("imports", 0)
}

func TestCreateTemplateWithYearMonthQueuesFirstImport(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)
	queued := queuetest.New(client)

	resp := client.ActingAs(&w.owner).Upload(
		fmt.Sprintf("/workspaces/%d/import-templates", w.workspace.ID),
		url.Values{
			"name":              {"Ventas POS"},
			"source_kind":       {"primary_sales"},
			"column_map_json":   {latamMappingJSON()},
			"filter_rules_json": {`{"exclude":[]}`},
			"year_month":        {"2026-10"},
		},
		webtest.File{Field: "file", Name: "ventas-octubre.csv", Content: []byte(latamUploadCSV)},
	)
	if len(resp.Redirects) == 0 || !strings.Contains(resp.Redirects[0].Header.Get("Location"), "/imports/") {
		t.Fatalf("expected redirect to import show, redirects = %d", len(resp.Redirects))
	}
	resp.AssertInertia("Imports/Show")

	imp, err := model.Query[models.Import]().
		WhereEq("workspace_id", w.workspace.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("import not created: %v", err)
	}
	if imp.Status != models.ImportPending || imp.OriginalFilename != "ventas-octubre.csv" {
		t.Errorf("import = %+v, want pending ventas-octubre.csv", imp)
	}
	client.AssertDatabaseHas("periods", db.Values{
		"workspace_id": w.workspace.ID,
		"year_month":   "2026-10",
	})
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessImportJob]) bool {
		return job.Job.ImportID == imp.ID
	})
	client.AssertDatabaseCount("transactions", 0)
}

func TestOneClickReuploadQueuesProcessImportJob(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)
	queued := queuetest.New(client)

	template := client.Create(
		factories.ImportTemplate.For("workspace", w.workspace),
		func(m *models.ImportTemplate) {
			m.Name = "Ventas POS"
			m.SourceKind = models.SourcePrimarySales
			m.ColumnMapJSON = db.NewJSON(latamMapping())
			m.FilterRulesJSON = db.NewJSON(emptyExclusions())
		},
	)
	period := client.Create(factories.Period.For("workspace", w.workspace),
		func(p *models.Period) { p.YearMonth = "2026-11" })
	_ = period

	client.ActingAs(&w.owner).Upload(
		fmt.Sprintf("/workspaces/%d/import-templates/%d/imports", w.workspace.ID, template.ID),
		url.Values{"year_month": {"2026-11"}},
		webtest.File{Field: "file", Name: "ventas-noviembre.csv", Content: []byte(latamUploadCSV)},
	)

	imp, err := model.Query[models.Import]().
		WhereEq("workspace_id", w.workspace.ID).
		WhereEq("template_id", template.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("one-click import not created: %v", err)
	}
	if imp.Status != models.ImportPending || imp.PeriodID != period.ID {
		t.Errorf("import = %+v, want pending in period %d", imp, period.ID)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessImportJob]) bool {
		return job.Job.ImportID == imp.ID
	})
	queued.AssertPushedTimes[jobs.ProcessImportJob](1)
}

func TestCrossWorkspaceTemplateShowIsNotFound(t *testing.T) {
	client := tests.New(t)
	w := buildImportWorld(t, client)

	foreignTemplate := client.Create(factories.ImportTemplate.For("workspace", w.foreign))

	client.ActingAs(&w.owner).
		Get(fmt.Sprintf("/workspaces/%d/import-templates/%d", w.workspace.ID, foreignTemplate.ID)).
		AssertNotFound()
}

func TestMemberCannotCreateTemplate(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)

	client.ActingAs(&w.member).Upload(
		fmt.Sprintf("/workspaces/%d/import-templates", w.workspace.ID),
		url.Values{
			"name":              {"Ventas POS"},
			"source_kind":       {"primary_sales"},
			"column_map_json":   {latamMappingJSON()},
			"filter_rules_json": {`{"exclude":[]}`},
		},
		webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(latamUploadCSV)},
	).AssertForbidden()

	client.AssertDatabaseCount("import_templates", 0)
}

func TestStoreTemplateValidationRejectsIncompleteMappingAndBadMonth(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)

	client.ActingAs(&w.owner).Upload(
		fmt.Sprintf("/workspaces/%d/import-templates", w.workspace.ID),
		url.Values{
			"name":              {"Ventas POS"},
			"source_kind":       {"primary_sales"},
			"column_map_json":   {`{"date":"Fecha","client_name":"Cliente"}`},
			"filter_rules_json": {`{"exclude":[]}`},
			"year_month":        {"2026-10"},
		},
		webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(latamUploadCSV)},
	).AssertInvalid("column_map_json")

	client.ActingAs(&w.owner).Upload(
		fmt.Sprintf("/workspaces/%d/import-templates", w.workspace.ID),
		url.Values{
			"name":              {"Ventas POS"},
			"source_kind":       {"primary_sales"},
			"column_map_json":   {latamMappingJSON()},
			"filter_rules_json": {`{"exclude":[]}`},
			"year_month":        {"octubre"},
		},
		webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(latamUploadCSV)},
	).AssertInvalid("year_month")
}

func TestUpdateAndDeleteTemplateAndImportsIndex(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)

	template := client.Create(
		factories.ImportTemplate.For("workspace", w.workspace),
		func(m *models.ImportTemplate) {
			m.Name = "Nombre viejo"
			m.ColumnMapJSON = db.NewJSON(latamMapping())
			m.FilterRulesJSON = db.NewJSON(emptyExclusions())
		},
	)
	period := client.Create(factories.Period.For("workspace", w.workspace))
	path := "imports/test-update.csv"
	client.Create(factories.Import.For("workspace", w.workspace).For("period", period),
		func(m *models.Import) {
			m.TemplateID = &template.ID
			m.StoragePath = &path
			m.OriginalFilename = "ventas.csv"
			m.Status = models.ImportCompleted
			m.RowCount = 3
		})

	client.ActingAs(&w.owner).
		Get(fmt.Sprintf("/workspaces/%d/import-templates/%d/edit", w.workspace.ID, template.ID)).
		AssertOK().
		AssertInertia("ImportTemplates/Edit").
		AssertProp("template.name", "Nombre viejo")

	client.ActingAs(&w.owner).
		Get(fmt.Sprintf("/workspaces/%d/imports", w.workspace.ID)).
		AssertOK().
		AssertInertia("Imports/Index").
		AssertProp("imports.0.original_filename", "ventas.csv")

	client.ActingAs(&w.owner).Put(
		fmt.Sprintf("/workspaces/%d/import-templates/%d", w.workspace.ID, template.ID),
		url.Values{
			"name":              {"Nombre nuevo"},
			"source_kind":       {"primary_sales"},
			"column_map_json":   {`{"date":"Fecha","client_name":"Cliente","gross_amount":"Importe"}`},
			"filter_rules_json": {`{"exclude":[{"field":"status","operator":"neq","value":"confirmada"}]}`},
		},
	)

	updated, err := model.Find[models.ImportTemplate](client.Context(), template.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Nombre nuevo" || updated.ColumnMapJSON.V.GrossAmount != "Importe" {
		t.Errorf("updated template = %+v map=%+v", updated, updated.ColumnMapJSON.V)
	}

	client.ActingAs(&w.owner).
		Delete(fmt.Sprintf("/workspaces/%d/import-templates/%d", w.workspace.ID, template.ID))

	client.AssertModelMissing(&updated)
	client.AssertDatabaseHas("imports", db.Values{"workspace_id": w.workspace.ID})
}
