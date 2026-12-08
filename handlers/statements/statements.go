// Package statements serves frozen statement exports: the
// line-by-line audit CSV, the branded PDF deck (rendered by
// jobs.RenderStatementPDFJob) and the admin Total Company views.
package statements

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/shared"
	"app/jobs"
	"app/models"
)

type periodProp struct {
	ID        int64                  `json:"id"`
	YearMonth string                 `json:"year_month"`
	Status    models.PeriodStatus    `json:"status"`
	ClosedAt  *time.Time             `json:"closed_at"`
	Warnings  []models.PeriodWarning `json:"warnings"`
}

func toPeriodProp(period models.Period) periodProp {
	warnings := period.WarningsJSON.V
	if warnings == nil {
		warnings = []models.PeriodWarning{}
	}
	return periodProp{
		ID:        period.ID,
		YearMonth: period.YearMonth,
		Status:    period.Status,
		ClosedAt:  period.ClosedAt,
		Warnings:  warnings,
	}
}

func workspaceAndPeriod(r *web.Request) (models.Workspace, models.Period, *web.Response) {
	workspace, err := shared.Workspace(r)
	if err != nil {
		return workspace, models.Period{}, web.Fail(err)
	}
	period, err := model.FromRoute[models.Period](r, "period")
	if err != nil {
		return workspace, period, web.Fail(err)
	}
	if period.WorkspaceID != workspace.ID {
		return workspace, period, shared.NotFound()
	}
	return workspace, period, nil
}

func workspacePeriodAndStatement(r *web.Request) (models.Workspace, models.Period, models.Statement, *web.Response) {
	workspace, period, resp := workspaceAndPeriod(r)
	if resp != nil {
		return workspace, period, models.Statement{}, resp
	}
	statement, err := model.FromRoute[models.Statement](r, "statement")
	if err != nil {
		return workspace, period, statement, web.Fail(err)
	}
	if statement.WorkspaceID != workspace.ID || statement.PeriodID != period.ID {
		return workspace, period, statement, shared.NotFound()
	}
	return workspace, period, statement, nil
}

func fileStem(repCode, yearMonth string) string {
	return sanitize(repCode) + "-" + yearMonth
}

func sanitize(value string) string {
	var out strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			out.WriteRune(r)
		default:
			out.WriteByte('-')
		}
	}
	stem := strings.Trim(out.String(), "-")
	if stem == "" {
		return "vendedor"
	}
	return stem
}

// AuditCSV streams the line-by-line audit export for one statement:
// every frozen line, every frozen adjustment and closing totals rows
// that reconcile to the statement totals to the cent.
func AuditCSV(r *web.Request) *web.Response {
	_, period, statement, resp := workspacePeriodAndStatement(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.ViewStatement(&statement)); err != nil {
		return web.Fail(err)
	}

	report, err := actions.LoadStatementReport(r, statement)
	if err != nil {
		return web.Fail(err)
	}
	data, err := actions.AuditCSV(report)
	if err != nil {
		return web.Fail(err)
	}

	name := fmt.Sprintf("auditoria-%s.csv", fileStem(report.Rep.Code, period.YearMonth))
	return web.Attachment(name, bytes.NewReader(data))
}

// RenderPDF queues the branded PDF (and audit CSV snapshot) rendering
// job for one statement.
func RenderPDF(r *web.Request) *web.Response {
	workspace, period, statement, resp := workspacePeriodAndStatement(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.UpdateStatement(&statement)); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.RenderStatementPDFJob{StatementID: statement.ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Generación del PDF en cola. Cuando termine, vas a poder descargarlo desde la liquidación.")
	return web.RedirectRoute("workspaces.periods.show", "workspace", workspace.ID, "period", period.ID)
}

// ShowPDF downloads the rendered PDF deck. When no render exists yet
// it runs the render job synchronously first, so the download always
// reflects the frozen snapshot.
func ShowPDF(r *web.Request) *web.Response {
	_, period, statement, resp := workspacePeriodAndStatement(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.ViewStatement(&statement)); err != nil {
		return web.Fail(err)
	}

	if statement.PdfPath == nil || strings.TrimSpace(*statement.PdfPath) == "" {
		if err := queue.DispatchSync(r, jobs.RenderStatementPDFJob{StatementID: statement.ID}); err != nil {
			return web.Fail(err)
		}
		fresh, err := model.Find[models.Statement](r, statement.ID)
		if err != nil {
			return web.Fail(err)
		}
		statement = fresh
	} else {
		exists, err := storage.Exists(r, *statement.PdfPath)
		if err != nil {
			return web.Fail(err)
		}
		if !exists {
			if err := queue.DispatchSync(r, jobs.RenderStatementPDFJob{StatementID: statement.ID}); err != nil {
				return web.Fail(err)
			}
			fresh, err := model.Find[models.Statement](r, statement.ID)
			if err != nil {
				return web.Fail(err)
			}
			statement = fresh
		}
	}
	if statement.PdfPath == nil || strings.TrimSpace(*statement.PdfPath) == "" {
		return web.Fail(errors.New("statements: PDF render did not produce a file"))
	}

	rep, err := model.Find[models.Rep](r, statement.RepID)
	if err != nil {
		return web.Fail(err)
	}
	name := fmt.Sprintf("liquidacion-%s.pdf", fileStem(rep.Code, period.YearMonth))
	return web.DiskDownload(storage.From(r), *statement.PdfPath, name)
}

// TotalCompany renders the cross-rep summary page, grouped by IVA
// mode so gross-of-IVA and net-of-IVA figures are never summed
// together without labeling.
func TotalCompany(r *web.Request) *web.Response {
	workspace, period, resp := workspaceAndPeriod(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.ViewPeriod(&period)); err != nil {
		return web.Fail(err)
	}

	sections, err := actions.LoadCompanySections(r, workspace, period)
	if err != nil {
		return web.Fail(err)
	}

	canWrite, err := auth.Can(r, models.UpdatePeriod(&period))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Periods/TotalCompany", inertia.Props{
		"workspace": shared.Prop(workspace),
		"period":    toPeriodProp(period),
		"sections":  sections,
		"canWrite":  canWrite,
	})
}

// TotalCompanyPDF downloads the cross-rep summary deck with the same
// per-IVA-mode separation as the page.
func TotalCompanyPDF(r *web.Request) *web.Response {
	workspace, period, resp := workspaceAndPeriod(r)
	if resp != nil {
		return resp
	}
	if err := auth.Authorize(r, models.ViewPeriod(&period)); err != nil {
		return web.Fail(err)
	}

	data, err := actions.RenderCompanyPDF(r, workspace, period)
	if err != nil {
		return web.Fail(err)
	}

	name := fmt.Sprintf("total-empresa-%s.pdf", period.YearMonth)
	return web.Attachment(name, bytes.NewReader(data))
}
