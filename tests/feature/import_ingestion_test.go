package feature_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func closePeriodRow(t *testing.T, client *laraveltest.Client, period models.Period) {
	t.Helper()
	if err := model.Update(client.Context(), &period, db.Values{"status": models.PeriodClosed}); err != nil {
		t.Fatalf("close period: %v", err)
	}
}

func TestStartImportRejectsClosedPeriodAndDoesNotEnqueue(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	closePeriodRow(t, client, w.period)

	var enqueued []int64
	enqueue := func(_ context.Context, imp models.Import) error {
		enqueued = append(enqueued, imp.ID)
		return nil
	}
	_, err := actions.StartImport(client.Context(), w.workspace, w.template, w.period.YearMonth, actions.ImportFile{PreviewPath: storedPreview(t, client, w.workspace.ID), PreviewName: "ventas.csv"}, enqueue)
	if !errors.Is(err, actions.ErrPeriodClosed) {
		t.Fatalf("StartImport closed error = %v, want ErrPeriodClosed", err)
	}
	if len(enqueued) != 0 {
		t.Errorf("enqueued = %v, want none for closed period", enqueued)
	}
	client.AssertDatabaseCount("imports", 0)
}

func TestStartImportCreatesDraftPeriodAndEnqueues(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())

	var enqueued []int64
	enqueue := func(_ context.Context, imp models.Import) error {
		enqueued = append(enqueued, imp.ID)
		return nil
	}
	imp, err := actions.StartImport(client.Context(), w.workspace, w.template, "2026-12", actions.ImportFile{PreviewPath: storedPreview(t, client, w.workspace.ID), PreviewName: "ventas.csv"}, enqueue)
	if err != nil {
		t.Fatalf("StartImport: %v", err)
	}
	if imp.Status != models.ImportPending {
		t.Errorf("import status = %q, want pending", imp.Status)
	}
	if len(enqueued) != 1 || enqueued[0] != imp.ID {
		t.Errorf("enqueued = %v, want [%d]", enqueued, imp.ID)
	}
	client.AssertDatabaseHas("periods", db.Values{
		"workspace_id": w.workspace.ID,
		"year_month":   "2026-12",
		"status":       "draft",
	})

	if _, err := actions.StartImport(client.Context(), w.workspace, w.template, "2026-13", actions.ImportFile{PreviewPath: storedPreview(t, client, w.workspace.ID), PreviewName: "ventas.csv"}, enqueue); err == nil {
		t.Error("StartImport with bad month = nil error, want validation error")
	}
}

func TestProcessImportRejectsClosedPeriodDirectly(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	imp := w.addImport(t, client, "ventas.csv", latamUploadCSV)
	closePeriodRow(t, client, w.period)

	err := actions.ProcessImport(client.Context(), imp)
	if !errors.Is(err, actions.ErrPeriodClosed) {
		t.Fatalf("ProcessImport closed error = %v, want ErrPeriodClosed", err)
	}
	updated := findImport(t, client, imp.ID)
	if updated.Status != models.ImportFailed {
		t.Fatalf("status = %q, want failed", updated.Status)
	}
	if updated.ErrorMessage == nil || !strings.Contains(*updated.ErrorMessage, "cerrado") {
		t.Errorf("error_message = %v, want closed-period message", updated.ErrorMessage)
	}
	count, qerr := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if qerr != nil {
		t.Fatal(qerr)
	}
	if count != 0 {
		t.Errorf("transactions = %d, want 0 in closed period", count)
	}
}

func TestValidatePreviewPathOwnership(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)
	ctx := client.Context()

	ownPath := actions.PreviewPrefix(w.workspace.ID) + "preview.csv"
	if err := storage.Put(ctx, ownPath, []byte(latamUploadCSV)); err != nil {
		t.Fatalf("store preview: %v", err)
	}
	if err := actions.ValidatePreviewPath(ctx, w.workspace.ID, ownPath); err != nil {
		t.Errorf("own preview path: %v, want nil", err)
	}
	foreignPath := actions.PreviewPrefix(w.foreign.ID) + "preview.csv"
	if err := actions.ValidatePreviewPath(ctx, w.workspace.ID, foreignPath); !errors.Is(err, actions.ErrPreviewPathForbidden) {
		t.Errorf("foreign preview path error = %v, want ErrPreviewPathForbidden", err)
	}
	missingPath := actions.PreviewPrefix(w.workspace.ID) + "gone.csv"
	if err := actions.ValidatePreviewPath(ctx, w.workspace.ID, missingPath); !errors.Is(err, actions.ErrPreviewNotFound) {
		t.Errorf("missing preview path error = %v, want ErrPreviewNotFound", err)
	}
}

func TestParseMappingAndFiltersJSONDirectly(t *testing.T) {
	if _, err := actions.ParseMappingJSON(""); err == nil {
		t.Error("empty mapping = nil error, want error")
	}
	if _, err := actions.ParseMappingJSON(`{"date":"Fecha"}`); err == nil {
		t.Error("incomplete mapping = nil error, want error")
	}
	if _, err := actions.ParseMappingJSON(latamMappingJSON()); err != nil {
		t.Errorf("valid mapping: %v, want nil", err)
	}
	if _, err := actions.ParseFiltersJSON(""); err != nil {
		t.Errorf("empty filters: %v, want nil", err)
	}
	if _, err := actions.ParseFiltersJSON(`{"exclude":[{"field":"nope","operator":"eq","value":"x"}]}`); err == nil {
		t.Error("unknown filter field = nil error, want error")
	}
	if err := actions.ValidateYearMonth("2026-13"); err == nil {
		t.Error("bad year-month = nil error, want error")
	}
	if err := actions.ValidateYearMonth("2026-10"); err != nil {
		t.Errorf("valid year-month: %v, want nil", err)
	}
}

func TestStoreWithTemplateRejectsClosedPeriod(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)

	template := client.Create(
		factories.ImportTemplate.For("workspace", w.workspace),
		func(m *models.ImportTemplate) {
			m.Name = "Ventas POS"
			m.SourceKind = models.SourcePrimarySales
			m.ColumnMapJSON = db.NewJSON(latamMapping())
			m.FilterRulesJSON = db.NewJSON(emptyExclusions())
		},
	)
	period := client.Create(factories.Period.For("workspace", w.workspace), func(p *models.Period) {
		p.YearMonth = "2026-10"
		p.Status = models.PeriodClosed
	})
	_ = period

	client.ActingAs(&w.owner).Upload(
		fmt.Sprintf("/workspaces/%d/import-templates/%d/imports", w.workspace.ID, template.ID),
		url.Values{"year_month": {"2026-10"}},
		webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(latamUploadCSV)},
	).AssertInvalid("year_month")

	client.AssertDatabaseCount("imports", 0)
	client.AssertDatabaseCount("transactions", 0)
	if got := storedImportFileCount(t, client, w.workspace.ID); got != 0 {
		t.Errorf("stored upload files = %d, want 0 (rejected upload cleaned up)", got)
	}
}

func TestCreateTemplateWithYearMonthRejectsClosedPeriodBeforeCreatingTemplate(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)

	client.Create(factories.Period.For("workspace", w.workspace), func(p *models.Period) {
		p.YearMonth = "2026-10"
		p.Status = models.PeriodClosed
	})

	client.ActingAs(&w.owner).Upload(
		fmt.Sprintf("/workspaces/%d/import-templates", w.workspace.ID),
		url.Values{
			"name":              {"Ventas POS"},
			"source_kind":       {"primary_sales"},
			"column_map_json":   {latamMappingJSON()},
			"filter_rules_json": {`{"exclude":[]}`},
			"year_month":        {"2026-10"},
		},
		webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(latamUploadCSV)},
	).AssertInvalid("year_month")

	client.AssertDatabaseCount("import_templates", 0)
	client.AssertDatabaseCount("imports", 0)
	if got := storedImportFileCount(t, client, w.workspace.ID); got != 0 {
		t.Errorf("stored upload files = %d, want 0 (rejected upload cleaned up)", got)
	}
}

func TestAttachImportRejectsClosedPeriod(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildImportWorld(t, client)

	template := client.Create(
		factories.ImportTemplate.For("workspace", w.workspace),
		func(m *models.ImportTemplate) {
			m.Name = "Ventas POS"
			m.SourceKind = models.SourcePrimarySales
			m.ColumnMapJSON = db.NewJSON(latamMapping())
			m.FilterRulesJSON = db.NewJSON(emptyExclusions())
		},
	)
	period := client.Create(factories.Period.For("workspace", w.workspace), func(p *models.Period) {
		p.YearMonth = "2026-10"
		p.Status = models.PeriodClosed
	})

	client.ActingAs(&w.owner).Upload(
		fmt.Sprintf("/workspaces/%d/periods/%d/imports", w.workspace.ID, period.ID),
		url.Values{"template_id": {fmt.Sprintf("%d", template.ID)}},
		webtest.File{Field: "file", Name: "ventas.csv", Content: []byte(latamUploadCSV)},
	).AssertInvalid("period")

	client.AssertDatabaseCount("imports", 0)
	client.AssertDatabaseCount("transactions", 0)
	if got := storedImportFileCount(t, client, w.workspace.ID); got != 0 {
		t.Errorf("stored upload files = %d, want 0 (rejected upload cleaned up)", got)
	}
}

func TestStartImportMarksTheImportFailedWhenItCannotBeQueued(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())

	boom := errors.New("queue down")
	file := actions.ImportFile{PreviewPath: storedPreview(t, client, w.workspace.ID), PreviewName: "ventas.csv"}
	imp, err := actions.StartImport(client.Context(), w.workspace, w.template, w.period.YearMonth, file, func(context.Context, models.Import) error {
		return boom
	})
	if err != nil {
		t.Fatalf("StartImport = %v, want the failure recorded on the import", err)
	}
	client.AssertReported(boom)
	persisted := findImport(t, client, imp.ID)
	if imp.Status != models.ImportFailed || persisted.Status != models.ImportFailed || persisted.ErrorMessage == nil {
		t.Errorf("import = %+v, want failed with a message", persisted)
	}
}

func storedPreview(t *testing.T, client *laraveltest.Client, workspaceID int64) string {
	t.Helper()
	path := actions.PreviewPrefix(workspaceID) + "ventas.csv"
	if err := storage.Put(client.Context(), path, []byte(latamUploadCSV)); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestProcessImportRejectsCrossWorkspaceAssociations(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())

	foreign := client.Create(factories.Workspace)
	foreignPeriod := client.Create(factories.Period.For("workspace", foreign), func(p *models.Period) {
		p.YearMonth = "2026-10"
	})
	path := "imports/x-vault.csv"
	if err := storage.Put(client.Context(), path, []byte(latamUploadCSV)); err != nil {
		t.Fatalf("store test file: %v", err)
	}
	imp := client.Create(
		factories.Import.For("workspace", w.workspace).For("period", foreignPeriod),
		func(m *models.Import) {
			m.SourceKind = models.SourcePrimarySales
			m.StoragePath = &path
			m.TemplateID = &w.template.ID
			m.Status = models.ImportPending
		},
	)

	err := actions.ProcessImport(client.Context(), imp)
	if err == nil {
		t.Fatal("ProcessImport cross-workspace = nil error, want rejection")
	}
	if errors.Is(err, actions.ErrPeriodClosed) {
		t.Errorf("error = ErrPeriodClosed, want workspace-scope rejection")
	}
	count, qerr := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if qerr != nil {
		t.Fatal(qerr)
	}
	if count != 0 {
		t.Errorf("transactions = %d, want 0", count)
	}
}

func TestProcessImportJobRedeliveryAfterClosePreservesCompletedImport(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	imp := w.addImport(t, client, "ventas.csv", latamUploadCSV)

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()
	completed := findImport(t, client, imp.ID)
	if completed.Status != models.ImportCompleted || completed.RowCount != 3 {
		t.Fatalf("after first processing = %+v, want completed with 3 rows", completed)
	}

	closePeriodRow(t, client, w.period)
	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()

	updated := findImport(t, client, imp.ID)
	if updated.Status != models.ImportCompleted || updated.RowCount != 3 {
		t.Errorf("after redelivery = status %q rows %d, want completed/3 preserved", updated.Status, updated.RowCount)
	}
	count, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Errorf("transactions after redelivery = %d, want 3 intact", count)
	}
}

func TestProcessImportRejectsForeignTemplate(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())

	foreign := client.Create(factories.Workspace)
	foreignTemplate := client.Create(
		factories.ImportTemplate.For("workspace", foreign),
		func(m *models.ImportTemplate) {
			m.SourceKind = models.SourcePrimarySales
			m.ColumnMapJSON = db.NewJSON(latamMapping())
			m.FilterRulesJSON = db.NewJSON(emptyExclusions())
		},
	)
	path := "imports/foreign-template.csv"
	if err := storage.Put(client.Context(), path, []byte(latamUploadCSV)); err != nil {
		t.Fatalf("store test file: %v", err)
	}
	imp := client.Create(
		factories.Import.For("workspace", w.workspace).For("period", w.period),
		func(m *models.Import) {
			m.SourceKind = models.SourcePrimarySales
			m.StoragePath = &path
			m.TemplateID = &foreignTemplate.ID
			m.Status = models.ImportPending
		},
	)

	if err := actions.ProcessImport(client.Context(), imp); err == nil {
		t.Fatal("ProcessImport foreign template = nil error, want rejection")
	}
	count, qerr := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if qerr != nil {
		t.Fatal(qerr)
	}
	if count != 0 {
		t.Errorf("transactions = %d, want 0", count)
	}
}

func TestProcessImportCompletedImportIsNotReprocessed(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	imp := w.addImport(t, client, "ventas.csv", latamUploadCSV)

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()
	completed := findImport(t, client, imp.ID)
	if completed.Status != models.ImportCompleted {
		t.Fatalf("status = %q, want completed", completed.Status)
	}
	if completed.StoragePath == nil {
		t.Fatal("completed import has no storage path")
	}
	if err := storage.Delete(client.Context(), *completed.StoragePath); err != nil {
		t.Fatalf("delete source file: %v", err)
	}

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()

	updated := findImport(t, client, imp.ID)
	if updated.Status != models.ImportCompleted || updated.RowCount != 3 {
		t.Errorf("after redelivery without source = status %q rows %d, want completed/3", updated.Status, updated.RowCount)
	}
	count, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Errorf("transactions = %d, want 3 intact", count)
	}
}

func storedImportFileCount(t *testing.T, client *laraveltest.Client, workspaceID int64) int {
	t.Helper()
	count := 0
	for _, err := range storage.Files(client.Context(), fmt.Sprintf("imports/%d", workspaceID)) {
		if err != nil {
			t.Fatalf("list stored imports: %v", err)
		}
		count++
	}
	return count
}

func TestProcessImportStalePendingSnapshotAfterCompletionAndClose(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	stale := w.addImport(t, client, "ventas.csv", latamUploadCSV)
	if stale.Status != models.ImportPending {
		t.Fatalf("snapshot status = %q, want pending", stale.Status)
	}

	client.Attempt(jobs.ProcessImportJob{ImportID: stale.ID}).AssertSucceeded()
	closePeriodRow(t, client, w.period)

	err := actions.ProcessImport(client.Context(), stale)
	if !errors.Is(err, actions.ErrPeriodClosed) {
		t.Fatalf("stale ProcessImport error = %v, want ErrPeriodClosed", err)
	}
	updated := findImport(t, client, stale.ID)
	if updated.Status != models.ImportCompleted || updated.RowCount != 3 {
		t.Errorf("persisted after stale attempt = status %q rows %d, want completed/3", updated.Status, updated.RowCount)
	}
	count, qerr := model.Query[models.Transaction]().
		WhereEq("import_id", stale.ID).Count(client.Context())
	if qerr != nil {
		t.Fatal(qerr)
	}
	if count != 3 {
		t.Errorf("transactions = %d, want 3 intact", count)
	}
}

func TestProcessImportStalePendingSnapshotWhileOpenKeepsCompleted(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	stale := w.addImport(t, client, "ventas.csv", latamUploadCSV)

	client.Attempt(jobs.ProcessImportJob{ImportID: stale.ID}).AssertSucceeded()
	completed := findImport(t, client, stale.ID)
	if completed.StoragePath == nil {
		t.Fatal("completed import has no storage path")
	}
	if err := storage.Delete(client.Context(), *completed.StoragePath); err != nil {
		t.Fatalf("delete source file: %v", err)
	}

	if err := actions.ProcessImport(client.Context(), stale); err != nil {
		t.Fatalf("stale ProcessImport while open = %v, want nil (already completed)", err)
	}
	updated := findImport(t, client, stale.ID)
	if updated.Status != models.ImportCompleted || updated.RowCount != 3 {
		t.Errorf("persisted after stale attempt = status %q rows %d, want completed/3", updated.Status, updated.RowCount)
	}
}

func TestProcessImportJobRejectsClosedPeriod(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	imp := w.addImport(t, client, "ventas.csv", latamUploadCSV)
	closePeriodRow(t, client, w.period)

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()

	updated := findImport(t, client, imp.ID)
	if updated.Status != models.ImportFailed {
		t.Fatalf("status = %q, want failed in closed period", updated.Status)
	}
	count, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Errorf("transactions = %d, want 0 in closed period", count)
	}
}

func TestProcessImportProcessingSnapshotAfterCompletionKeepsCompleted(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	imp := w.addImport(t, client, "ventas.csv", latamUploadCSV)

	staleProcessing := imp
	staleProcessing.Status = models.ImportProcessing

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()

	if err := actions.ProcessImport(client.Context(), staleProcessing); err != nil {
		t.Fatalf("stale processing ProcessImport = %v, want nil (already completed)", err)
	}
	updated := findImport(t, client, imp.ID)
	if updated.Status != models.ImportCompleted || updated.RowCount != 3 {
		t.Errorf("persisted = status %q rows %d, want completed/3", updated.Status, updated.RowCount)
	}
	count, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Errorf("transactions = %d, want 3 intact", count)
	}
}

func TestProcessImportManualRetryRecoversFailedImport(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())
	imp := w.addImport(t, client, "ventas.csv", latamUploadCSV)

	boom := "storage temporalmente no disponible"
	failed := imp
	if err := model.Update(client.Context(), &failed, db.Values{
		"status":        models.ImportFailed,
		"error_message": &boom,
	}); err != nil {
		t.Fatalf("mark failed: %v", err)
	}

	client.Attempt(jobs.ProcessImportJob{ImportID: imp.ID}).AssertSucceeded()

	updated := findImport(t, client, imp.ID)
	if updated.Status != models.ImportCompleted || updated.RowCount != 3 {
		t.Errorf("after manual retry = status %q rows %d, want completed/3", updated.Status, updated.RowCount)
	}
	count, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Errorf("transactions = %d, want 3", count)
	}
}

func TestProcessImportConcurrentWorkerDoesNotOverwriteCompletedTxns(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w := buildJobWorld(t, client, emptyExclusions())

	var sb strings.Builder
	sb.WriteString("Fecha;Vendedor;Cliente;Categoría;Método;Monto;Estado;Ref\n")
	for i := 0; i < 1000000; i++ {
		sb.WriteString("05/10/2026;ANDI;Cliente;Bebidas;Tarjeta;100,00;confirmada;F-X\n")
	}
	imp := w.addImport(t, client, "grande.csv", sb.String())

	staleProcessing := imp
	staleProcessing.Status = models.ImportProcessing
	errCh := make(chan error, 1)
	go func() {
		errCh <- actions.ProcessImport(db.Concurrent(client.Context()), staleProcessing)
	}()

	deadline := time.Now().Add(60 * time.Second)
	for {
		current := findImport(t, client, imp.ID)
		if current.Status == models.ImportProcessing {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("second worker never entered processing, status = %q", current.Status)
		}
		time.Sleep(10 * time.Millisecond)
	}

	var sentinelIDs []int64
	for i := 0; i < 3; i++ {
		txn := client.Create(
			factories.Transaction.For("workspace", w.workspace).For("period", w.period).For("import", imp),
			func(m *models.Transaction) {
				m.RepID = &w.repAndi.ID
				m.ClientName = fmt.Sprintf("Sentinel %d", i)
				m.GrossCents = 777
				m.OccurredOn = cfDate(t, "2026-10-05")
				m.SourceKind = models.SourcePrimarySales
			},
		)
		sentinelIDs = append(sentinelIDs, txn.ID)
	}
	if err := model.Update(client.Context(), &imp, db.Values{"status": models.ImportCompleted, "row_count": 3}); err != nil {
		t.Fatalf("simulate first worker completion: %v", err)
	}

	if err := <-errCh; err != nil {
		t.Fatalf("second worker ProcessImport = %v, want nil (already completed)", err)
	}
	for _, id := range sentinelIDs {
		if _, err := model.Find[models.Transaction](client.Context(), id); err != nil {
			t.Errorf("sentinel transaction %d overwritten by second worker: %v", id, err)
		}
	}
	count, err := model.Query[models.Transaction]().
		WhereEq("import_id", imp.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Errorf("transactions = %d, want 3 sentinel rows intact", count)
	}
}
