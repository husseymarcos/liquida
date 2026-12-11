package statementpdf

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	pageW   = 595.28
	pageH   = 841.89
	margin  = 42.0
	usableW = pageW - 2*margin
	topY    = 36.0
	bottomY = pageH - 64.0
)

type rgb struct{ r, g, b float64 }

func hex(v uint32) rgb {
	return rgb{float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255}
}

// mix blends toward o by t (0 keeps c, 1 is o).
func (c rgb) mix(o rgb, t float64) rgb {
	return rgb{c.r + (o.r-c.r)*t, c.g + (o.g-c.g)*t, c.b + (o.b-c.b)*t}
}

func (c rgb) ops() string { return fnum(c.r) + " " + fnum(c.g) + " " + fnum(c.b) }

// The app's design-system tokens (resources/css/system.css).
var (
	colorFg       = hex(0x09090b)
	colorMuted    = hex(0x71717a)
	colorSubtle   = hex(0xa1a1aa)
	colorLine     = hex(0xe4e4e7)
	colorBase     = hex(0xf4f4f5)
	colorAccent   = hex(0x5bdcf0)
	colorWhite    = hex(0xffffff)
	colorBlack    = hex(0x000000)
	colorDarkTop  = hex(0x2b2b30)
	colorDarkBase = hex(0x18181b)
)

type tone struct{ gem, text rgb }

var (
	toneOK      = tone{hex(0x22b07d), colorWhite}
	toneNeutral = tone{hex(0xa1a1aa), colorWhite}
	toneWarn    = tone{hex(0xf2b33d), hex(0x5a3a00)}
)

type style struct {
	font  *font
	size  float64
	color rgb
	track float64 // em
}

func (st style) width(s string) float64 { return st.font.width(s, st.size, st.track) }

func (st style) with(c rgb) style { st.color = c; return st }

// fit shortens s with an ellipsis until it fits maxW.
func (st style) fit(s string, maxW float64) string {
	if st.width(s) <= maxW {
		return s
	}
	runes := []rune(s)
	for len(runes) > 1 && st.width(string(runes)+"…") > maxW {
		runes = runes[:len(runes)-1]
	}
	return strings.TrimSpace(string(runes)) + "…"
}

func (st style) wrap(s string, maxW float64) []string {
	var lines []string
	current := ""
	for _, word := range strings.Fields(s) {
		next := word
		if current != "" {
			next = current + " " + word
		}
		if current != "" && st.width(next) > maxW {
			lines = append(lines, current)
			next = word
		}
		current = next
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

// baseline centres a line of st in a box starting at top with height h.
func (st style) baseline(top, h float64) float64 {
	return top + h/2 + float64(st.font.capHeight)*st.size/1000/2
}

type shading struct {
	x, y0, y1 float64
	c0, c1    rgb
}

type builder struct {
	pages      []strings.Builder
	capture    *strings.Builder
	y          float64
	shadings   []shading
	pageHeader func(*builder)
}

func newBuilder() *builder {
	b := &builder{}
	b.newPage()
	return b
}

func (b *builder) newPage() {
	b.pages = append(b.pages, strings.Builder{})
	b.y = topY
	if b.pageHeader != nil {
		b.pageHeader(b)
	}
}

func (b *builder) ensure(height float64) {
	if b.y+height > bottomY {
		b.newPage()
	}
}

func (b *builder) ops(format string, args ...any) {
	out := &b.pages[len(b.pages)-1]
	if b.capture != nil {
		out = b.capture
	}
	fmt.Fprintf(out, format, args...)
}

func fnum(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

func pdfY(y float64) float64 { return pageH - y }

func textOps(x, y float64, st style, s string) string {
	return fmt.Sprintf("BT /%s %s Tf %s rg %s Tc 1 0 0 1 %s %s Tm (%s) Tj ET\n",
		st.font.resource, fnum(st.size), st.color.ops(), fnum(st.track*st.size), fnum(x), fnum(pdfY(y)), escapePDF(s))
}

func (b *builder) text(x, y float64, st style, s string) { b.ops("%s", textOps(x, y, st, s)) }

func (b *builder) textRight(xRight, y float64, st style, s string) {
	b.text(xRight-st.width(s), y, st, s)
}

func splitCents(s string) (whole, cents string) {
	if i := strings.LastIndex(s, ","); i >= 0 && len(s)-i == 3 {
		return s[:i], s[i:]
	}
	return s, ""
}

func moneyWidth(st style, s string) float64 {
	whole, cents := splitCents(s)
	if cents == "" {
		return st.width(s)
	}
	return st.width(whole) + st.track*st.size + st.width(cents)
}

// money draws an amount with its cents dimmed, like the app's Money
// component. The whole amount is kept as the span's ActualText, so the
// PDF still reads, copies and searches as "$ 1.176.000,00".
func (b *builder) money(x, y float64, st style, dim rgb, s string, right bool) {
	if right {
		x -= moneyWidth(st, s)
	}
	whole, cents := splitCents(s)
	if cents == "" {
		b.text(x, y, st, s)
		return
	}
	b.ops("/Span << /ActualText (%s) >> BDC\n", escapePDF(s))
	b.text(x, y, st, whole)
	b.text(x+st.width(whole)+st.track*st.size, y, st.with(dim), cents)
	b.ops("EMC\n")
}

func roundPath(x, y, w, h, r float64) string {
	k := 0.5523 * r
	l, rt, t, bt := x, x+w, pdfY(y), pdfY(y+h)
	p := func(v ...float64) string {
		parts := make([]string, len(v))
		for i, n := range v {
			parts[i] = fnum(n)
		}
		return strings.Join(parts, " ")
	}
	return p(l+r, t) + " m " +
		p(rt-r, t) + " l " + p(rt-r+k, t, rt, t-r+k, rt, t-r) + " c " +
		p(rt, bt+r) + " l " + p(rt, bt+r-k, rt-r+k, bt, rt-r, bt) + " c " +
		p(l+r, bt) + " l " + p(l+r-k, bt, l, bt+r-k, l, bt+r) + " c " +
		p(l, t-r) + " l " + p(l, t-r+k, l+r-k, t, l+r, t) + " c h"
}

func (b *builder) fillRound(x, y, w, h, r float64, c rgb) {
	b.ops("%s rg %s f\n", c.ops(), roundPath(x, y, w, h, r))
}

func (b *builder) strokeRound(x, y, w, h, r float64, c rgb, lw float64) {
	b.ops("%s RG %s w %s S\n", c.ops(), fnum(lw), roundPath(x, y, w, h, r))
}

// gradientRound fills a rounded box with a vertical gradient, top to bottom.
func (b *builder) gradientRound(x, y, w, h, r float64, top, bottom rgb) {
	b.shadings = append(b.shadings, shading{x: x, y0: pdfY(y), y1: pdfY(y + h), c0: top, c1: bottom})
	b.ops("q %s W n /Sh%d sh Q\n", roundPath(x, y, w, h, r), len(b.shadings)-1)
}

func (b *builder) fillRect(x, y, w, h float64, c rgb) {
	b.ops("%s rg %s %s %s %s re f\n", c.ops(), fnum(x), fnum(pdfY(y+h)), fnum(w), fnum(h))
}

func (b *builder) line(x1, y1, x2, y2 float64, c rgb, lw float64) {
	b.ops("%s RG %s w %s %s m %s %s l S\n", c.ops(), fnum(lw), fnum(x1), fnum(pdfY(y1)), fnum(x2), fnum(pdfY(y2)))
}

func (b *builder) logo(x, y, size float64) {
	b.ops("q %s 0 0 %s %s %s cm /Logo Do Q\n", fnum(size), fnum(size), fnum(x), fnum(pdfY(y+size)))
}

// wordmark draws the app icon and "liquida." at the page's top-left.
func (b *builder) wordmark() {
	b.logo(margin, topY, 19.5)
	b.text(margin+25, topY+14.5, style{medium, 12.75, colorFg, -0.04}, "liquida.")
}

// badge draws the design system's glossy status pill ending at xRight.
func (b *builder) badge(xRight, y float64, t tone, label string) {
	const h, pad, icon, gap = 16.5, 6.75, 9.0, 3.5
	st := style{medium, 8.6, t.text, 0}
	w := pad + icon + gap + st.width(label) + pad
	x := xRight - w
	b.gradientRound(x, y, w, h, h/2, t.gem.mix(colorWhite, 0.3), t.gem.mix(colorBlack, 0.12))
	b.strokeRound(x, y, w, h, h/2, t.gem.mix(colorBlack, 0.28), 0.75)

	ix, iy, u := x+pad, y+(h-icon)/2, icon/16
	pt := func(px, py float64) string { return fnum(ix+px*u) + " " + fnum(pdfY(iy+py*u)) }
	if t == toneOK {
		b.ops("%s RG 1.3 w 1 J 1 j %s m %s l %s l S\n", t.text.ops(), pt(4.5, 8.3), pt(6.8, 10.5), pt(11.5, 5.5))
	} else {
		const k = 5.5 * 0.5523
		b.ops("%s RG 1.2 w [1.2 1.1] 0 d %s m %s %s %s c %s %s %s c %s %s %s c %s %s %s c S [] 0 d\n", t.text.ops(),
			pt(13.5, 8), pt(13.5, 8+k), pt(8+k, 13.5), pt(8, 13.5), pt(8-k, 13.5), pt(2.5, 8+k), pt(2.5, 8),
			pt(2.5, 8-k), pt(8-k, 2.5), pt(8, 2.5), pt(8+k, 2.5), pt(13.5, 8-k), pt(13.5, 8))
	}
	b.text(ix+icon+gap, st.baseline(y, h), st, label)
}

// title opens a section: a heading and an optional muted line under it.
func (b *builder) title(heading, sub string) {
	need := 22.0
	if sub != "" {
		need = 36
	}
	b.ensure(need + 60)
	b.text(margin, b.y+12, style{medium, 11.25, colorFg, -0.02}, heading)
	if sub != "" {
		b.text(margin, b.y+26, style{regular, 8.6, colorMuted, 0}, sub)
	}
	b.y += need
}

func (b *builder) paragraph(s string, st style, width float64) {
	for _, line := range st.wrap(s, width) {
		b.ensure(13)
		b.text(margin, b.y+st.size, st, line)
		b.y += st.size + 4
	}
}

type col struct {
	label string
	frac  float64
	right bool
}

type cellKind int

const (
	cellText cellKind = iota
	cellMuted
	cellStrong
	cellMoney
	cellMoneyMuted
	cellMoneyStrong
)

type cell struct {
	text string
	kind cellKind
}

type tableRow struct {
	cells  []cell
	footer bool
}

// table draws rows inside a rounded, hairline card like the app's tables.
// A table that runs past the page closes its card and continues on the next.
func (b *builder) table(cols []col, rows []tableRow) {
	const rowH, headH, pad, radius = 25.5, 24.0, 12.0, 15.0
	inner := usableW - 2*pad
	xs, widths := make([]float64, len(cols)), make([]float64, len(cols))
	x := margin + pad
	for i, c := range cols {
		xs[i], widths[i] = x, c.frac*inner
		x += widths[i]
	}
	head := style{regular, 7.9, colorMuted, 0}
	body := style{regular, 8.6, colorFg, 0}

	var top float64
	start := func() {
		b.ensure(headH + rowH)
		top = b.y
		b.capture = &strings.Builder{}
		for i, c := range cols {
			if c.right {
				b.textRight(xs[i]+widths[i], head.baseline(top, headH), head, c.label)
			} else {
				b.text(xs[i], head.baseline(top, headH), head, c.label)
			}
		}
		b.y += headH
	}
	finish := func() {
		content := b.capture.String()
		b.capture = nil
		b.ops("q %s W n\n%sQ\n", roundPath(margin, top, usableW, b.y-top, radius), content)
		b.strokeRound(margin, top, usableW, b.y-top, radius, colorLine, 0.75)
	}

	start()
	for _, row := range rows {
		if b.y+rowH > bottomY {
			finish()
			b.newPage()
			start()
		}
		if row.footer {
			b.fillRect(margin, b.y, usableW, rowH, colorBase.mix(colorWhite, 0.4))
		}
		b.line(margin, b.y, margin+usableW, b.y, colorLine, 0.75)
		baseline := body.baseline(b.y, rowH)
		for i, c := range row.cells {
			if c.text == "" || i >= len(cols) {
				continue
			}
			st := body
			switch c.kind {
			case cellMuted, cellMoneyMuted:
				st = st.with(colorMuted)
			case cellStrong, cellMoneyStrong:
				st.font = medium
			}
			if row.footer {
				st.font = medium
			}
			// A left-aligned cell may run on into the empty cells after it.
			maxW := widths[i]
			for j := i + 1; !cols[i].right && j < len(cols) && (j >= len(row.cells) || row.cells[j].text == ""); j++ {
				maxW += widths[j]
			}
			if i < len(cols)-1 {
				maxW -= 8
			}
			switch c.kind {
			case cellMoney, cellMoneyMuted, cellMoneyStrong:
				dim := colorSubtle
				if c.kind == cellMoneyMuted {
					dim = colorSubtle.mix(colorWhite, 0.3)
				}
				if cols[i].right {
					b.money(xs[i]+widths[i], baseline, st, dim, c.text, true)
				} else {
					b.money(xs[i], baseline, st, dim, c.text, false)
				}
			default:
				s := st.fit(c.text, maxW)
				if cols[i].right {
					b.textRight(xs[i]+widths[i], baseline, st, s)
				} else {
					b.text(xs[i], baseline, st, s)
				}
			}
		}
		b.y += rowH
	}
	finish()
	b.y += 16
}

// escapePDF encodes text as a WinAnsi PDF literal string, escaping
// delimiters and writing every non-ASCII byte as an octal escape.
func escapePDF(s string) string {
	var out strings.Builder
	for _, c := range encode(s) {
		switch {
		case c == '(' || c == ')' || c == '\\':
			out.WriteByte('\\')
			out.WriteByte(c)
		case c >= 32 && c < 127:
			out.WriteByte(c)
		default:
			fmt.Fprintf(&out, `\%03o`, c)
		}
	}
	return out.String()
}
