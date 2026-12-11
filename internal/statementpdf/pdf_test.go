package statementpdf

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderStatementProducesParseablePDFWithTotals(t *testing.T) {
	out := RenderStatement(StatementDoc{
		WorkspaceName: "Distribuidora Sur SA",
		YearMonth:     "2026-10",
		PeriodLabel:   "octubre de 2026",
		RepName:       "Ana María",
		RepCode:       "ANA1",
		StatusLabel:   "Período cerrado",
		IvaLabel:      "IVA excluido",
		IvaNote:       "Base neta de IVA: cada monto bruto se dividió por (1 + alícuota de IVA) antes de aplicar la tasa.",
		GrossVolume:   "$ 1.815,00",
		BaseVolume:    "$ 1.500,00",
		Commission:    "$ 135,00",
		Adjustments:   "-$ 15,00",
		NetPayout:     "$ 120,00",
		Groups: []GroupRow{
			{Category: "Bebidas", Method: "Tarjeta", Lines: 1, Base: "$ 1.000,00", Commission: "$ 110,00"},
			{Category: "Unclassified", Method: "Efectivo", Lines: 1, Base: "$ 500,00", Commission: "$ 25,00"},
		},
		CategoryShares: []CategoryShare{
			{Name: "Bebidas", Amount: "$ 110,00", Weight: 11000},
			{Name: "Unclassified", Amount: "$ 25,00", Weight: 2500},
		},
		AdjustmentRows: []AdjustmentRow{
			{Reason: "Anticipo de quincena", Amount: "-$ 15,00"},
		},
		DetailLines: []DetailRow{
			{Date: "2026-10-05", Client: "Distribuidora Sur", Category: "Bebidas", Method: "Tarjeta", Base: "$ 1.000,00", Rate: "10 %", Promo: "+1 %", Commission: "$ 110,00"},
		},
		HasPrevious:        true,
		PreviousLabel:      "septiembre de 2026",
		PreviousGross:      "$ 1.500,00",
		PreviousCommission: "$ 100,00",
		PreviousNet:        "$ 100,00",
		DeltaGross:         "+21 %",
		DeltaCommission:    "+35 %",
		DeltaNet:           "+20 %",
	})

	if !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("output does not start with PDF header: %q", out[:min(20, len(out))])
	}
	if !bytes.Contains(out, []byte("%%EOF")) {
		t.Error("output missing EOF marker")
	}
	text := string(out)
	for _, want := range []string{
		"Ana Mar", // accented í is octal-escaped in the stream
		"$ 120,00",
		"$ 135,00",
		"$ 1.815,00",
		"Bebidas",
		"Verificaci",
		"\\341",
		"+1 %",
		"/FontFile2",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("PDF text missing %q", want)
		}
	}
	if got := strings.Count(text, "/Type /Page "); got < 1 {
		t.Errorf("page objects = %d, want at least 1", got)
	}
}

func TestRenderStatementPaginatesLongDetail(t *testing.T) {
	doc := StatementDoc{
		WorkspaceName: "Distribuidora Sur SA",
		YearMonth:     "2026-10",
		PeriodLabel:   "octubre de 2026",
		RepName:       "Ana",
		RepCode:       "ANA1",
		StatusLabel:   "Período cerrado",
		IvaLabel:      "Sin IVA",
		IvaNote:       "Este plan no aplica IVA.",
		GrossVolume:   "$ 1.000,00",
		BaseVolume:    "$ 1.000,00",
		Commission:    "$ 50,00",
		Adjustments:   "$ 0,00",
		NetPayout:     "$ 50,00",
	}
	for i := 0; i < 120; i++ {
		doc.DetailLines = append(doc.DetailLines, DetailRow{
			Date: "2026-10-05", Client: "Cliente", Category: "Bebidas", Method: "Tarjeta",
			Base: "$ 100,00", Rate: "5 %", Commission: "$ 5,00",
		})
	}
	out := RenderStatement(doc)
	text := string(out)
	pages := strings.Count(text, "/Type /Page ")
	if pages < 3 {
		t.Errorf("pages = %d, want at least 3 for 120 detail lines", pages)
	}
	if !strings.Contains(text, "Detalle del per") {
		t.Error("missing detail heading")
	}
}

func TestRenderCompanySeparatesIVASectionsWithoutMixedTotal(t *testing.T) {
	out := RenderCompany(CompanyDoc{
		WorkspaceName: "Distribuidora Sur SA",
		YearMonth:     "2026-10",
		PeriodLabel:   "octubre de 2026",
		Sections: []CompanySectionDoc{
			{
				Label: "IVA incluido", Note: "Las tasas incluyen IVA.",
				Rows:  []CompanyRow{{RepName: "Beto", RepCode: "BETO1", Gross: "$ 2.000,00", Commission: "$ 80,00", Adjustments: "$ 0,00", Net: "$ 80,00"}},
				Gross: "$ 2.000,00", Commission: "$ 80,00", Adjustments: "$ 0,00", Net: "$ 80,00", RepCount: 1,
			},
			{
				Label: "IVA excluido", Note: "Base neta de IVA.",
				Rows:  []CompanyRow{{RepName: "Ana", RepCode: "ANA1", Gross: "$ 1.815,00", Commission: "$ 135,00", Adjustments: "-$ 15,00", Net: "$ 120,00"}},
				Gross: "$ 1.815,00", Commission: "$ 135,00", Adjustments: "-$ 15,00", Net: "$ 120,00", RepCount: 1,
			},
		},
	})
	text := string(out)
	for _, want := range []string{"Total de la empresa", "IVA incluido", "IVA excluido", "$ 120,00", "$ 80,00", "Subtotal"} {
		if !strings.Contains(text, want) {
			t.Errorf("company PDF missing %q", want)
		}
	}
	if strings.Contains(text, "$ 200,00") {
		t.Error("company PDF silently summed across IVA modes ($ 200,00)")
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Error("company output does not start with PDF header")
	}
}

func TestEscapePDFEncodesSpanishAccentsAndParens(t *testing.T) {
	got := escapePDF("Liquidación (octubre) — ¡Hola!")
	for _, want := range []string{`Liquidaci\363n`, `\(octubre\)`, `\227`, `\241`} {
		if !strings.Contains(got, want) {
			t.Errorf("escapePDF = %q, want substring %q", got, want)
		}
	}
}

func TestRenderSharesKeepsSignedAmountsWhenARubroIsNegative(t *testing.T) {
	shares := func(weights ...int64) (float64, string) {
		doc := StatementDoc{CategoryShares: []CategoryShare{
			{Name: "Hardware", Amount: "$ 120,00", Weight: weights[0]},
			{Name: strings.Repeat("Devoluciones de mostrador ", 12), Amount: "-$ 20,00", Weight: weights[1]},
		}}
		b := newBuilder()
		start := b.y
		renderShares(b, doc)
		return b.y - start, b.pages[0].String()
	}

	withBar, _ := shares(12000, 2000)
	withoutBar, text := shares(12000, -2000)
	if withoutBar >= withBar {
		t.Errorf("a negative rubro still draws the proportional bar (height %.0f, positive case %.0f)", withoutBar, withBar)
	}
	for _, want := range []string{"$ 120,00", "-$ 20,00", "\\205"} {
		if !strings.Contains(text, want) {
			t.Errorf("legend missing %q", want)
		}
	}
}
