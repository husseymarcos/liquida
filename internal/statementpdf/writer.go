package statementpdf

import (
	"bytes"
	"compress/zlib"
	_ "embed"
	"fmt"
	"image/color"
	"image/png"
	"strings"
)

//go:embed assets/liquida-icon.png
var logoPNG []byte

// pdfWriter numbers objects and serialises them with a cross-reference table.
// Page content streams stay uncompressed so rendered totals remain greppable.
type pdfWriter struct {
	objs    []pdfObject
	fontIDs map[string]int
}

type pdfObject struct {
	dict   string
	stream []byte
}

func (w *pdfWriter) add(dict string, stream []byte) int {
	w.objs = append(w.objs, pdfObject{dict, stream})
	return len(w.objs)
}

func (w *pdfWriter) reserve() int { return w.add("", nil) }

func (w *pdfWriter) set(id int, dict string, stream []byte) {
	w.objs[id-1] = pdfObject{dict, stream}
}

func (w *pdfWriter) bytes(root int) []byte {
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, len(w.objs))
	for i, obj := range w.objs {
		offsets[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n", i+1)
		if obj.stream != nil {
			fmt.Fprintf(&out, "<< %s /Length %d >>\nstream\n", obj.dict, len(obj.stream))
			out.Write(obj.stream)
			out.WriteString("\nendstream")
		} else {
			fmt.Fprintf(&out, "<< %s >>", obj.dict)
		}
		out.WriteString("\nendobj\n")
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(w.objs)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root %d 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(w.objs)+1, root, xref)
	return out.Bytes()
}

func deflate(data []byte) []byte {
	var out bytes.Buffer
	zw := zlib.NewWriter(&out)
	zw.Write(data)
	zw.Close()
	return out.Bytes()
}

// logoObject embeds the app icon as an RGB image with an alpha soft mask.
func logoObject(w *pdfWriter) int {
	img, err := png.Decode(bytes.NewReader(logoPNG))
	if err != nil {
		panic("statementpdf: logo: " + err.Error())
	}
	bounds := img.Bounds()
	rgb := make([]byte, 0, bounds.Dx()*bounds.Dy()*3)
	alpha := make([]byte, 0, bounds.Dx()*bounds.Dy())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			rgb = append(rgb, c.R, c.G, c.B)
			alpha = append(alpha, c.A)
		}
	}
	size := fmt.Sprintf("/Width %d /Height %d /BitsPerComponent 8 /Filter /FlateDecode", bounds.Dx(), bounds.Dy())
	mask := w.add("/Type /XObject /Subtype /Image /ColorSpace /DeviceGray "+size, deflate(alpha))
	return w.add(fmt.Sprintf("/Type /XObject /Subtype /Image /ColorSpace /DeviceRGB %s /SMask %d 0 R", size, mask), deflate(rgb))
}

// assemble writes fonts, the logo, a shared resource dictionary and one
// page per content stream, stamping each page's footer.
func (b *builder) assemble(footer func(page, total int) string) []byte {
	w := &pdfWriter{fontIDs: map[string]int{}}
	catalog := w.reserve()
	pages := w.reserve()
	for _, f := range []*font{regular, medium} {
		w.fontIDs[f.resource] = w.reserve()
		f.objects(w)
	}
	logo := logoObject(w)

	var shadings strings.Builder
	for i, sh := range b.shadings {
		fmt.Fprintf(&shadings, "/Sh%d << /ShadingType 2 /ColorSpace /DeviceRGB /Coords [%s %s %s %s] /Function << /FunctionType 2 /Domain [0 1] /C0 [%s] /C1 [%s] /N 1 >> /Extend [true true] >> ",
			i, fnum(sh.x), fnum(sh.y0), fnum(sh.x), fnum(sh.y1), sh.c0.ops(), sh.c1.ops())
	}
	resources := w.add(fmt.Sprintf("/Font << /F1 %d 0 R /F2 %d 0 R >> /XObject << /Logo %d 0 R >> /Shading << %s>>",
		w.fontIDs["F1"], w.fontIDs["F2"], logo, shadings.String()), nil)

	kids := make([]string, len(b.pages))
	for i, page := range b.pages {
		content := w.add("", []byte(page.String()+footer(i+1, len(b.pages))))
		id := w.add(fmt.Sprintf("/Type /Page /Parent %d 0 R /MediaBox [0 0 %s %s] /Contents %d 0 R /Resources %d 0 R",
			pages, fnum(pageW), fnum(pageH), content, resources), nil)
		kids[i] = fmt.Sprintf("%d 0 R", id)
	}
	w.set(pages, fmt.Sprintf("/Type /Pages /Kids [%s] /Count %d", strings.Join(kids, " "), len(b.pages)), nil)
	w.set(catalog, fmt.Sprintf("/Type /Catalog /Pages %d 0 R", pages), nil)
	return w.bytes(catalog)
}
