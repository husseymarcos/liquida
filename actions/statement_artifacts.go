package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

var ErrStatementStatusChanged = errors.New("actions: statement status changed during artifact render")

type StatementArtifact struct {
	Path     string
	Filename string
}

func RegenerateStatementArtifacts(ctx context.Context, statement models.Statement) (models.Statement, error) {
	updated, _, err := materializeStatementArtifacts(ctx, statement)
	return updated, err
}

func StatementPDF(ctx context.Context, statement models.Statement) (StatementArtifact, error) {
	if path, ok, err := cachedArtifactPath(ctx, statement.PdfPath); err != nil {
		return StatementArtifact{}, err
	} else if ok {
		filename, err := pdfDownloadFilename(ctx, statement)
		if err != nil {
			return StatementArtifact{}, err
		}
		return StatementArtifact{Path: path, Filename: filename}, nil
	}
	updated, report, err := materializeStatementArtifacts(ctx, statement)
	if err != nil {
		return StatementArtifact{}, err
	}
	return StatementArtifact{Path: *updated.PdfPath, Filename: pdfFilename(report.Rep.Code, report.Period.YearMonth)}, nil
}

func StatementAuditCSV(ctx context.Context, statement models.Statement) (StatementArtifact, error) {
	if path, ok, err := cachedArtifactPath(ctx, statement.CsvPath); err != nil {
		return StatementArtifact{}, err
	} else if ok {
		filename, err := csvDownloadFilename(ctx, statement)
		if err != nil {
			return StatementArtifact{}, err
		}
		return StatementArtifact{Path: path, Filename: filename}, nil
	}
	updated, report, err := materializeStatementArtifacts(ctx, statement)
	if err != nil {
		return StatementArtifact{}, err
	}
	return StatementArtifact{Path: *updated.CsvPath, Filename: csvFilename(report.Rep.Code, report.Period.YearMonth)}, nil
}

func cachedArtifactPath(ctx context.Context, stored *string) (string, bool, error) {
	if stored == nil || strings.TrimSpace(*stored) == "" {
		return "", false, nil
	}
	exists, err := storage.Exists(ctx, *stored)
	if err != nil {
		return "", false, err
	}
	return *stored, exists, nil
}

func materializeStatementArtifacts(ctx context.Context, statement models.Statement) (models.Statement, StatementReport, error) {
	report, err := LoadStatementReport(ctx, statement)
	if err != nil {
		return statement, report, err
	}
	yearMonth := report.Period.YearMonth
	pdfPath := fmt.Sprintf("statements/%d/%d-%s.pdf", statement.WorkspaceID, statement.ID, yearMonth)
	pdfData := RenderStatementPDFReport(report)

	csvPath := fmt.Sprintf("statements/%d/%d-%s.csv", statement.WorkspaceID, statement.ID, yearMonth)
	csvData, err := AuditCSV(report)
	if err != nil {
		return statement, report, err
	}

	updated := statement
	err = db.Transaction(ctx, func(tx context.Context) error {
		if err := publishArtifactPathsIfStatusUnchanged(tx, statement, report.Statement.Status, pdfPath, csvPath); err != nil {
			return err
		}
		if err := storage.Put(ctx, pdfPath, pdfData); err != nil {
			return err
		}
		return storage.Put(ctx, csvPath, csvData)
	})
	if err != nil {
		return statement, report, err
	}
	updated.PdfPath = &pdfPath
	updated.CsvPath = &csvPath
	return updated, report, nil
}

func publishArtifactPathsIfStatusUnchanged(tx context.Context, statement models.Statement, expectedStatus models.StatementStatus, pdfPath, csvPath string) error {
	published, err := model.Query[models.Statement]().
		WhereEq("id", statement.ID).
		WhereEq("workspace_id", statement.WorkspaceID).
		WhereEq("status", expectedStatus).
		Update(tx, db.Values{
			"pdf_path": pdfPath,
			"csv_path": csvPath,
		})
	if err != nil {
		return err
	}
	if published == 0 {
		return ErrStatementStatusChanged
	}
	return nil
}

func pdfDownloadFilename(ctx context.Context, statement models.Statement) (string, error) {
	repCode, yearMonth, err := repCodeAndYearMonth(ctx, statement)
	if err != nil {
		return "", err
	}
	return pdfFilename(repCode, yearMonth), nil
}

func csvDownloadFilename(ctx context.Context, statement models.Statement) (string, error) {
	repCode, yearMonth, err := repCodeAndYearMonth(ctx, statement)
	if err != nil {
		return "", err
	}
	return csvFilename(repCode, yearMonth), nil
}

func repCodeAndYearMonth(ctx context.Context, statement models.Statement) (string, string, error) {
	rep, err := model.Query[models.Rep]().
		WhereEq("id", statement.RepID).
		WhereEq("workspace_id", statement.WorkspaceID).
		First(ctx)
	if err != nil {
		return "", "", err
	}
	period, err := model.Query[models.Period]().
		WhereEq("id", statement.PeriodID).
		WhereEq("workspace_id", statement.WorkspaceID).
		First(ctx)
	if err != nil {
		return "", "", err
	}
	return rep.Code, period.YearMonth, nil
}

func pdfFilename(repCode, yearMonth string) string {
	return fmt.Sprintf("liquidacion-%s.pdf", fileStem(repCode, yearMonth))
}

func csvFilename(repCode, yearMonth string) string {
	return fmt.Sprintf("auditoria-%s.csv", fileStem(repCode, yearMonth))
}

func fileStem(repCode, yearMonth string) string {
	var out strings.Builder
	for _, r := range repCode {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			out.WriteRune(r)
		default:
			out.WriteByte('-')
		}
	}
	stem := strings.Trim(out.String(), "-")
	if stem == "" {
		stem = "vendedor"
	}
	return stem + "-" + yearMonth
}
