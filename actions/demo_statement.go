package actions

import (
	"sort"

	"app/models"
)

// DemoNetPayoutCents is what the landing page shows as Martín's December
// payout; the demo statement below must land on it to the cent.
const DemoNetPayoutCents int64 = 117_600_000

type demoSale struct {
	date, ref, client, category, method string
	grossPesos                          int64
	rateBps, promoBps                   int
}

var demoSales = []demoSale{
	{"2026-12-01", "FC-A-10231", "Ferretería Norte", "Hardware", "Transferencia", 2_450_000, 400, 0},
	{"2026-12-02", "FC-A-10247", "Constructora Andes", "Hardware", "Transferencia", 3_180_000, 400, 0},
	{"2026-12-03", "FC-A-10252", "Estudio Pampa", "Software", "Tarjeta", 1_620_000, 600, 0},
	{"2026-12-04", "FC-B-04410", "Imprenta Sur", "Hardware", "Efectivo", 890_000, 400, 0},
	{"2026-12-05", "FC-A-10266", "Clínica del Lago", "Software", "Transferencia", 2_240_000, 600, 0},
	{"2026-12-07", "FC-A-10281", "Ferretería Norte", "Hardware", "Transferencia", 1_975_000, 400, 0},
	{"2026-12-09", "FC-A-10295", "Logística Ríos", "Hardware", "Tarjeta", 2_760_000, 400, 100},
	{"2026-12-10", "FC-A-10302", "Colegio San José", "Software", "Transferencia", 1_380_000, 600, 0},
	{"2026-12-12", "FC-B-04437", "Taller Mecánico Ruta 3", "Hardware", "Efectivo", 640_000, 400, 0},
	{"2026-12-14", "FC-A-10318", "Constructora Andes", "Hardware", "Transferencia", 2_915_000, 400, 0},
	{"2026-12-15", "FC-A-10324", "Estudio Pampa", "Software", "Tarjeta", 980_000, 600, 0},
	{"2026-12-17", "FC-A-10339", "Agro Litoral", "Hardware", "Transferencia", 4_070_000, 400, 0},
}

var demoAdjustments = []SnapshotAdjustment{
	{AmountCents: 2_000_000, Reason: "Premio por superar el objetivo de diciembre"},
}

// DemoStatementReport is a sample statement for the public landing page:
// a fictional rep and workspace, reconciled like a real one so the PDF and
// audit CSV render through the same code paths as the rep portal.
func DemoStatementReport() (StatementReport, error) {
	report := StatementReport{
		Workspace: models.Workspace{Name: "Distribuidora Ejemplo (demo)", Currency: "ARS"},
		Period:    models.Period{YearMonth: "2026-12"},
		Rep:       models.Rep{Name: "Martín Gómez", Code: "MG-01"},
		Previous: &PreviousStatement{
			YearMonth:        "2026-11",
			GrossVolumeCents: 2_610_000_000,
			CommissionCents:  119_500_000,
			NetPayoutCents:   121_500_000,
		},
	}

	groups := map[[2]string]*SummaryGroup{}
	var gross, commission int64
	for _, sale := range demoSales {
		base := sale.grossPesos * 100
		cents := base * int64(sale.rateBps+sale.promoBps) / 10_000
		line := models.StatementLine{
			Description:      sale.client + " — " + sale.category,
			BaseCents:        base,
			EffectiveRateBps: sale.rateBps + sale.promoBps,
			PromoBps:         sale.promoBps,
			SplitBps:         10_000,
			CommissionCents:  cents,
		}
		report.Lines = append(report.Lines, StatementLineDetail{
			Line:          line,
			OccurredOn:    sale.date,
			ExternalRef:   sale.ref,
			ClientName:    sale.client,
			Category:      sale.category,
			PaymentMethod: sale.method,
			GrossCents:    &base,
		})

		key := [2]string{sale.category, sale.method}
		if groups[key] == nil {
			groups[key] = &SummaryGroup{Category: sale.category, PaymentMethod: sale.method}
		}
		groups[key].LineCount++
		groups[key].GrossCents += base
		groups[key].BaseCents += base
		groups[key].CommissionCents += cents
		gross += base
		commission += cents
	}
	for _, group := range groups {
		report.Groups = append(report.Groups, *group)
	}
	sort.Slice(report.Groups, func(i, j int) bool {
		if report.Groups[i].Category != report.Groups[j].Category {
			return report.Groups[i].Category < report.Groups[j].Category
		}
		return report.Groups[i].PaymentMethod < report.Groups[j].PaymentMethod
	})

	var adjustments int64
	for _, adj := range demoAdjustments {
		adjustments += adj.AmountCents
	}
	report.Adjustments = demoAdjustments
	report.BaseVolumeCents = gross
	report.Statement = models.Statement{
		GrossVolumeCents: gross,
		CommissionCents:  commission,
		AdjustmentsCents: adjustments,
		NetPayoutCents:   commission + adjustments,
		IvaMode:          models.IvaNone,
		Status:           models.StatementFinal,
	}

	return report, VerifyStatementReport(report)
}
