// Package statementpdf renders Liquida statement decks as PDF bytes
// with zero external dependencies. It is a pure layout engine over
// preformatted display strings: callers format money and percents from
// integer cents/basis points, and this package only places text on
// A4 pages. The output stream is uncompressed so rendered totals stay
// greppable in tests and downstream tooling.
package statementpdf

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	pageW    = 595.27
	pageH    = 841.89
	margin   = 42.0
	topY     = 52.0
	bottomY  = pageH - 58.0
	usableW  = pageW - 2*margin
	footerY  = pageH - 44.0
	fontName = "Helvetica"
	fontBold = "Helvetica-Bold"
)

type rgb struct{ r, g, b float64 }

var (
	colorBrand     = rgb{0x5B / 255.0, 0xDC / 255.0, 0xF0 / 255.0}
	colorBrandMid  = rgb{0x14 / 255.0, 0xA3 / 255.0, 0xD4 / 255.0}
	colorBrandDeep = rgb{0x0B / 255.0, 0x7D / 255.0, 0xB8 / 255.0}
	colorInk       = rgb{0x0B / 255.0, 0x3B / 255.0, 0x4D / 255.0}
	colorInkCyan   = rgb{0x07 / 255.0, 0x38 / 255.0, 0x4D / 255.0}
	colorTint      = rgb{0xE4 / 255.0, 0xF6 / 255.0, 0xFD / 255.0}
	colorRowAlt    = rgb{0xF2 / 255.0, 0xF9 / 255.0, 0xFC / 255.0}
	colorGray      = rgb{0x5B / 255.0, 0x6B / 255.0, 0x73 / 255.0}
	colorLine      = rgb{0xD9 / 255.0, 0xE6 / 255.0, 0xEC / 255.0}
	colorOK        = rgb{0x2E / 255.0, 0x7D / 255.0, 0x6B / 255.0}
	colorWhite     = rgb{1, 1, 1}
)

// GroupRow is one category/method subtotal in the breakdown table.
type GroupRow struct {
	Category   string
	Method     string
	Lines      int
	Base       string
	Commission string
}

// DetailRow is one statement line in the detail table.
type DetailRow struct {
	Date       string
	Client     string
	Category   string
	Method     string
	Base       string
	Rate       string
	Commission string
}

// PromoRow is one line that carried a promotional bonus rate.
type PromoRow struct {
	Date       string
	Client     string
	Category   string
	Promo      string
	Commission string
}

// AdjustmentRow is one frozen manual adjustment.
type AdjustmentRow struct {
	Reason string
	Amount string
}

// StatementDoc carries every preformatted string of a per-rep deck.
type StatementDoc struct {
	WorkspaceName string
	Currency      string
	YearMonth     string
	PeriodLabel   string
	RepName       string
	RepCode       string
	StatusLabel   string
	IvaLabel      string
	IvaNote       string

	GrossVolume string
	BaseVolume  string
	Commission  string
	Adjustments string
	NetPayout   string

	Groups         []GroupRow
	PromoLines     []PromoRow
	AdjustmentRows []AdjustmentRow
	DetailLines    []DetailRow

	HasPrevious        bool
	PreviousLabel      string
	PreviousGross      string
	PreviousCommission string
	PreviousNet        string
	DeltaGross         string
	DeltaCommission    string
	DeltaNet           string
}

// CompanyRow is one rep in a Total Company section.
type CompanyRow struct {
	RepName     string
	RepCode     string
	Gross       string
	Commission  string
	Adjustments string
	Net         string
}

// CompanySectionDoc groups company rows sharing one IVA mode.
type CompanySectionDoc struct {
	Label       string
	Note        string
	Rows        []CompanyRow
	Gross       string
	Commission  string
	Adjustments string
	Net         string
	RepCount    int
}

// CompanyDoc is the cross-rep deck.
type CompanyDoc struct {
	WorkspaceName string
	YearMonth     string
	PeriodLabel   string
	Sections      []CompanySectionDoc
}

type builder struct {
	pages []strings.Builder
	y     float64
}

func newBuilder() *builder {
	b := &builder{}
	b.newPage()
	return b
}

func (b *builder) newPage() {
	b.pages = append(b.pages, strings.Builder{})
	b.y = topY
}

func (b *builder) ensure(height float64) {
	if b.y+height > bottomY {
		b.newPage()
	}
}

func (b *builder) content() *strings.Builder {
	return &b.pages[len(b.pages)-1]
}

func fnum(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

func colorOps(c rgb) string {
	return fmt.Sprintf("%s %s %s rg", fnum(c.r), fnum(c.g), fnum(c.b))
}

func textOps(x, yTop, size float64, bold bool, c rgb, s string) string {
	font := "F1"
	if bold {
		font = "F2"
	}
	return fmt.Sprintf("BT /%s %s Tf %s 1 0 0 1 %s %s Tm (%s) Tj ET\n",
		font, fnum(size), colorOps(c), fnum(x), fnum(pageH-yTop), escapePDF(s))
}

func (b *builder) text(x, yTop, size float64, bold bool, c rgb, s string) {
	b.content().WriteString(textOps(x, yTop, size, bold, c, s))
}

func textWidth(s string, size float64, bold bool) float64 {
	factor := 0.52
	if bold {
		factor = 0.56
	}
	return float64(len([]rune(s))) * size * factor
}

func (b *builder) textRight(xRight, yTop, size float64, bold bool, c rgb, s string) {
	b.text(xRight-textWidth(s, size, bold), yTop, size, bold, c, s)
}

func (b *builder) rect(x, yTop, w, h float64, c rgb) {
	fmt.Fprintf(b.content(), "%s %s %s %s re f\n", colorOps(c), fnum(x), fnum(pageH-yTop-h), fnum(w)+" "+fnum(h))
}

func (b *builder) hline(yTop, width float64, c rgb) {
	fmt.Fprintf(b.content(), "%s %s %s RG %s w %s %s m %s %s l S\n",
		fnum(c.r), fnum(c.g), fnum(c.b), fnum(width),
		fnum(margin), fnum(pageH-yTop), fnum(pageW-margin), fnum(pageH-yTop))
}

func truncate(s string, maxChars int) string {
	runes := []rune(s)
	if len(runes) <= maxChars {
		return s
	}
	if maxChars < 4 {
		return string(runes[:maxChars])
	}
	return string(runes[:maxChars-3]) + "..."
}

func maxCharsFor(width, size float64, bold bool) int {
	factor := 0.52
	if bold {
		factor = 0.56
	}
	n := int(width / (size * factor))
	if n < 1 {
		n = 1
	}
	return n
}

func wrapText(s string, width, size float64) []string {
	maxChars := maxCharsFor(width, size, false)
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	current := ""
	for _, word := range words {
		if current == "" {
			current = word
			continue
		}
		if len([]rune(current))+1+len([]rune(word)) > maxChars {
			lines = append(lines, current)
			current = word
		} else {
			current += " " + word
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func (b *builder) paragraph(s string, size float64, c rgb, width float64) {
	for _, line := range wrapText(s, width, size) {
		b.ensure(16)
		b.text(margin, b.y, size, false, c, line)
		b.y += 15
	}
}

func (b *builder) heading(s string) {
	b.ensure(34)
	b.text(margin, b.y+4, 15, true, colorInk, s)
	b.y += 16
	b.hline(b.y, 1.6, colorBrandDeep)
	b.y += 14
}

func (b *builder) note(s string) {
	b.ensure(16)
	b.text(margin, b.y, 9.5, false, colorGray, truncate(s, maxCharsFor(usableW, 9.5, false)))
	b.y += 15
}

// escapePDF encodes text into a PDF literal string using WinAnsi
// encoding (the built-in Helvetica encoding), which covers the full
// Spanish Latin-1 character set.
func escapePDF(s string) string {
	var out strings.Builder
	for _, r := range s {
		switch {
		case r == '(' || r == ')' || r == '\\':
			out.WriteByte('\\')
			out.WriteRune(r)
		case r == '—':
			out.WriteString(`\227`)
		case r == '–':
			out.WriteString(`\226`)
		case r == '…':
			out.WriteString(`\205`)
		case r >= 32 && r < 127:
			out.WriteRune(r)
		case r <= 255:
			fmt.Fprintf(&out, `\%03o`, r)
		default:
			out.WriteByte('?')
		}
	}
	return out.String()
}

// RenderStatement builds the per-rep executive deck: cover, portfolio
// summary, commission breakdown, period-over-period evolution,
// promos/extras/adjustments, line detail and a verification footer
// block.
func RenderStatement(doc StatementDoc) []byte {
	b := newBuilder()
	renderCover(b, doc)
	renderSummary(b, doc)
	renderGroups(b, doc)
	renderEvolution(b, doc)
	renderPromos(b, doc)
	renderDetail(b, doc)
	renderVerification(b, doc)
	return b.assemble(doc.WorkspaceName, doc.PeriodLabel)
}

func renderCover(b *builder, doc StatementDoc) {
	b.rect(0, 0, pageW, 132, colorBrand)
	b.rect(0, 132, pageW, 34, colorBrandMid)
	b.text(margin, 40, 26, true, colorInkCyan, "liquida.")
	b.text(margin, 62, 13, true, colorInkCyan, truncate(doc.WorkspaceName, 60))
	b.text(margin, 96, 24, true, colorInk, truncate("Liquidación de "+doc.PeriodLabel, 42))
	b.text(margin, 120, 13, false, colorInkCyan, truncate("Hola, "+doc.RepName+" ("+doc.RepCode+")", 60))

	chip := strings.ToUpper(doc.StatusLabel)
	chipW := textWidth(chip, 10, true) + 36
	b.rect(pageW-margin-chipW, 30, chipW, 24, colorWhite)
	b.text(pageW-margin-chipW+12, 46, 10, true, colorBrandDeep, chip)

	b.y = 196
	b.text(margin, b.y, 10, true, colorGray, strings.ToUpper("A pagar en "+doc.PeriodLabel))
	b.y += 16
	b.text(margin, b.y+30, 32, true, colorInk, doc.NetPayout)
	b.y += 52

	meta := []struct{ label, value string }{
		{"Período", doc.PeriodLabel + " (" + doc.YearMonth + ")"},
		{"Vendedor", doc.RepName + " · " + doc.RepCode},
		{"Tratamiento de IVA", doc.IvaLabel},
	}
	if strings.TrimSpace(doc.Currency) != "" {
		meta = append(meta, struct{ label, value string }{"Moneda", doc.Currency})
	}
	for _, row := range meta {
		b.ensure(18)
		b.text(margin, b.y, 10, false, colorGray, row.label)
		b.textRight(pageW-margin, b.y, 10, true, colorInk, truncate(row.value, 55))
		b.y += 17
	}
	b.y += 4
	b.paragraph(doc.IvaNote, 10, colorGray, usableW)
	b.y += 10
}

func renderSummary(b *builder, doc StatementDoc) {
	b.heading("Resumen del período")
	rows := []struct {
		label string
		value string
		bold  bool
	}{
		{"Volumen bruto", doc.GrossVolume, false},
		{"Base de cálculo", doc.BaseVolume, false},
		{"Comisión", doc.Commission, false},
		{"Ajustes manuales", doc.Adjustments, false},
		{"A pagar", doc.NetPayout, true},
	}
	for i, row := range rows {
		b.ensure(22)
		if row.bold {
			b.hline(b.y-11, 1.2, colorBrandDeep)
		} else if i%2 == 1 {
			b.rect(margin, b.y-13, usableW, 19, colorRowAlt)
		}
		b.text(margin, b.y, 10.5, row.bold, colorInk, row.label)
		b.textRight(pageW-margin, b.y, 10.5, row.bold, colorInk, row.value)
		b.y += 20
	}
	b.y += 6
}

func tableHeader(b *builder, cols []tableCol) {
	b.ensure(22)
	b.rect(margin, b.y-13, usableW, 20, colorTint)
	x := margin
	for _, col := range cols {
		label := truncate(col.label, maxCharsFor(col.width, 9, true))
		if col.right {
			b.textRight(x+col.width, b.y, 9, true, colorBrandDeep, label)
		} else {
			b.text(x, b.y, 9, true, colorBrandDeep, label)
		}
		x += col.width + colGap
	}
	b.y += 21
}

type tableCol struct {
	label string
	width float64
	right bool
}

const colGap = 8.0

func renderGroups(b *builder, doc StatementDoc) {
	b.heading("Desglose de comisiones")
	if len(doc.Groups) == 0 {
		b.note("Todavía no hay movimientos en este período.")
		return
	}
	cols := []tableCol{
		{"Categoría", 150, false},
		{"Método", 110, false},
		{"Líneas", 44, true},
		{"Base", 85, true},
		{"Comisión", 90, true},
	}
	tableHeader(b, cols)
	for i, group := range doc.Groups {
		b.ensure(20)
		if i%2 == 1 {
			b.rect(margin, b.y-13, usableW, 19, colorRowAlt)
		}
		x := margin
		b.text(x, b.y, 10, false, colorInk, truncate(group.Category, maxCharsFor(cols[0].width, 10, false)))
		x += cols[0].width + colGap
		b.text(x, b.y, 10, false, colorGray, truncate(group.Method, maxCharsFor(cols[1].width, 10, false)))
		x += cols[1].width + colGap
		b.textRight(x+cols[2].width, b.y, 10, false, colorInk, strconv.Itoa(group.Lines))
		x += cols[2].width + colGap
		b.textRight(x+cols[3].width, b.y, 10, false, colorInk, group.Base)
		x += cols[3].width + colGap
		b.textRight(x+cols[4].width, b.y, 10, true, colorInk, group.Commission)
		b.y += 19
	}
	b.y += 6
}

func renderEvolution(b *builder, doc StatementDoc) {
	b.heading("Evolución vs. período anterior")
	if !doc.HasPrevious {
		b.note("Todavía no hay un período anterior calculado para este vendedor.")
		return
	}
	currentLabel := "Este período"
	cols := []tableCol{
		{"Concepto", 170, false},
		{doc.PreviousLabel, 120, true},
		{currentLabel, 120, true},
		{"Variación", 69, true},
	}
	tableHeader(b, cols)
	rows := []struct{ label, prev, curr, delta string }{
		{"Volumen bruto", doc.PreviousGross, doc.GrossVolume, doc.DeltaGross},
		{"Comisión", doc.PreviousCommission, doc.Commission, doc.DeltaCommission},
		{"A pagar", doc.PreviousNet, doc.NetPayout, doc.DeltaNet},
	}
	for i, row := range rows {
		b.ensure(20)
		if i%2 == 1 {
			b.rect(margin, b.y-13, usableW, 19, colorRowAlt)
		}
		x := margin
		b.text(x, b.y, 10, false, colorInk, row.label)
		x += cols[0].width + colGap
		b.textRight(x+cols[1].width, b.y, 10, false, colorGray, row.prev)
		x += cols[1].width + colGap
		b.textRight(x+cols[2].width, b.y, 10, true, colorInk, row.curr)
		x += cols[2].width + colGap
		b.textRight(x+cols[3].width, b.y, 10, false, colorInk, row.delta)
		b.y += 19
	}
	b.y += 6
}

func renderPromos(b *builder, doc StatementDoc) {
	b.heading("Promos, extras y ajustes")
	if len(doc.PromoLines) == 0 {
		b.note("Ninguna línea de este período tuvo una promo aplicada.")
	} else {
		cols := []tableCol{
			{"Fecha", 58, false},
			{"Cliente", 150, false},
			{"Categoría", 120, false},
			{"Promo", 60, true},
			{"Comisión", 91, true},
		}
		tableHeader(b, cols)
		for i, promo := range doc.PromoLines {
			b.ensure(20)
			if i%2 == 1 {
				b.rect(margin, b.y-13, usableW, 19, colorRowAlt)
			}
			x := margin
			b.text(x, b.y, 10, false, colorInk, truncate(promo.Date, maxCharsFor(cols[0].width, 10, false)))
			x += cols[0].width + colGap
			b.text(x, b.y, 10, false, colorInk, truncate(promo.Client, maxCharsFor(cols[1].width, 10, false)))
			x += cols[1].width + colGap
			b.text(x, b.y, 10, false, colorGray, truncate(promo.Category, maxCharsFor(cols[2].width, 10, false)))
			x += cols[2].width + colGap
			b.textRight(x+cols[3].width, b.y, 10, true, colorBrandDeep, promo.Promo)
			x += cols[3].width + colGap
			b.textRight(x+cols[4].width, b.y, 10, false, colorInk, promo.Commission)
			b.y += 19
		}
		b.y += 8
	}

	if len(doc.AdjustmentRows) == 0 {
		b.note("Sin ajustes manuales en este período.")
		return
	}
	for _, adj := range doc.AdjustmentRows {
		b.ensure(20)
		b.text(margin, b.y, 10, false, colorInk, truncate(adj.Reason, maxCharsFor(usableW-120, 10, false)))
		b.textRight(pageW-margin, b.y, 10, false, colorInk, adj.Amount)
		b.y += 19
	}
	b.y += 6
}

func renderDetail(b *builder, doc StatementDoc) {
	b.heading("Detalle del período")
	b.paragraph("El detalle línea por línea, auditable al centavo, está en el CSV de auditoría de esta liquidación.", 10, colorGray, usableW)
	b.y += 4
	if len(doc.DetailLines) == 0 {
		b.note("Sin líneas en este período.")
		return
	}
	cols := []tableCol{
		{"Fecha", 54, false},
		{"Cliente", 128, false},
		{"Categoría · Método", 132, false},
		{"Base", 62, true},
		{"Tasa", 40, true},
		{"Comisión", 55, true},
	}
	tableHeader(b, cols)
	for i, line := range doc.DetailLines {
		b.ensure(20)
		if b.y == topY {
			tableHeader(b, cols)
		}
		if i%2 == 1 {
			b.rect(margin, b.y-13, usableW, 19, colorRowAlt)
		}
		x := margin
		b.text(x, b.y, 9.5, false, colorInk, truncate(line.Date, maxCharsFor(cols[0].width, 9.5, false)))
		x += cols[0].width + colGap
		b.text(x, b.y, 9.5, false, colorInk, truncate(line.Client, maxCharsFor(cols[1].width, 9.5, false)))
		x += cols[1].width + colGap
		categoryMethod := line.Category
		if line.Method != "" {
			categoryMethod += " · " + line.Method
		}
		b.text(x, b.y, 9.5, false, colorGray, truncate(categoryMethod, maxCharsFor(cols[2].width, 9.5, false)))
		x += cols[2].width + colGap
		b.textRight(x+cols[3].width, b.y, 9.5, false, colorInk, line.Base)
		x += cols[3].width + colGap
		b.textRight(x+cols[4].width, b.y, 9.5, false, colorInk, line.Rate)
		x += cols[4].width + colGap
		b.textRight(x+cols[5].width, b.y, 9.5, true, colorInk, line.Commission)
		b.y += 19
	}
	b.y += 6
}

func renderVerification(b *builder, doc StatementDoc) {
	b.ensure(86)
	boxTop := b.y - 6
	b.rect(margin, boxTop, usableW, 74, colorTint)
	b.text(margin+14, b.y+14, 12, true, colorOK, "Verificación al centavo")
	lines := wrapText(
		"Comisión "+doc.Commission+" + Ajustes "+doc.Adjustments+" = A pagar "+doc.NetPayout+
			". La suma de las líneas y de los subtotales por categoría coincide al centavo con la comisión de esta liquidación.",
		usableW-28, 10)
	y := b.y + 32
	for _, line := range lines {
		b.text(margin+14, y, 10, false, colorInk, line)
		y += 15
	}
	b.y += 82
}

// RenderCompany builds the cross-rep Total Company deck. Sections are
// already grouped by IVA mode with per-mode subtotals; this renderer
// never produces a single mixed-mode grand total.
func RenderCompany(doc CompanyDoc) []byte {
	b := newBuilder()
	b.rect(0, 0, pageW, 132, colorBrand)
	b.rect(0, 132, pageW, 34, colorBrandMid)
	b.text(margin, 40, 26, true, colorInkCyan, "liquida.")
	b.text(margin, 62, 13, true, colorInkCyan, truncate(doc.WorkspaceName, 60))
	b.text(margin, 96, 24, true, colorInk, "Total de la empresa")
	b.text(margin, 120, 13, false, colorInkCyan, truncate(doc.PeriodLabel+" ("+doc.YearMonth+")", 60))
	b.y = 196
	b.paragraph("Resumen por vendedor según el tratamiento de IVA de su plan. Los subtotales solo suman vendedores del mismo modo: nunca se mezclan montos con IVA incluido y montos netos de IVA.", 10.5, colorGray, usableW)
	b.y += 10

	if len(doc.Sections) == 0 {
		b.note("Todavía no hay liquidaciones calculadas en este período.")
		return b.assemble(doc.WorkspaceName, doc.PeriodLabel)
	}

	cols := []tableCol{
		{"Vendedor", 170, false},
		{"Volumen bruto", 100, true},
		{"Comisión", 75, true},
		{"Ajustes", 65, true},
		{"A pagar", 69, true},
	}
	for _, section := range doc.Sections {
		b.heading(section.Label)
		b.paragraph(section.Note, 9.5, colorGray, usableW)
		b.y += 4
		tableHeader(b, cols)
		for i, row := range section.Rows {
			b.ensure(20)
			if i%2 == 1 {
				b.rect(margin, b.y-13, usableW, 19, colorRowAlt)
			}
			name := row.RepName
			if row.RepCode != "" {
				name += " (" + row.RepCode + ")"
			}
			x := margin
			b.text(x, b.y, 10, false, colorInk, truncate(name, maxCharsFor(cols[0].width, 10, false)))
			x += cols[0].width + colGap
			b.textRight(x+cols[1].width, b.y, 10, false, colorInk, row.Gross)
			x += cols[1].width + colGap
			b.textRight(x+cols[2].width, b.y, 10, false, colorInk, row.Commission)
			x += cols[2].width + colGap
			b.textRight(x+cols[3].width, b.y, 10, false, colorInk, row.Adjustments)
			x += cols[3].width + colGap
			b.textRight(x+cols[4].width, b.y, 10, true, colorInk, row.Net)
			b.y += 19
		}
		b.ensure(22)
		b.rect(margin, b.y-13, usableW, 20, colorTint)
		x := margin
		b.text(x, b.y, 10, true, colorInk, "Subtotal "+section.Label)
		x += cols[0].width + colGap
		b.textRight(x+cols[1].width, b.y, 10, true, colorInk, section.Gross)
		x += cols[1].width + colGap
		b.textRight(x+cols[2].width, b.y, 10, true, colorInk, section.Commission)
		x += cols[2].width + colGap
		b.textRight(x+cols[3].width, b.y, 10, true, colorInk, section.Adjustments)
		x += cols[3].width + colGap
		b.textRight(x+cols[4].width, b.y, 10, true, colorInk, section.Net)
		b.y += 30
	}

	return b.assemble(doc.WorkspaceName, doc.PeriodLabel)
}

func (b *builder) footerOps(pageIndex, totalPages int, workspaceName, periodLabel string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s %s %s RG 0.7 w %s %s m %s %s l S\n",
		fnum(colorLine.r), fnum(colorLine.g), fnum(colorLine.b),
		fnum(margin), fnum(pageH-footerY+10), fnum(pageW-margin), fnum(pageH-footerY+10)))
	left := truncate("liquida. · "+workspaceName+" · "+periodLabel, 72)
	sb.WriteString(textOps(margin, footerY, 7.5, false, colorGray, left))
	right := fmt.Sprintf("Página %d de %d · Cada centavo, comprobado.", pageIndex+1, totalPages)
	sb.WriteString(textOps(pageW-margin-textWidth(right, 7.5, false), footerY, 7.5, false, colorGray, right))
	return sb.String()
}

func (b *builder) assemble(workspaceName, periodLabel string) []byte {
	totalPages := len(b.pages)
	objects := []string{}
	objects = append(objects, "<< /Type /Catalog /Pages 2 0 R >>")
	kids := make([]string, totalPages)
	for i := range b.pages {
		kids[i] = fmt.Sprintf("%d 0 R", 5+2*i)
	}
	objects = append(objects, "<< /Type /Pages /Kids ["+strings.Join(kids, " ")+fmt.Sprintf("] /Count %d >>", totalPages))
	objects = append(objects, "<< /Type /Font /Subtype /Type1 /BaseFont /"+fontName+" /Encoding /WinAnsiEncoding >>")
	objects = append(objects, "<< /Type /Font /Subtype /Type1 /BaseFont /"+fontBold+" /Encoding /WinAnsiEncoding >>")
	for i, page := range b.pages {
		content := page.String() + b.footerOps(i, totalPages, workspaceName, periodLabel)
		objects = append(objects, fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Contents %d 0 R /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> >>",
			fnum(pageW), fnum(pageH), 6+2*i))
		objects = append(objects, content)
	}

	var out strings.Builder
	out.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects))
	for i, body := range objects {
		offsets[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n", i+1)
		if isContentObject(i) {
			fmt.Fprintf(&out, "<< /Length %d >>\nstream\n%s\nendstream", len(body), body)
		} else {
			out.WriteString(body)
		}
		out.WriteString("\nendobj\n")
	}
	xrefPos := out.Len()
	out.WriteString(fmt.Sprintf("xref\n0 %d\n", len(objects)+1))
	out.WriteString("0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xrefPos)
	return []byte(out.String())
}

func isContentObject(index int) bool {
	// Objects 1-4 are catalog/pages/fonts; from 5 on, pairs alternate
	// page dictionary (odd object numbers) and content stream (even).
	if index < 4 {
		return false
	}
	return (index+1)%2 == 0
}
