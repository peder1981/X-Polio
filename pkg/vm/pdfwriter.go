// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vm

import (
	"bytes"
	"fmt"
	"strings"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
)

// PDF mínimo (texto, linha, retângulo) com as fontes padrão do PDF
// (Courier e Helvetica, WinAnsi): relatórios sem dependência nova.
// ponytail: sem imagem nem código de barras; acrescentar XObject quando
// SayBitmap/Code128 precisarem sair no PDF.

const (
	pdfCourier     = "F1"
	pdfCourierBold = "F2"
	pdfHelv        = "F3"
	pdfHelvBold    = "F4"
)

var pdfFonts = []string{"Courier", "Courier-Bold", "Helvetica", "Helvetica-Bold"}

// Tamanhos em pontos (1/72"): A4 e Carta.
var pdfPaper = map[int][2]float64{1: {612, 792}, 9: {595, 842}}

type pdfPage struct {
	w, h float64
	ops  bytes.Buffer
}

type pdfDoc struct{ pages []*pdfPage }

func (d *pdfDoc) newPage(w, h float64) *pdfPage {
	p := &pdfPage{w: w, h: h}
	d.pages = append(d.pages, p)
	return p
}

var pdfEnc = encoding.ReplaceUnsupported(charmap.Windows1252.NewEncoder())

func pdfString(s string) string {
	b, err := pdfEnc.Bytes([]byte(s))
	if err != nil {
		b = []byte(strings.ToValidUTF8(s, "?"))
	}
	var out bytes.Buffer
	out.WriteByte('(')
	for _, c := range b {
		switch c {
		case '(', ')', '\\':
			out.WriteByte('\\')
			out.WriteByte(c)
		case '\r', '\n':
			out.WriteByte(' ')
		default:
			out.WriteByte(c)
		}
	}
	out.WriteByte(')')
	return out.String()
}

// text escreve na posição (x, y) com y medido do topo da página.
func (p *pdfPage) text(x, y, size float64, font, s string) {
	fmt.Fprintf(&p.ops, "BT /%s %.2f Tf %.2f %.2f Td %s Tj ET\n", font, size, x, p.h-y, pdfString(s))
}

func (p *pdfPage) line(x1, y1, x2, y2 float64) {
	fmt.Fprintf(&p.ops, "%.2f %.2f m %.2f %.2f l S\n", x1, p.h-y1, x2, p.h-y2)
}

func (p *pdfPage) rect(x, y, w, h float64, fill bool) {
	op := "S"
	if fill {
		op = "f"
	}
	fmt.Fprintf(&p.ops, "%.2f %.2f %.2f %.2f re %s\n", x, p.h-y-h, w, h, op)
}

// textWidth: largura aproximada (Courier 0,6 em; Helvetica ~0,5 em).
func textWidth(s string, size float64, font string) float64 {
	k := 0.5
	if font == pdfCourier || font == pdfCourierBold {
		k = 0.6
	}
	return float64(len([]rune(s))) * size * k
}

func (d *pdfDoc) bytes() []byte {
	if len(d.pages) == 0 {
		d.newPage(595, 842)
	}
	var b bytes.Buffer
	var offs []int
	obj := func(body string) {
		offs = append(offs, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", len(offs), body)
	}
	b.WriteString("%PDF-1.4\n")
	nFonts := len(pdfFonts)
	pagesID := 2
	firstFont := 3
	firstPage := firstFont + nFonts
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	var kids []string
	for i := range d.pages {
		kids = append(kids, fmt.Sprintf("%d 0 R", firstPage+2*i))
	}
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(d.pages)))
	var fontRes []string
	for i, f := range pdfFonts {
		obj("<< /Type /Font /Subtype /Type1 /BaseFont /" + f + " /Encoding /WinAnsiEncoding >>")
		fontRes = append(fontRes, fmt.Sprintf("/F%d %d 0 R", i+1, firstFont+i))
	}
	for i, p := range d.pages {
		obj(fmt.Sprintf("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << %s >> >> /Contents %d 0 R >>",
			pagesID, p.w, p.h, strings.Join(fontRes, " "), firstPage+2*i+1))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", p.ops.Len(), p.ops.String()))
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, xref)
	return b.Bytes()
}
