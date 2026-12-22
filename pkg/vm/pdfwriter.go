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
	"compress/zlib"
	"crypto/sha256"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg" // registra o decodificador JPEG para SayBitmap
	_ "image/png"  // registra o decodificador PNG para SayBitmap
	"os"
	"strings"

	"github.com/jsummers/gobmp"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
)

// PDF mínimo (texto, linha, retângulo) com as fontes padrão do PDF
// (Courier e Helvetica, WinAnsi): relatórios sem dependência nova.
// Imagens (SayBitmap) entram como XObject RGB 8 bits com Flate; código de
// barras é desenhado como retângulos preenchidos (ver protheus_leva7_impr.go).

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

// pdfImage: imagem RGB 8 bits (dados já comprimidos com zlib).
type pdfImage struct {
	w, h int
	data []byte
}

type pdfDoc struct {
	pages  []*pdfPage
	images []pdfImage
	imgIdx map[[32]byte]int
}

// loadPdfImage decodifica PNG, JPEG ou BMP; alfa é composto sobre branco.
func loadPdfImage(path string) (pdfImage, error) {
	f, err := os.Open(path)
	if err != nil {
		return pdfImage{}, err
	}
	defer f.Close()
	var img image.Image
	hdr := make([]byte, 2)
	if _, err = f.ReadAt(hdr, 0); err == nil && string(hdr) == "BM" {
		img, err = gobmp.Decode(f)
	} else {
		img, _, err = image.Decode(f)
	}
	if err != nil {
		return pdfImage{}, err
	}
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 {
		return pdfImage{}, fmt.Errorf("imagem vazia")
	}
	rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Over)
	raw := make([]byte, 0, b.Dx()*b.Dy()*3)
	for i := 0; i < len(rgba.Pix); i += 4 {
		raw = append(raw, rgba.Pix[i], rgba.Pix[i+1], rgba.Pix[i+2])
	}
	var z bytes.Buffer
	zw := zlib.NewWriter(&z)
	zw.Write(raw)
	zw.Close()
	return pdfImage{w: b.Dx(), h: b.Dy(), data: z.Bytes()}, nil
}

// addImage registra a imagem (sem duplicar conteúdo igual) e devolve o índice.
func (d *pdfDoc) addImage(im pdfImage) int {
	k := sha256.Sum256(append([]byte(fmt.Sprintf("%dx%d:", im.w, im.h)), im.data...))
	if i, ok := d.imgIdx[k]; ok {
		return i
	}
	if d.imgIdx == nil {
		d.imgIdx = map[[32]byte]int{}
	}
	d.images = append(d.images, im)
	d.imgIdx[k] = len(d.images) - 1
	return len(d.images) - 1
}

// image desenha a imagem idx em (x, y) do topo, com w x h pontos.
func (p *pdfPage) image(idx int, x, y, w, h float64) {
	fmt.Fprintf(&p.ops, "q %.2f 0 0 %.2f %.2f %.2f cm /Im%d Do Q\n", w, h, x, p.h-y-h, idx+1)
}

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
	firstImg := firstPage + 2*len(d.pages)
	var xo string
	if len(d.images) > 0 {
		var xs []string
		for i := range d.images {
			xs = append(xs, fmt.Sprintf("/Im%d %d 0 R", i+1, firstImg+i))
		}
		xo = " /XObject << " + strings.Join(xs, " ") + " >>"
	}
	for i, p := range d.pages {
		obj(fmt.Sprintf("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << %s >>%s >> /Contents %d 0 R >>",
			pagesID, p.w, p.h, strings.Join(fontRes, " "), xo, firstPage+2*i+1))
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", p.ops.Len(), p.ops.String()))
	}
	for _, im := range d.images {
		obj(fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length %d >>\nstream\n%s\nendstream",
			im.w, im.h, len(im.data), im.data))
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(offs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offs)+1, xref)
	return b.Bytes()
}
