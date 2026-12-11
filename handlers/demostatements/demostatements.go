// Package demostatements serves the sample statement linked from the
// landing page, so visitors can open the PDF deck and audit CSV a rep gets.
package demostatements

import (
	"bytes"

	"go.laravel.com/web"

	"app/actions"
)

// ShowPDF downloads the sample statement's PDF deck.
func ShowPDF(r *web.Request) *web.Response {
	report, err := actions.DemoStatementReport()
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment("liquidacion-demo.pdf", bytes.NewReader(actions.RenderStatementPDFReport(report)))
}

// AuditCSV downloads the sample statement's line-by-line audit CSV.
func AuditCSV(r *web.Request) *web.Response {
	report, err := actions.DemoStatementReport()
	if err != nil {
		return web.Fail(err)
	}
	data, err := actions.AuditCSV(report)
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment("auditoria-demo.csv", bytes.NewReader(data))
}
