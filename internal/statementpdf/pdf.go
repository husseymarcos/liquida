// Package statementpdf renders Liquida statement decks as PDF bytes
// with zero external dependencies. It is a pure layout engine over
// preformatted display strings: callers format money and percents from
// integer cents/basis points, and this package only places them on A4
// pages in the app's design system (Geist, neutral cards, one cyan
// accent). Page content streams are uncompressed so rendered totals
// stay greppable in tests and downstream tooling.
package statementpdf

import (
	"fmt"
	"strconv"
	"strings"
)

// GroupRow is one category/method subtotal in the breakdown table.
type GroupRow struct {
	Category   string
	Method     string
	Lines      int
	Base       string
	Commission string
}

// CategoryShare is one category's slice of the commission, for the
// "where it comes from" bar. Weight only sets the slice's length.
type CategoryShare struct {
	Name   string
	Amount string
	Weight int64
}

// DetailRow is one statement line in the detail table. Promo is the
// promotional rate on top of Rate ("+1 %"), empty when there is none.
type DetailRow struct {
	Date       string
	Client     string
	Category   string
	Method     string
	Base       string
	Rate       string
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
	Draft         bool
	IvaLabel      string
	IvaNote       string

	GrossVolume string
	BaseVolume  string
	Commission  string
	Adjustments string
	NetPayout   string

	Groups         []GroupRow
	CategoryShares []CategoryShare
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

// RenderStatement builds the per-rep deck: the payout up front on a dark
// card, the period's key figures, where the commission comes from, the
// breakdown and the comparison with last period; then every sale and the
// to-the-cent verification on the following pages.
func RenderStatement(doc StatementDoc) []byte {
	b := newBuilder()
	renderCover(b, doc)
	renderShares(b, doc)
	renderBreakdown(b, doc)
	renderEvolution(b, doc)

	b.pageHeader = func(b *builder) {
		b.wordmark()
		b.textRight(pageW-margin, topY+14.5, style{regular, 9, colorMuted, 0}, doc.RepName+" · "+doc.PeriodLabel)
		b.y = topY + 44
	}
	b.newPage()
	renderDetail(b, doc)
	renderVerification(b, doc)

	left := doc.WorkspaceName + " · Liquidación de " + doc.PeriodLabel + " · " + repLabel(doc.RepName, doc.RepCode)
	return b.assemble(footer(left))
}

func repLabel(name, code string) string {
	if code == "" {
		return name
	}
	return name + " (" + code + ")"
}

func footer(left string) func(page, total int) string {
	st := style{regular, 7.5, colorSubtle, 0}
	return func(page, total int) string {
		right := fmt.Sprintf("Página %d de %d", page, total)
		return textOps(margin, pageH-30, st, st.fit(left, usableW-80)) +
			textOps(pageW-margin-st.width(right), pageH-30, st, right)
	}
}

func renderCover(b *builder, doc StatementDoc) {
	b.wordmark()
	workspace := style{regular, 9, colorMuted, 0}
	b.text(margin, topY+33, workspace, workspace.fit(doc.WorkspaceName, usableW-160))
	status := toneNeutral
	if doc.Draft {
		status = toneWarn
	}
	b.badge(pageW-margin, topY+2, status, doc.StatusLabel)

	const heroH, pad = 120.0, 22.5
	y := topY + 48
	b.gradientRound(margin, y, usableW, heroH, 18, colorDarkTop, colorDarkBase)
	soft := colorWhite.mix(colorDarkBase, 0.4)
	greeting := "¡Hola!"
	if first := strings.Fields(doc.RepName); len(first) > 0 {
		greeting = "¡Hola, " + first[0] + "!"
	}
	b.text(margin+pad, y+31, style{regular, 10.5, soft, 0}, greeting)
	b.text(margin+pad, y+47, style{regular, 10.5, colorWhite, 0}, "Tu liquidación de "+doc.PeriodLabel)
	b.money(margin+pad, y+96, style{medium, 39, colorWhite, -0.05}, colorWhite.mix(colorDarkBase, 0.6), doc.NetPayout, false)

	side := style{regular, 9, soft, 0}
	lines := []string{repLabel(doc.RepName, doc.RepCode), doc.IvaLabel}
	if doc.Currency != "" {
		lines[1] += " · " + doc.Currency
	}
	if doc.HasPrevious {
		lines = append(lines, doc.DeltaNet+" vs "+doc.PreviousLabel)
	}
	for i, line := range lines {
		b.textRight(margin+usableW-pad, y+96-float64(len(lines)-1-i)*13, side, side.fit(line, 190))
	}
	b.y = y + heroH + 10

	type stat struct{ label, value string }
	stats := []stat{{"Volumen vendido", doc.GrossVolume}}
	if doc.BaseVolume != "" && doc.BaseVolume != doc.GrossVolume {
		stats = append(stats, stat{"Base de cálculo", doc.BaseVolume})
	}
	stats = append(stats, stat{"Comisión", doc.Commission}, stat{"Ajustes", doc.Adjustments})
	const statH = 55.0
	cellW := usableW / float64(len(stats))
	b.strokeRound(margin, b.y, usableW, statH, 15, colorLine, 0.75)
	for i, s := range stats {
		x := margin + float64(i)*cellW
		if i > 0 {
			b.line(x, b.y, x, b.y+statH, colorLine, 0.75)
		}
		b.text(x+13.5, b.y+20, style{regular, 8.25, colorMuted, 0}, s.label)
		b.money(x+13.5, b.y+41, style{medium, 15, colorFg, -0.03}, colorSubtle, s.value, false)
	}
	b.y += statH + 10
	b.paragraph(doc.IvaNote, style{regular, 8.25, colorSubtle, 0}, usableW)
	b.y += 14
}

var shareColors = []rgb{colorFg, colorAccent, colorSubtle, colorLine}

func renderShares(b *builder, doc StatementDoc) {
	var total int64
	proportional := true
	for _, s := range doc.CategoryShares {
		total += s.Weight
		proportional = proportional && s.Weight >= 0
	}
	if len(doc.CategoryShares) == 0 {
		return
	}
	b.ensure(80)
	b.title("De dónde sale tu comisión", fmt.Sprintf("Por rubro, sobre %d ventas del período.", len(doc.DetailLines)))

	// A return can leave a rubro negative; then only the signed legend is honest.
	if proportional && total > 0 {
		const gap = 3.0
		free := usableW - gap*float64(len(doc.CategoryShares)-1)
		x := margin
		for i, s := range doc.CategoryShares {
			w := free * float64(s.Weight) / float64(total)
			if w > 0 {
				b.fillRound(x, b.y, w, 9, min(4.5, w/2), shareColors[i%len(shareColors)])
			}
			x += w + gap
		}
		b.y += 24
	} else {
		b.y += 8
	}

	name := style{regular, 8.6, colorMuted, 0}
	amount := style{medium, 8.6, colorFg, 0}
	x := margin
	for i, s := range doc.CategoryShares {
		label := name.fit(s.Name, usableW-14-moneyWidth(amount, s.Amount))
		w := 10 + name.width(label) + 4 + moneyWidth(amount, s.Amount)
		if x > margin && x+w > margin+usableW {
			x = margin
			b.y += 15
		}
		if b.y+8 > bottomY {
			b.newPage()
		}
		b.fillRound(x, b.y-6, 6, 6, 3, shareColors[i%len(shareColors)])
		b.text(x+10, b.y, name, label)
		b.money(x+10+name.width(label)+4, b.y, amount, colorSubtle, s.Amount, false)
		x += w + 14
	}
	b.y += 22
}

func renderBreakdown(b *builder, doc StatementDoc) {
	b.title("Desglose", "")
	cols := []col{{"Rubro", 0.28, false}, {"Método", 0.24, false}, {"Ventas", 0.12, true}, {"Base", 0.18, true}, {"Comisión", 0.18, true}}
	var rows []tableRow
	for _, g := range doc.Groups {
		rows = append(rows, tableRow{cells: []cell{
			{g.Category, cellText}, {g.Method, cellMuted}, {strconv.Itoa(g.Lines), cellText},
			{g.Base, cellMoney}, {g.Commission, cellMoneyStrong},
		}})
	}
	if len(rows) == 0 {
		rows = append(rows, tableRow{cells: []cell{{"Todavía no hay movimientos en este período.", cellMuted}}})
	}
	for _, adj := range doc.AdjustmentRows {
		rows = append(rows, tableRow{footer: true, cells: []cell{{adj.Reason, cellText}, {}, {}, {}, {adj.Amount, cellMoney}}})
	}
	rows = append(rows, tableRow{footer: true, cells: []cell{{"A pagar", cellText}, {}, {}, {}, {doc.NetPayout, cellMoney}}})
	b.table(cols, rows)
}

func renderEvolution(b *builder, doc StatementDoc) {
	if !doc.HasPrevious {
		return
	}
	b.title("Contra "+doc.PreviousLabel, "")
	cols := []col{{"", 0.34, false}, {doc.PreviousLabel, 0.24, true}, {"Este período", 0.24, true}, {"Variación", 0.18, true}}
	row := func(label, prev, curr, delta string) tableRow {
		return tableRow{cells: []cell{{label, cellText}, {prev, cellMoneyMuted}, {curr, cellMoney}, {delta, cellMuted}}}
	}
	b.table(cols, []tableRow{
		row("Volumen vendido", doc.PreviousGross, doc.GrossVolume, doc.DeltaGross),
		row("Comisión", doc.PreviousCommission, doc.Commission, doc.DeltaCommission),
		row("A pagar", doc.PreviousNet, doc.NetPayout, doc.DeltaNet),
	})
}

func renderDetail(b *builder, doc StatementDoc) {
	b.title("Detalle del período", "Cada venta con su base, tasa y comisión. El mismo detalle, al centavo, está en el CSV de auditoría.")
	var promos []string
	seen := map[string]bool{}
	for _, line := range doc.DetailLines {
		if line.Promo != "" && !seen[line.Promo] {
			seen[line.Promo] = true
			promos = append(promos, line.Promo)
		}
	}
	if len(promos) > 0 {
		b.text(margin, b.y+2, style{regular, 8.6, colorMuted, 0}, "* La tasa incluye una promo de "+strings.Join(promos, ", ")+".")
		b.y += 14
	}

	cols := []col{{"Fecha", 0.10, false}, {"Cliente", 0.24, false}, {"Rubro · método", 0.27, false}, {"Base", 0.17, true}, {"Tasa", 0.08, true}, {"Comisión", 0.14, true}}
	var rows []tableRow
	for _, line := range doc.DetailLines {
		kind := line.Category
		if line.Method != "" {
			kind += " · " + line.Method
		}
		rate := line.Rate
		if line.Promo != "" {
			rate += "*"
		}
		rows = append(rows, tableRow{cells: []cell{
			{line.Date, cellMuted}, {line.Client, cellText}, {kind, cellMuted},
			{line.Base, cellMoney}, {rate, cellMuted}, {line.Commission, cellMoneyStrong},
		}})
	}
	if len(rows) == 0 {
		rows = append(rows, tableRow{cells: []cell{{"Sin líneas en este período.", cellMuted}}})
	} else {
		count := fmt.Sprintf("%d ventas", len(rows))
		if len(rows) == 1 {
			count = "1 venta"
		}
		rows = append(rows, tableRow{footer: true, cells: []cell{{count, cellText}, {}, {}, {doc.BaseVolume, cellMoney}, {}, {doc.Commission, cellMoney}}})
	}
	b.table(cols, rows)
}

func renderVerification(b *builder, doc StatementDoc) {
	const h = 34.0
	b.ensure(h)
	b.fillRound(margin, b.y, usableW, h, 15, colorBase)
	st := style{regular, 8.6, colorMuted, 0}
	msg := "Verificación al centavo: comisión " + doc.Commission + " + ajustes " + doc.Adjustments + " = a pagar " + doc.NetPayout + "."
	b.text(margin+13.5, st.baseline(b.y, h), st, st.fit(msg, usableW-110))
	b.badge(margin+usableW-9, b.y+(h-16.5)/2, toneOK, "Verificado")
	b.y += h + 10
}

// RenderCompany builds the cross-rep Total Company deck. Sections are
// already grouped by IVA mode with per-mode subtotals; this renderer
// never produces a single mixed-mode grand total.
func RenderCompany(doc CompanyDoc) []byte {
	b := newBuilder()
	b.wordmark()
	b.textRight(pageW-margin, topY+14.5, style{regular, 9, colorMuted, 0}, doc.WorkspaceName)
	b.text(margin, topY+76, style{medium, 24, colorFg, -0.04}, "Total de la empresa")
	b.text(margin, topY+96, style{regular, 10.5, colorMuted, 0}, doc.PeriodLabel+" ("+doc.YearMonth+")")
	b.y = topY + 114
	b.paragraph("Resumen por vendedor según el tratamiento de IVA de su plan. Los subtotales solo suman vendedores del mismo modo: nunca se mezclan montos con IVA incluido y montos netos de IVA.",
		style{regular, 8.6, colorMuted, 0}, usableW)
	b.y += 14

	b.pageHeader = func(b *builder) {
		b.wordmark()
		b.textRight(pageW-margin, topY+14.5, style{regular, 9, colorMuted, 0}, "Total de la empresa · "+doc.PeriodLabel)
		b.y = topY + 44
	}

	if len(doc.Sections) == 0 {
		b.text(margin, b.y+8, style{regular, 9, colorMuted, 0}, "Todavía no hay liquidaciones calculadas en este período.")
	}
	cols := []col{{"Vendedor", 0.34, false}, {"Volumen bruto", 0.2, true}, {"Comisión", 0.16, true}, {"Ajustes", 0.14, true}, {"A pagar", 0.16, true}}
	for _, section := range doc.Sections {
		b.title(section.Label, section.Note)
		var rows []tableRow
		for _, r := range section.Rows {
			rows = append(rows, tableRow{cells: []cell{
				{repLabel(r.RepName, r.RepCode), cellText}, {r.Gross, cellMoney}, {r.Commission, cellMoney},
				{r.Adjustments, cellMoneyMuted}, {r.Net, cellMoneyStrong},
			}})
		}
		rows = append(rows, tableRow{footer: true, cells: []cell{
			{"Subtotal " + section.Label, cellText}, {section.Gross, cellMoney}, {section.Commission, cellMoney},
			{section.Adjustments, cellMoney}, {section.Net, cellMoney},
		}})
		b.table(cols, rows)
	}

	return b.assemble(footer(doc.WorkspaceName + " · Total de la empresa · " + doc.PeriodLabel))
}
