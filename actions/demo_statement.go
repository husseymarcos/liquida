package actions

import (
	"time"

	"app/internal/commission"
	"app/models"
)

const DemoNetPayoutCents int64 = 117_600_000

type demoSale struct {
	date, ref, client, category, method string
	grossPesos                          int64
}

var demoSales = []demoSale{
	{"2026-12-01", "FC-A-10231", "Ferretería Norte", "Hardware", "Transferencia", 2_450_000},
	{"2026-12-02", "FC-A-10247", "Constructora Andes", "Hardware", "Transferencia", 3_180_000},
	{"2026-12-03", "FC-A-10252", "Estudio Pampa", "Software", "Tarjeta", 1_620_000},
	{"2026-12-04", "FC-B-04410", "Imprenta Sur", "Hardware", "Efectivo", 890_000},
	{"2026-12-05", "FC-A-10266", "Clínica del Lago", "Software", "Transferencia", 2_240_000},
	{"2026-12-07", "FC-A-10281", "Ferretería Norte", "Hardware", "Transferencia", 1_975_000},
	{"2026-12-09", "FC-A-10295", "Logística Ríos", "Hardware", "Tarjeta", 2_760_000},
	{"2026-12-10", "FC-A-10302", "Colegio San José", "Software", "Transferencia", 1_380_000},
	{"2026-12-12", "FC-B-04437", "Taller Mecánico Ruta 3", "Hardware", "Efectivo", 640_000},
	{"2026-12-14", "FC-A-10318", "Constructora Andes", "Hardware", "Transferencia", 2_915_000},
	{"2026-12-15", "FC-A-10324", "Estudio Pampa", "Software", "Tarjeta", 980_000},
	{"2026-12-17", "FC-A-10339", "Agro Litoral", "Hardware", "Transferencia", 4_070_000},
}

var demoPlan = commission.Plan{
	ID:             "demo-plan",
	ValidFrom:      "2026-12",
	IVAMode:        commission.IVANone,
	DefaultRateBps: 400,
	RateRules: []commission.RateRule{
		{Category: "Software", RateBps: 600},
	},
	Promos: []commission.Promo{
		{Category: "Hardware", PaymentMethod: "Tarjeta", ExtraBps: 100, StartDate: "2026-12-09", EndDate: "2026-12-09"},
	},
}

var demoAdjustments = []models.SnapshotAdjustment{
	{AmountCents: 2_000_000, Reason: "Premio por superar el objetivo de diciembre"},
}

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

	transactions := make([]commission.Transaction, len(demoSales))
	for i, sale := range demoSales {
		occurredOn, err := time.Parse("2006-01-02", sale.date)
		if err != nil {
			return report, err
		}
		transactions[i] = commission.Transaction{
			Ref:           sale.ref,
			ClientName:    sale.client,
			Category:      sale.category,
			PaymentMethod: sale.method,
			GrossCents:    sale.grossPesos * 100,
			OccurredOn:    occurredOn,
			SourceKind:    commission.SourcePrimarySales,
		}
	}
	adjustments := make([]commission.Adjustment, len(demoAdjustments))
	for i, adj := range demoAdjustments {
		adjustments[i] = commission.Adjustment{AmountCents: adj.AmountCents, Reason: adj.Reason}
	}

	stmt, err := commission.Calculate(commission.CalculateInput{
		Plan:         demoPlan,
		YearMonth:    "2026-12",
		Transactions: transactions,
		Adjustments:  adjustments,
	})
	if err != nil {
		return report, err
	}

	for _, line := range stmt.Lines {
		gross := line.GrossCents
		report.Lines = append(report.Lines, StatementLineDetail{
			Line: models.StatementLine{
				Description:      line.ClientName + " — " + line.Category,
				BaseCents:        line.BaseCents,
				EffectiveRateBps: line.RateBps + line.PromoBps,
				PromoBps:         line.PromoBps,
				SplitBps:         line.SplitBps,
				CommissionCents:  line.CommissionCents,
			},
			OccurredOn:    line.OccurredOn.Format("2006-01-02"),
			ExternalRef:   line.TransactionRef,
			ClientName:    line.ClientName,
			Category:      line.Category,
			PaymentMethod: line.PaymentMethod,
			GrossCents:    &gross,
		})
	}
	for _, group := range stmt.Groups {
		report.Groups = append(report.Groups, models.SummaryGroup{
			Category:        group.Category,
			PaymentMethod:   group.PaymentMethod,
			LineCount:       group.LineCount,
			GrossCents:      group.GrossCents,
			BaseCents:       group.BaseCents,
			CommissionCents: group.CommissionCents,
		})
	}

	report.Adjustments = demoAdjustments
	report.BaseVolumeCents = stmt.BaseVolumeCents
	report.Statement = models.Statement{
		GrossVolumeCents: stmt.GrossVolumeCents,
		CommissionCents:  stmt.CommissionCents,
		AdjustmentsCents: stmt.AdjustmentsCents,
		NetPayoutCents:   stmt.NetPayoutCents,
		IvaMode:          models.IvaMode(stmt.IVAMode),
		Status:           models.StatementFinal,
	}

	return report, VerifyStatementReport(report)
}
