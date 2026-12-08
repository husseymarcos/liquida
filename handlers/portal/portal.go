// Package portal serves the public read-only rep portal at
// /s/{token}: a rep views their own latest closed (and
// in-progress) statements and downloads their PDF and audit CSV
// without an admin login. The token is the only credential, so
// lookup is exact-match only and every failure is a 404 that never
// redirects to login and never reveals whether a rep exists.
package portal

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type statementProp struct {
	StatementID      int64                        `json:"statement_id"`
	YearMonth        string                       `json:"year_month"`
	PeriodLabel      string                       `json:"period_label"`
	PeriodStatus     string                       `json:"period_status"`
	GrossVolumeCents int64                        `json:"gross_volume_cents"`
	CommissionCents  int64                        `json:"commission_cents"`
	AdjustmentsCents int64                        `json:"adjustments_cents"`
	NetPayoutCents   int64                        `json:"net_payout_cents"`
	IvaMode          models.IvaMode               `json:"iva_mode"`
	IvaLabel         string                       `json:"iva_label"`
	Groups           []actions.SummaryGroup       `json:"groups"`
	Adjustments      []actions.SnapshotAdjustment `json:"adjustments"`
	HasPDF           bool                         `json:"has_pdf"`
	AuditURL         string                       `json:"audit_url"`
	PdfURL           string                       `json:"pdf_url"`
}

type historyProp struct {
	StatementID    int64  `json:"statement_id"`
	YearMonth      string `json:"year_month"`
	PeriodLabel    string `json:"period_label"`
	NetPayoutCents int64  `json:"net_payout_cents"`
	AuditURL       string `json:"audit_url"`
	PdfURL         string `json:"pdf_url"`
}

func noStore(resp *web.Response) *web.Response {
	return resp.WithHeader("Cache-Control", "no-store")
}

func notFound() *web.Response {
	return noStore(web.Abort(http.StatusNotFound))
}

// resolveRep loads the rep for the {token} route parameter by exact
// match. Unknown, revoked (rotated away or emptied), and inactive
// reps all answer 404.
func resolveRep(r *web.Request) (models.Rep, *web.Response) {
	token := r.PathValue("token")
	if token == "" {
		return models.Rep{}, notFound()
	}
	rep, err := model.Query[models.Rep]().
		WhereEq("portal_token", token).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return models.Rep{}, notFound()
		}
		return models.Rep{}, noStore(web.Fail(err))
	}
	if rep.PortalToken == "" || !rep.Active {
		return models.Rep{}, notFound()
	}
	return rep, nil
}

// resolveStatement loads the {statement} route parameter and proves
// it belongs to the token's rep in the rep's workspace. Any mismatch
// is a 404, so one rep's token can never reach another rep's files.
func resolveStatement(r *web.Request, rep models.Rep) (models.Statement, *web.Response) {
	id, err := r.PathInt("statement")
	if err != nil {
		return models.Statement{}, notFound()
	}
	stmt, err := model.Find[models.Statement](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return models.Statement{}, notFound()
		}
		return models.Statement{}, noStore(web.Fail(err))
	}
	if stmt.WorkspaceID != rep.WorkspaceID || stmt.RepID != rep.ID {
		return models.Statement{}, notFound()
	}
	return stmt, nil
}

func auditURL(token string, statementID int64) string {
	return fmt.Sprintf("/s/%s/statements/%d/audit.csv", token, statementID)
}

func pdfURL(token string, statementID int64) string {
	return fmt.Sprintf("/s/%s/statements/%d/statement.pdf", token, statementID)
}

func toStatementProp(token string, stmt *actions.PortalStatement) *statementProp {
	if stmt == nil {
		return nil
	}
	return &statementProp{
		StatementID:      stmt.StatementID,
		YearMonth:        stmt.YearMonth,
		PeriodLabel:      stmt.PeriodLabel,
		PeriodStatus:     stmt.PeriodStatus,
		GrossVolumeCents: stmt.GrossVolumeCents,
		CommissionCents:  stmt.CommissionCents,
		AdjustmentsCents: stmt.AdjustmentsCents,
		NetPayoutCents:   stmt.NetPayoutCents,
		IvaMode:          stmt.IvaMode,
		IvaLabel:         stmt.IvaLabel,
		Groups:           stmt.Groups,
		Adjustments:      stmt.Adjustments,
		HasPDF:           stmt.HasPDF,
		AuditURL:         auditURL(token, stmt.StatementID),
		PdfURL:           pdfURL(token, stmt.StatementID),
	}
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

// Show renders the rep's portal page.
func Show(r *web.Request) *web.Response {
	rep, resp := resolveRep(r)
	if resp != nil {
		return resp
	}
	token := r.PathValue("token")

	data, err := actions.LoadPortalData(r, rep)
	if err != nil {
		return noStore(web.Fail(err))
	}

	history := make([]historyProp, len(data.History))
	for i, item := range data.History {
		history[i] = historyProp{
			StatementID:    item.StatementID,
			YearMonth:      item.YearMonth,
			PeriodLabel:    item.PeriodLabel,
			NetPayoutCents: item.NetPayoutCents,
			AuditURL:       auditURL(token, item.StatementID),
			PdfURL:         pdfURL(token, item.StatementID),
		}
	}

	return noStore(inertia.Render("Portal/Show", inertia.Props{
		"workspace_name": data.WorkspaceName,
		"rep_name":       data.RepName,
		"rep_code":       data.RepCode,
		"latest_closed":  toStatementProp(token, data.LatestClosed),
		"in_progress":    toStatementProp(token, data.InProgress),
		"pacing":         data.Pacing,
		"history":        history,
	}))
}

// AuditCSV streams the line-by-line audit export for the rep's own
// statement, verified against its frozen snapshot by the same
// loader the admin export uses.
func AuditCSV(r *web.Request) *web.Response {
	rep, resp := resolveRep(r)
	if resp != nil {
		return resp
	}
	stmt, resp := resolveStatement(r, rep)
	if resp != nil {
		return resp
	}

	report, err := actions.LoadStatementReport(r, stmt)
	if err != nil {
		return noStore(web.Fail(err))
	}
	data, err := actions.AuditCSV(report)
	if err != nil {
		return noStore(web.Fail(err))
	}

	name := fmt.Sprintf("auditoria-%s.csv", fileStem(report.Rep.Code, report.Period.YearMonth))
	return noStore(web.Attachment(name, bytes.NewReader(data)))
}

// ShowPDF serves the branded PDF deck for the rep's own statement.
// A previously rendered file is downloaded as stored; otherwise the
// deck is rendered on the spot from the frozen snapshot, so the
// portal never enqueues work behind the token.
func ShowPDF(r *web.Request) *web.Response {
	rep, resp := resolveRep(r)
	if resp != nil {
		return resp
	}
	stmt, resp := resolveStatement(r, rep)
	if resp != nil {
		return resp
	}

	report, err := actions.LoadStatementReport(r, stmt)
	if err != nil {
		return noStore(web.Fail(err))
	}

	name := fmt.Sprintf("liquidacion-%s.pdf", fileStem(report.Rep.Code, report.Period.YearMonth))

	if stmt.PdfPath != nil && strings.TrimSpace(*stmt.PdfPath) != "" {
		exists, err := storage.Exists(r, *stmt.PdfPath)
		if err != nil {
			return noStore(web.Fail(err))
		}
		if exists {
			return noStore(web.DiskDownload(storage.From(r), *stmt.PdfPath, name))
		}
	}

	data := actions.RenderStatementPDFReport(report)
	return noStore(web.Attachment(name, bytes.NewReader(data)))
}
