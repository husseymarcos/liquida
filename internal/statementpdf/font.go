package statementpdf

import (
	"bytes"
	"compress/zlib"
	_ "embed"
	"encoding/binary"
	"fmt"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

// Geist, the app's typeface (SIL Open Font License, see assets/OFL.txt),
// embedded whole as a WinAnsi TrueType font so the PDF matches the product.

//go:embed assets/Geist-Regular.ttf
var geistRegularTTF []byte

//go:embed assets/Geist-Medium.ttf
var geistMediumTTF []byte

type font struct {
	name      string
	resource  string
	data      []byte
	widths    [256]float64 // advance per WinAnsi code, in 1/1000 em
	bbox      [4]int
	ascent    int
	descent   int
	capHeight int
}

var (
	regular = mustParseFont("Geist-Regular", "F1", geistRegularTTF)
	medium  = mustParseFont("Geist-Medium", "F2", geistMediumTTF)
)

func mustParseFont(name, resource string, data []byte) *font {
	f, err := parseFont(name, resource, data)
	if err != nil {
		panic(fmt.Sprintf("statementpdf: %s: %v", name, err))
	}
	return f
}

// parseFont reads just what a PDF simple font needs: metrics from head,
// hhea and OS/2, advances from hmtx and the Unicode cmap to map WinAnsi codes.
func parseFont(name, resource string, data []byte) (*font, error) {
	u16 := func(at int) int { return int(binary.BigEndian.Uint16(data[at:])) }
	i16 := func(at int) int { return int(int16(binary.BigEndian.Uint16(data[at:]))) }

	tables := map[string]int{}
	for i := 0; i < u16(4); i++ {
		rec := 12 + 16*i
		tables[string(data[rec:rec+4])] = int(binary.BigEndian.Uint32(data[rec+8:]))
	}
	for _, tag := range []string{"head", "hhea", "hmtx", "cmap"} {
		if _, ok := tables[tag]; !ok {
			return nil, fmt.Errorf("missing %s table", tag)
		}
	}

	head, hhea, hmtx := tables["head"], tables["hhea"], tables["hmtx"]
	scale := 1000.0 / float64(u16(head+18))
	em := func(v int) int { return int(float64(v) * scale) }

	f := &font{name: name, resource: resource, data: data}
	f.bbox = [4]int{em(i16(head + 36)), em(i16(head + 38)), em(i16(head + 40)), em(i16(head + 42))}
	f.ascent, f.descent = em(i16(hhea+4)), em(i16(hhea+6))
	f.capHeight = f.ascent
	if os2, ok := tables["OS/2"]; ok && u16(os2) >= 2 {
		f.capHeight = em(i16(os2 + 88))
	}

	glyph, err := unicodeGlyphs(data, tables["cmap"])
	if err != nil {
		return nil, err
	}
	metrics := u16(hhea + 34)
	advance := func(g int) int {
		if g >= metrics {
			g = metrics - 1
		}
		return u16(hmtx + 4*g)
	}
	for code := 32; code < 256; code++ {
		r := charmap.Windows1252.DecodeByte(byte(code))
		if g := glyph(r); g > 0 {
			f.widths[code] = float64(advance(g)) * scale
		}
	}
	return f, nil
}

// unicodeGlyphs returns a lookup over the font's Windows Unicode BMP cmap (format 4).
func unicodeGlyphs(data []byte, cmap int) (func(rune) int, error) {
	u16 := func(at int) int { return int(binary.BigEndian.Uint16(data[at:])) }
	sub := -1
	for i := 0; i < u16(cmap+2); i++ {
		rec := cmap + 4 + 8*i
		platform, encoding := u16(rec), u16(rec+2)
		offset := cmap + int(binary.BigEndian.Uint32(data[rec+4:]))
		if u16(offset) == 4 && (platform == 3 && encoding == 1 || platform == 0) {
			sub = offset
			break
		}
	}
	if sub < 0 {
		return nil, fmt.Errorf("no format 4 unicode cmap")
	}
	segX2 := u16(sub + 6)
	ends, starts := sub+14, sub+16+segX2
	deltas, ranges := starts+segX2, starts+2*segX2
	return func(r rune) int {
		c := int(r)
		for i := 0; i < segX2; i += 2 {
			if u16(ends+i) < c {
				continue
			}
			start := u16(starts + i)
			if start > c {
				return 0
			}
			delta := u16(deltas + i)
			ro := u16(ranges + i)
			if ro == 0 {
				return (c + delta) & 0xFFFF
			}
			g := u16(ranges + i + ro + 2*(c-start))
			if g == 0 {
				return 0
			}
			return (g + delta) & 0xFFFF
		}
		return 0
	}, nil
}

// encode maps text to WinAnsi bytes, the encoding the embedded fonts declare.
func encode(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		if r == '−' {
			r = '-'
		}
		if b, ok := charmap.Windows1252.EncodeRune(r); ok {
			out = append(out, b)
		} else {
			out = append(out, '?')
		}
	}
	return out
}

// width is the advance of s at size, with tracking in em added between glyphs.
func (f *font) width(s string, size, tracking float64) float64 {
	codes := encode(s)
	total := 0.0
	for _, c := range codes {
		total += f.widths[c] * size / 1000
	}
	if len(codes) > 1 {
		total += tracking * size * float64(len(codes)-1)
	}
	return total
}

func (f *font) objects(w *pdfWriter) {
	var packed bytes.Buffer
	zw := zlib.NewWriter(&packed)
	zw.Write(f.data)
	zw.Close()
	file := w.add(fmt.Sprintf("/Length1 %d /Filter /FlateDecode", len(f.data)), packed.Bytes())

	descriptor := w.add(fmt.Sprintf(
		"/Type /FontDescriptor /FontName /%s /Flags 32 /FontBBox [%d %d %d %d] /ItalicAngle 0 /Ascent %d /Descent %d /CapHeight %d /StemV 80 /FontFile2 %d 0 R",
		f.name, f.bbox[0], f.bbox[1], f.bbox[2], f.bbox[3], f.ascent, f.descent, f.capHeight, file), nil)

	widths := make([]string, 0, 224)
	for code := 32; code < 256; code++ {
		widths = append(widths, fmt.Sprintf("%d", int(f.widths[code]+0.5)))
	}
	w.set(w.fontIDs[f.resource], fmt.Sprintf(
		"/Type /Font /Subtype /TrueType /BaseFont /%s /FirstChar 32 /LastChar 255 /Widths [%s] /FontDescriptor %d 0 R /Encoding /WinAnsiEncoding",
		f.name, strings.Join(widths, " "), descriptor), nil)
}
