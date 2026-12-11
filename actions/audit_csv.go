package actions

import (
	"bytes"
	"encoding/csv"
	"strconv"
)

// AuditCSVColumns is the header row of the line-by-line audit export.
// Money columns are integer cents so any spreadsheet or script can
// re-add every amount and land on the frozen statement totals.
var AuditCSVColumns = []string{
	"tipo",
	"fecha",
	"referencia_externa",
	"cliente",
	"categoria",
	"metodo_pago",
	"descripcion",
	"monto_bruto_cents",
	"base_cents",
	"tasa_bps",
	"promo_bps",
	"reparto_bps",
	"iva_modo",
	"iva_ajustado",
	"comision_cents",
	"ajuste_cents",
	"motivo",
}

// AuditCSV renders every frozen statement line, every frozen manual
// adjustment and the closing totals rows. The totals rows repeat the
// frozen statement amounts so a reader can check, to the cent, that
// the lines above them add up to the amount owed.
func AuditCSV(report StatementReport) ([]byte, error) {
	if err := VerifyStatementReport(report); err != nil {
		return nil, err
	}
	stmt := report.Statement

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	if err := writer.Write(AuditCSVColumns); err != nil {
		return nil, err
	}

	var commissionSum int64
	for _, detail := range report.Lines {
		line := detail.Line
		commissionSum += line.CommissionCents
		gross := ""
		if detail.GrossCents != nil {
			gross = strconv.FormatInt(*detail.GrossCents, 10)
		}
		row := []string{
			"linea",
			detail.OccurredOn,
			detail.ExternalRef,
			detail.ClientName,
			detail.Category,
			detail.PaymentMethod,
			line.Description,
			gross,
			strconv.FormatInt(line.BaseCents, 10),
			strconv.Itoa(line.EffectiveRateBps),
			strconv.Itoa(line.PromoBps),
			strconv.Itoa(line.SplitBps),
			string(stmt.IvaMode),
			strconv.FormatBool(line.IvaAdjusted),
			strconv.FormatInt(line.CommissionCents, 10),
			"",
			"",
		}
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}

	var adjustmentSum int64
	for _, adj := range report.Adjustments {
		adjustmentSum += adj.AmountCents
		row := []string{
			"ajuste",
			"",
			"",
			report.Rep.Name,
			"",
			"",
			"Ajuste manual",
			"",
			"",
			"",
			"",
			"",
			string(stmt.IvaMode),
			"",
			"",
			strconv.FormatInt(adj.AmountCents, 10),
			adj.Reason,
		}
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}

	totals := [][]string{
		{
			"total_comision", "", "", report.Rep.Name, "", "",
			"Total comisión (suma de líneas)",
			strconv.FormatInt(stmt.GrossVolumeCents, 10),
			strconv.FormatInt(report.BaseVolumeCents, 10),
			"", "", "",
			string(stmt.IvaMode), "",
			strconv.FormatInt(commissionSum, 10),
			"", "",
		},
		{
			"total_ajustes", "", "", report.Rep.Name, "", "",
			"Total ajustes manuales",
			"", "", "", "", "",
			string(stmt.IvaMode), "",
			"",
			strconv.FormatInt(adjustmentSum, 10),
			"",
		},
		{
			"total_a_pagar", "", "", report.Rep.Name, "", "",
			"Total a pagar (comisión + ajustes)",
			strconv.FormatInt(stmt.GrossVolumeCents, 10),
			strconv.FormatInt(report.BaseVolumeCents, 10),
			"", "", "",
			string(stmt.IvaMode), "",
			strconv.FormatInt(stmt.CommissionCents, 10),
			strconv.FormatInt(stmt.AdjustmentsCents, 10),
			"",
		},
	}
	for _, row := range totals {
		if err := writer.Write(row); err != nil {
			return nil, err
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
