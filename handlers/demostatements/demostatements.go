package demostatements

import (
	"bytes"

	"go.laravel.com/web"

	"app/actions"
)

func ShowPDF(r *web.Request) *web.Response {
	report, err := actions.DemoStatementReport()
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment("liquidacion-demo.pdf", bytes.NewReader(actions.RenderStatementPDFReport(report)))
}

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
