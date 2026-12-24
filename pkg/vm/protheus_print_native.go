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
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Impressão antiga (SetPrint, @ PSAY, Cabec, Roda, OurSpool, MS_FLUSH) e
// as impressoras gráficas (TMSPrinter, FWMsPrinter, TFont).

// legacyPrint: página corrente do @ PSAY como grade de linhas.
type legacyPrint struct {
	name, title string
	format      string
	out         repOut
	page        []string
	row, col    int
}

func (l *legacyPrint) put(row, col int, s string) {
	if row < 0 || col < 0 {
		return
	}
	for len(l.page) <= row {
		l.page = append(l.page, "")
	}
	r := []rune(l.page[row])
	for len(r) < col {
		r = append(r, ' ')
	}
	txt := []rune(s)
	for i, c := range txt {
		if col+i < len(r) {
			r[col+i] = c
		} else {
			r = append(r, c)
		}
	}
	l.page[row] = string(r)
	l.row, l.col = row, col+len(txt)
}

func (l *legacyPrint) endPage() {
	if len(l.page) == 0 {
		return
	}
	if !l.out.empty() {
		l.out.newPage()
	}
	for _, s := range l.page {
		l.out.add(repLine{text: s})
	}
	l.page = nil
}

var legacyWidth = map[string]int{"P": 80, "M": 132, "G": 220}

func (v *VM) legacy() *legacyPrint {
	if v.legacyPrn == nil {
		v.legacyPrn = &legacyPrint{name: "relatorio", format: "PDF"}
	}
	return v.legacyPrn
}

func (v *VM) legacyFlush() error {
	l := v.legacyPrn
	if l == nil {
		return nil
	}
	v.legacyPrn = nil
	l.endPage()
	if l.out.empty() {
		return nil
	}
	l.out.title = l.title
	_, err := v.writeReport(l.name, &l.out, l.format)
	return err
}

func (v *VM) registerLegacyPrintNatives(n map[string]nativeFn) {
	// SetPrint(cAlias, cPrograma, cPerg, @cTitulo, cDesc1, cDesc2, cDesc3,
	// lDic, aOrd, lCompres, cTamanho) -> cPrograma: tela de impressão;
	// cancelada, nLastKey fica 27.
	n["SETPRINT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		prog := strings.TrimSpace(getArgString(args, 1, ""))
		title := getArgString(args, 3, "")
		desc := strings.TrimSpace(strings.Join([]string{getArgString(args, 4, ""), getArgString(args, 5, ""), getArgString(args, 6, "")}, " "))
		format, ok, err := v.printSetup(title, desc, strings.TrimSpace(getArgString(args, 2, "")), "PDF")
		if err != nil {
			return advplrt.Nil, err
		}
		key := 0.0
		if !ok {
			key = 27
		}
		v.setCallerPrivate("NLASTKEY", advplrt.NewNumber(key))
		if a := arr(v.dynEnv["ARETURN"]); len(a) >= 5 {
			a[4] = advplrt.NewNumber(1) // em disco: o fonte chama OurSpool
		}
		v.legacyPrn = &legacyPrint{name: prog, title: title, format: format}
		return advplrt.NewString(prog), nil
	}
	n["SETDEFAULT"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["SET_DEVICE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["SET_PRINTER"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["SETPRC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		l := v.legacy()
		l.row, l.col = int(advplrt.ToFloat(getArg(args, 0))), int(advplrt.ToFloat(getArg(args, 1)))
		return advplrt.Nil, nil
	}
	n["PROW"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewNumber(float64(v.legacy().row)), nil
	}
	n["PCOL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewNumber(float64(v.legacy().col)), nil
	}
	// @ nLin, nCol PSAY xValor [PICTURE cPic]
	n["AT_PSAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.legacy().put(int(advplrt.ToFloat(getArg(args, 0))), int(advplrt.ToFloat(getArg(args, 1))),
			v.formatValue(getArg(args, 2), dialogClause(args, 3, "PICTURE")))
		return advplrt.Nil, nil
	}
	// Cabec(cTitulo, cCabec1, cCabec2, cPrograma, cTamanho, nTipo) -> nLinha:
	// abre página nova com o cabeçalho padrão e conta m_pag.
	n["CABEC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		l := v.legacy()
		l.endPage()
		w := legacyWidth[strings.ToUpper(strings.TrimSpace(getArgString(args, 4, "M")))]
		if w == 0 {
			w = 132
		}
		pag := advplrt.ToFloat(v.dynEnv["M_PAG"])
		if pag < 1 {
			pag = 1
		}
		titulo := strings.TrimSpace(getArgString(args, 0, ""))
		empresa := strings.TrimSpace(advplrt.ToString(v.dynEnv["CEMPANT"]))
		folha := fmt.Sprintf("Folha: %d", int(pag))
		emissao := "Emissão: " + time.Now().Format("02/01/2006")
		l.put(0, 0, strings.Repeat("*", w))
		l.put(1, 0, empresa)
		l.put(1, (w-len([]rune(titulo)))/2, titulo)
		l.put(1, w-len([]rune(folha)), folha)
		l.put(2, 0, strings.TrimSpace(getArgString(args, 3, "")))
		l.put(2, w-len([]rune(emissao)), emissao)
		l.put(3, 0, "Hora: "+time.Now().Format("15:04:05"))
		l.put(4, 0, strings.Repeat("*", w))
		l.put(5, 0, getArgString(args, 1, ""))
		l.put(6, 0, getArgString(args, 2, ""))
		l.put(7, 0, strings.Repeat("*", w))
		v.setCallerPrivate("M_PAG", advplrt.NewNumber(pag+1))
		return advplrt.NewNumber(8), nil
	}
	// Roda(nCntImpr, cRodaTxt, cTamanho): rodapé da página.
	n["RODA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		l := v.legacy()
		w := legacyWidth[strings.ToUpper(strings.TrimSpace(getArgString(args, 2, "M")))]
		if w == 0 {
			w = 132
		}
		r := len(l.page) + 1
		l.put(r, 0, strings.Repeat("*", w))
		if t := strings.TrimSpace(getArgString(args, 1, "")); t != "" {
			l.put(r+1, 0, fmt.Sprintf("%d %s", int(advplrt.ToFloat(getArg(args, 0))), t))
		}
		return advplrt.Nil, nil
	}
	n["EJECT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.legacy().endPage()
		return advplrt.Nil, nil
	}
	n["OURSPOOL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.legacyFlush()
	}
	n["MS_FLUSH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, v.legacyFlush()
	}
}

// ------------------------------------------------- impressoras gráficas

// Coordenadas da TMSPrinter/FWMsPrinter em pixels de 300 dpi (A4 retrato:
// 2480 x 3508), convertidas para pontos do PDF.
const prnDPI = 300.0

type prnFont struct {
	size float64
	bold bool
	mono bool
}

type printer struct {
	name, path string
	doc        pdfDoc
	cur        *pdfPage
	landscape  bool
	paper      int
}

func (p *printer) pageSize() (float64, float64) {
	sz, ok := pdfPaper[p.paper]
	if !ok {
		sz = pdfPaper[9]
	}
	if p.landscape {
		return sz[1], sz[0]
	}
	return sz[0], sz[1]
}

func (p *printer) page() *pdfPage {
	if p.cur == nil {
		w, h := p.pageSize()
		p.cur = p.doc.newPage(w, h)
	}
	return p.cur
}

func px(x advplrt.Value) float64 { return advplrt.ToFloat(x) * 72 / prnDPI }

func fontOf(x advplrt.Value) prnFont {
	if f, ok := nativeOf[*prnFont](x); ok {
		return *f
	}
	return prnFont{size: 10}
}

func (f prnFont) pdf() string {
	switch {
	case f.mono && f.bold:
		return pdfCourierBold
	case f.mono:
		return pdfCourier
	case f.bold:
		return pdfHelvBold
	}
	return pdfHelv
}

func (v *VM) registerPrinterNatives(n map[string]nativeFn) {
	// TFont():New(cNome, nLargura, nAltura, uPar4, lNegrito, ...)
	n["TFONT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := newTRObj("TFont", &prnFont{size: 10})
		fontProps(o, nil)
		return o, nil
	}
	// DEFINE FONT o NAME c SIZE w,h [BOLD] [ITALIC] [UNDERLINE] [OF dev]: o
	// comando do Protheus chama o New com o itálico na 9ª posição, que não
	// liga nada (medido: DEFINE FONT ... ITALIC deixa Italic .F.).
	n["FONT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		pares := v.l8Pares(args, 5)
		o := newTRObj("TFont", &prnFont{size: 10})
		nw := make([]advplrt.Value, 10)
		for i := range nw {
			nw[i] = advplrt.Nil
		}
		nw[0] = orNil(pares["NAME"])
		if sz, ok := pares["SIZE"].(*advplrt.ArrayValue); ok && len(sz.Elements) >= 2 {
			nw[1], nw[2] = sz.Elements[0], sz.Elements[1]
		} else if sz := pares["SIZE"]; sz != nil {
			nw[1] = sz
		}
		if hasKey(pares, "BOLD") {
			nw[4] = advplrt.True
		}
		if hasKey(pares, "ITALIC") {
			nw[8] = advplrt.True
		}
		if hasKey(pares, "UNDERLINE") {
			nw[9] = advplrt.True
		}
		if err := v.callFontMethod(o, "NEW", nw); err != nil {
			return advplrt.Nil, err
		}
		v.pop()
		return o, nil
	}
	newPrn := func(class string) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			o := newTRObj(class, &printer{paper: 9})
			o.SetProp("CPATHPDF", advplrt.NewString(""))
			return o, nil
		}
	}
	n["TMSPRINTER"] = newPrn("TMSPrinter")
	n["FWMSPRINTER"] = newPrn("FWMsPrinter")
}

// fontProps preenche os atributos medidos do TFont (ClassDataArr no
// Protheus: NAME, NWIDTH, NHEIGHT, BOLD, ITALIC, UNDERLINE) a partir dos
// argumentos do New: 1 nome, 2 largura, 3 altura, 5 negrito, 10 sublinhado,
// 11 itálico. Sem argumento: Arial, 0, -11 e lógicos .F.
func fontProps(o *advplrt.ObjectValue, args []advplrt.Value) {
	txt := func(i int, def string) advplrt.Value {
		if x := getArg(args, i); advplrt.IsString(x) {
			return x
		}
		return advplrt.NewString(def)
	}
	num := func(i int, def float64) advplrt.Value {
		if x := getArg(args, i); advplrt.IsNumber(x) {
			return x
		}
		return advplrt.NewNumber(def)
	}
	o.SetProp("NAME", txt(0, "Arial"))
	o.SetProp("NWIDTH", num(1, 0))
	o.SetProp("NHEIGHT", num(2, -11))
	o.SetProp("BOLD", advplrt.NewBool(optBool(args, 4, false)))
	o.SetProp("UNDERLINE", advplrt.NewBool(optBool(args, 9, false)))
	o.SetProp("ITALIC", advplrt.NewBool(optBool(args, 10, false)))
}

func (v *VM) callFontMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	f, _ := obj.Native.(*prnFont)
	if method == "NEW" && f != nil {
		nome := strings.ToUpper(getArgString(args, 0, ""))
		f.mono = strings.Contains(nome, "COURIER") || strings.Contains(nome, "MONO")
		if h := math.Abs(advplrt.ToFloat(getArg(args, 2))); h > 0 {
			f.size = h
		}
		f.bold = optBool(args, 4, false)
		fontProps(obj, args)
		v.push(obj)
		return nil
	}
	if method == "GETTEXTWIDTH" && f != nil { // GetTextWidth(cTexto): largura em pixels
		v.push(advplrt.NewNumber(textWidth(getArgString(args, 0, ""), f.size, f.pdf()) * prnDPI / 72))
		return nil
	}
	return v.semEfeito(obj, method, tFontSemEfeito)
}

func (v *VM) callPrinterMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	p, ok := obj.Native.(*printer)
	if !ok {
		return fmt.Errorf("%s: objeto sem estado interno", obj.ClassName)
	}
	var ret advplrt.Value = advplrt.Nil
	switch method {
	case "NEW":
		p.name = strings.TrimSpace(getArgString(args, 0, ""))
		if obj.ClassName == "FWMsPrinter" {
			if d := strings.TrimSpace(getArgString(args, 3, "")); d != "" {
				obj.SetProp("CPATHPDF", advplrt.NewString(d))
			}
		}
		ret = obj
	case "SETPORTRAIT":
		p.landscape = false
	case "SETLANDSCAPE":
		p.landscape = true
	case "SETPAPERSIZE":
		p.paper = int(advplrt.ToFloat(getArg(args, 0)))
	case "STARTPAGE":
		p.cur = nil
		p.page()
	case "ENDPAGE":
		p.cur = nil
	case "SAY", "SAYALIGN":
		f := fontOf(getArg(args, 3))
		txt := getArgString(args, 2, "")
		x, y := px(getArg(args, 1)), px(getArg(args, 0))
		if method == "SAYALIGN" {
			w := px(getArg(args, 4))
			switch int(advplrt.ToFloat(getArg(args, 7))) {
			case 1:
				x += w - textWidth(txt, f.size, f.pdf())
			case 2:
				x += (w - textWidth(txt, f.size, f.pdf())) / 2
			}
		}
		p.page().text(x, y+f.size, f.size, f.pdf(), txt)
	case "LINE":
		p.page().line(px(getArg(args, 1)), px(getArg(args, 0)), px(getArg(args, 3)), px(getArg(args, 2)))
	case "BOX":
		t, l, b, r := px(getArg(args, 0)), px(getArg(args, 1)), px(getArg(args, 2)), px(getArg(args, 3))
		p.page().rect(l, t, r-l, b-t, false)
	case "FILLRECT":
		a := arr(getArg(args, 0))
		t, l, b, r := px(at(a, 0)), px(at(a, 1)), px(at(a, 2)), px(at(a, 3))
		p.page().rect(l, t, r-l, b-t, true)
	case "SAYBITMAP":
		p.sayBitmap(args)
	case "CODE128", "CODE128B", "CODE128C", "INT25":
		if err := p.codigoBarras(method, args); err != nil {
			return advplrt.NewError(err.Error())
		}
	case "QRCODE":
		p.qrCode(args)
	case "NHORZRES", "NVERTRES":
		w, h := p.pageSize()
		if method == "NHORZRES" {
			ret = advplrt.NewNumber(math.Round(w * prnDPI / 72))
		} else {
			ret = advplrt.NewNumber(math.Round(h * prnDPI / 72))
		}
	case "NHORZSIZE", "NVERTSIZE": // tamanho da página em milímetros
		w, h := p.pageSize()
		if method == "NVERTSIZE" {
			w = h
		}
		ret = advplrt.NewNumber(math.Round(w * 25.4 / 72))
	case "NLOGPIXELX", "NLOGPIXELY":
		ret = advplrt.NewNumber(prnDPI)
	case "GETTEXTWIDTH":
		f := fontOf(getArg(args, 1))
		ret = advplrt.NewNumber(textWidth(getArgString(args, 0, ""), f.size, f.pdf()) * prnDPI / 72)
	case "ISPRINTERACTIVE", "SETUP":
		ret = advplrt.True
	case "PREVIEW", "PRINT":
		if len(p.doc.pages) == 0 {
			break
		}
		name := strings.Trim(fileNameRe.ReplaceAllString(p.name, "_"), "_.")
		if name == "" {
			name = "impressao"
		}
		if !strings.HasSuffix(strings.ToLower(name), ".pdf") {
			name += ".pdf"
		}
		dir := strings.TrimSpace(advplrt.ToString(obj.Props["CPATHPDF"]))
		var path string
		if dir == "" { // sem caminho do programa: diretório privado no spool
			var err error
			if path, err = spoolPath(name); err != nil {
				return err
			}
		} else {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			path = filepath.Join(dir, name)
		}
		if err := os.WriteFile(path, p.doc.bytes(), 0o644); err != nil {
			return fmt.Errorf("%s: %w", obj.ClassName, err)
		}
		p.doc, p.cur = pdfDoc{}, nil
		if err := v.deliverFile(path); err != nil {
			return err
		}
		ret = advplrt.True
	case "CANCELED": // sem tela de impressão não há cancelamento
		ret = advplrt.False
	case "GETTEXTHEIGHT":
		ret = advplrt.NewNumber(fontOf(getArg(args, 1)).size * prnDPI / 72)
	default:
		// SetResolution, SetMargin, QRCode (sem codificador), End/Destroy...
		return v.semEfeito(obj, method, printerSemEfeito)
	}
	v.push(ret)
	return nil
}
