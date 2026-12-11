package actions

import (
	"context"
	"sort"
	"strconv"

	"app/internal/statementpdf"
	"app/models"
)

// RenderStatementPDFReport renders the branded PDF deck for a verified
// statement report.
func RenderStatementPDFReport(report StatementReport) []byte {
	stmt := report.Statement
	doc := statementpdf.StatementDoc{
		WorkspaceName: report.Workspace.Name,
		Currency:      report.Workspace.Currency,
		YearMonth:     report.Period.YearMonth,
		PeriodLabel:   PeriodLabelES(report.Period.YearMonth),
		RepName:       report.Rep.Name,
		RepCode:       report.Rep.Code,
		StatusLabel:   statementStatusLabel(stmt.Status),
		Draft:         stmt.Status != models.StatementFinal,
		IvaLabel:      IvaModeLabel(stmt.IvaMode),
		IvaNote:       IvaModeNote(stmt.IvaMode),
		GrossVolume:   FormatCents(stmt.GrossVolumeCents),
		BaseVolume:    FormatCents(report.BaseVolumeCents),
		Commission:    FormatCents(stmt.CommissionCents),
		Adjustments:   FormatCents(stmt.AdjustmentsCents),
		NetPayout:     FormatCents(stmt.NetPayoutCents),
	}

	byCategory := map[string]int64{}
	var categories []string
	for _, group := range report.Groups {
		if _, ok := byCategory[group.Category]; !ok {
			categories = append(categories, group.Category)
		}
		byCategory[group.Category] += group.CommissionCents
		doc.Groups = append(doc.Groups, statementpdf.GroupRow{
			Category:   group.Category,
			Method:     group.PaymentMethod,
			Lines:      group.LineCount,
			Base:       FormatCents(group.BaseCents),
			Commission: FormatCents(group.CommissionCents),
		})
	}
	sort.SliceStable(categories, func(i, j int) bool { return byCategory[categories[i]] > byCategory[categories[j]] })
	for _, category := range categories {
		doc.CategoryShares = append(doc.CategoryShares, statementpdf.CategoryShare{
			Name:   category,
			Amount: FormatCents(byCategory[category]),
			Weight: byCategory[category],
		})
	}
	for _, adj := range report.Adjustments {
		doc.AdjustmentRows = append(doc.AdjustmentRows, statementpdf.AdjustmentRow{
			Reason: adj.Reason,
			Amount: FormatCents(adj.AmountCents),
		})
	}
	for _, detail := range report.Lines {
		row := statementpdf.DetailRow{
			Date:       shortDateES(detail.OccurredOn),
			Client:     detail.ClientName,
			Category:   detail.Category,
			Method:     detail.PaymentMethod,
			Base:       FormatCents(detail.Line.BaseCents),
			Rate:       FormatBps(detail.Line.RateBps),
			Commission: FormatCents(detail.Line.CommissionCents),
		}
		if detail.Line.PromoBps > 0 {
			row.Promo = "+" + FormatBps(detail.Line.PromoBps)
		}
		doc.DetailLines = append(doc.DetailLines, row)
	}

	if report.Previous != nil {
		prev := report.Previous
		doc.HasPrevious = true
		doc.PreviousLabel = PeriodLabelES(prev.YearMonth)
		doc.PreviousGross = FormatCents(prev.GrossVolumeCents)
		doc.PreviousCommission = FormatCents(prev.CommissionCents)
		doc.PreviousNet = FormatCents(prev.NetPayoutCents)
		doc.DeltaGross = FormatChangeBps(stmt.GrossVolumeCents, prev.GrossVolumeCents)
		doc.DeltaCommission = FormatChangeBps(stmt.CommissionCents, prev.CommissionCents)
		doc.DeltaNet = FormatChangeBps(stmt.NetPayoutCents, prev.NetPayoutCents)
	}

	return statementpdf.RenderStatement(doc)
}

// RenderStatementPDF loads a verified report and renders its deck.
func RenderStatementPDF(ctx context.Context, statementID int64) ([]byte, StatementReport, error) {
	report, err := LoadStatementReportByID(ctx, statementID)
	if err != nil {
		return nil, StatementReport{}, err
	}
	return RenderStatementPDFReport(report), report, nil
}

// RenderCompanyPDF renders the Total Company deck for a period from
// its per-IVA-mode sections.
func RenderCompanyPDF(ctx context.Context, workspace models.Workspace, period models.Period) ([]byte, error) {
	sections, err := LoadCompanySections(ctx, workspace, period)
	if err != nil {
		return nil, err
	}
	doc := statementpdf.CompanyDoc{
		WorkspaceName: workspace.Name,
		YearMonth:     period.YearMonth,
		PeriodLabel:   PeriodLabelES(period.YearMonth),
	}
	for _, section := range sections {
		sectionDoc := statementpdf.CompanySectionDoc{
			Label:       section.Label,
			Note:        section.Note,
			Gross:       FormatCents(section.GrossVolumeCents),
			Commission:  FormatCents(section.CommissionCents),
			Adjustments: FormatCents(section.AdjustmentsCents),
			Net:         FormatCents(section.NetPayoutCents),
			RepCount:    section.RepCount,
		}
		for _, row := range section.Rows {
			sectionDoc.Rows = append(sectionDoc.Rows, statementpdf.CompanyRow{
				RepName:     row.RepName,
				RepCode:     row.RepCode,
				Gross:       FormatCents(row.GrossVolumeCents),
				Commission:  FormatCents(row.CommissionCents),
				Adjustments: FormatCents(row.AdjustmentsCents),
				Net:         FormatCents(row.NetPayoutCents),
			})
		}
		doc.Sections = append(doc.Sections, sectionDoc)
	}
	return statementpdf.RenderCompany(doc), nil
}

func statementStatusLabel(status models.StatementStatus) string {
	if status == models.StatementFinal {
		return "Período cerrado"
	}
	return "Borrador"
}

// shortDateES renders a YYYY-MM-DD date as "9 dic" for tables.
func shortDateES(isoDate string) string {
	if !isISODate(isoDate) {
		return isoDate
	}
	month, _ := strconv.Atoi(isoDate[5:7])
	day, _ := strconv.Atoi(isoDate[8:10])
	if month < 1 || month > 12 {
		return isoDate
	}
	return strconv.Itoa(day) + " " + monthNamesES[month][:3]
}
