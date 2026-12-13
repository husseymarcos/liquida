package feature_test

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/actions"
	"app/jobs"
	"app/tests"
)

func TestStatementArtifactDownloadsPersistOnCacheMiss(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w, anaStmt, betoStmt := stBuildWorld(t, client)

	csvURL := stURL(w, fmt.Sprintf("/statements/%d/audit.csv", anaStmt.ID))
	resp := client.ActingAs(&w.fix.owner).Get(csvURL).AssertOK().
		AssertDownload("auditoria-ANA1-2026-10.csv").
		AssertHeaderContains("Content-Type", "text/csv")

	statement := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if statement.CsvPath == nil || statement.PdfPath == nil {
		t.Fatalf("after csv cache miss: pdf_path=%v csv_path=%v, want both persisted", statement.PdfPath, statement.CsvPath)
	}
	storedCSV, err := storage.Get(client.Context(), *statement.CsvPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(storedCSV) != resp.Body {
		t.Error("downloaded audit csv does not match the persisted csv_path file")
	}
	storedPDF, err := storage.Get(client.Context(), *statement.PdfPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(storedPDF, []byte("%PDF-")) {
		t.Error("csv cache miss did not persist a PDF alongside the CSV")
	}

	portalResp := client.Get(portalPDFURL(w.beto.PortalToken, betoStmt.ID)).AssertOK().
		AssertDownload("liquidacion-BETO1-2026-10.pdf").
		AssertHeaderContains("Cache-Control", "no-store")
	if !strings.HasPrefix(portalResp.Body, "%PDF-") {
		t.Errorf("portal on-demand PDF body does not start with %%PDF-: %q", portalResp.Body[:min(40, len(portalResp.Body))])
	}
	beto := cfLoadStatement(t, client, w.period.ID, w.beto.ID)
	if beto.PdfPath == nil {
		t.Fatal("portal pdf cache miss did not persist pdf_path")
	}
	persistedPortalPDF, err := storage.Get(client.Context(), *beto.PdfPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(persistedPortalPDF) != portalResp.Body {
		t.Error("portal PDF body does not match the persisted pdf_path file")
	}
	if beto.CsvPath == nil {
		t.Fatal("portal pdf cache miss did not persist the companion csv_path")
	}
	persistedPortalCSV, err := storage.Get(client.Context(), *beto.CsvPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(persistedPortalCSV), "total_a_pagar") {
		t.Error("portal pdf cache miss did not persist a valid companion CSV")
	}
}

func TestStatementArtifactCacheHitSkipsReportReload(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w, anaStmt, _ := stBuildWorld(t, client)

	client.Attempt(jobs.RenderStatementPDFJob{StatementID: anaStmt.ID}).AssertSucceeded()

	statement := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if statement.PdfPath == nil || statement.CsvPath == nil {
		t.Fatalf("after job: pdf_path=%v csv_path=%v, want both set", statement.PdfPath, statement.CsvPath)
	}
	storedPDF, err := storage.Get(client.Context(), *statement.PdfPath)
	if err != nil {
		t.Fatal(err)
	}
	storedCSV, err := storage.Get(client.Context(), *statement.CsvPath)
	if err != nil {
		t.Fatal(err)
	}

	// A recorded path whose file vanished is a miss: regenerate and persist.
	pdfURL := stURL(w, fmt.Sprintf("/statements/%d/statement.pdf", anaStmt.ID))
	csvURL := stURL(w, fmt.Sprintf("/statements/%d/audit.csv", anaStmt.ID))
	if err := storage.Delete(client.Context(), *statement.PdfPath); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&w.fix.owner).Get(pdfURL).AssertOK().
		AssertDownload("liquidacion-ANA1-2026-10.pdf")
	if exists, err := storage.Exists(client.Context(), *statement.PdfPath); err != nil || !exists {
		t.Fatalf("pdf file not regenerated after deletion: exists=%v err=%v", exists, err)
	}
	if err := storage.Delete(client.Context(), *statement.CsvPath); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&w.fix.owner).Get(csvURL).AssertOK().
		AssertDownload("auditoria-ANA1-2026-10.csv")
	if exists, err := storage.Exists(client.Context(), *statement.CsvPath); err != nil || !exists {
		t.Fatalf("csv file not regenerated after deletion: exists=%v err=%v", exists, err)
	}

	// Corrupt the frozen totals so a full report reload would fail
	// reconciliation. Cached artifacts must still be served as-is.
	fresh := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if err := model.Update(client.Context(), &fresh, db.Values{
		"commission_cents": int64(999999),
		"net_payout_cents": int64(999999),
	}); err != nil {
		t.Fatal(err)
	}

	pdfResp := client.ActingAs(&w.fix.owner).Get(pdfURL).AssertOK().
		AssertDownload("liquidacion-ANA1-2026-10.pdf")
	if pdfResp.Body != string(storedPDF) {
		t.Error("statements pdf cache hit did not serve the persisted file")
	}

	csvResp := client.ActingAs(&w.fix.owner).Get(csvURL).AssertOK().
		AssertDownload("auditoria-ANA1-2026-10.csv")
	if csvResp.Body != string(storedCSV) {
		t.Error("statements audit csv cache hit did not serve the persisted file")
	}

	portalPDFResp := client.Get(portalPDFURL(w.ana.PortalToken, anaStmt.ID)).AssertOK().
		AssertHeaderContains("Cache-Control", "no-store")
	if portalPDFResp.Body != string(storedPDF) {
		t.Error("portal pdf cache hit did not serve the persisted file")
	}

	portalCSVResp := client.Get(portalAuditURL(w.ana.PortalToken, anaStmt.ID)).AssertOK().
		AssertHeaderContains("Cache-Control", "no-store")
	if portalCSVResp.Body != string(storedCSV) {
		t.Error("portal audit csv cache hit did not serve the persisted file")
	}
}

func TestStatementArtifactsRegenerateAsFinalAfterClose(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w, anaStmt, _ := stBuildWorld(t, client)

	draftResp := client.Get(portalPDFURL(w.ana.PortalToken, anaStmt.ID)).AssertOK().
		AssertHeaderContains("Cache-Control", "no-store")
	if !strings.Contains(draftResp.Body, "Borrador") {
		t.Fatal("pre-close portal PDF does not carry the draft marking")
	}
	beforeClose := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if beforeClose.PdfPath == nil || beforeClose.CsvPath == nil {
		t.Fatalf("pre-close download did not persist artifacts: pdf_path=%v csv_path=%v", beforeClose.PdfPath, beforeClose.CsvPath)
	}

	cfClose(t, client, w)

	closed := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if closed.PdfPath != nil || closed.CsvPath != nil {
		t.Fatalf("close left draft artifact paths set: pdf_path=%v csv_path=%v, want both cleared", closed.PdfPath, closed.CsvPath)
	}

	finalResp := client.Get(portalPDFURL(w.ana.PortalToken, anaStmt.ID)).AssertOK().
		AssertHeaderContains("Cache-Control", "no-store")
	if !strings.Contains(finalResp.Body, "cerrado") {
		t.Error("post-close portal PDF does not carry the final marking")
	}
	if strings.Contains(finalResp.Body, "Borrador") {
		t.Error("post-close portal PDF still carries the draft marking")
	}
	if finalResp.Body == draftResp.Body {
		t.Error("post-close portal PDF is the cached draft render")
	}
	after := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if after.PdfPath == nil {
		t.Error("post-close download did not persist the final pdf_path")
	}
}

func TestStaleDraftRenderCannotPublishAfterClose(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	w, anaStmt, _ := stBuildWorld(t, client)

	stale := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	cfClose(t, client, w)

	client.Attempt(jobs.RenderStatementPDFJob{StatementID: anaStmt.ID}).AssertSucceeded()
	final := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if final.PdfPath == nil || final.CsvPath == nil {
		t.Fatalf("final artifacts not persisted: pdf_path=%v csv_path=%v", final.PdfPath, final.CsvPath)
	}
	finalPDF, err := storage.Get(client.Context(), *final.PdfPath)
	if err != nil {
		t.Fatal(err)
	}
	finalCSV, err := storage.Get(client.Context(), *final.CsvPath)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := actions.EnsureStatementArtifacts(client.Context(), stale); !errors.Is(err, actions.ErrStatementStatusChanged) {
		t.Fatalf("stale draft render err = %v, want ErrStatementStatusChanged", err)
	}

	after := cfLoadStatement(t, client, w.period.ID, w.ana.ID)
	if after.PdfPath == nil || *after.PdfPath != *final.PdfPath {
		t.Errorf("pdf_path changed by stale render: %v -> %v", final.PdfPath, after.PdfPath)
	}
	if after.CsvPath == nil || *after.CsvPath != *final.CsvPath {
		t.Errorf("csv_path changed by stale render: %v -> %v", final.CsvPath, after.CsvPath)
	}
	storedPDF, err := storage.Get(client.Context(), *final.PdfPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(storedPDF, finalPDF) {
		t.Error("stale draft render overwrote the final PDF file")
	}
	storedCSV, err := storage.Get(client.Context(), *final.CsvPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(storedCSV, finalCSV) {
		t.Error("stale draft render overwrote the final CSV file")
	}
}
