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
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Planilhas no formato XML Spreadsheet 2003 (abre no Excel e no LibreOffice,
// sem dependência nova) e a entrega do arquivo gerado ao usuário.

// FileDeliverer é a interface que recebe um arquivo gerado (a web manda o
// download ao navegador; o terminal mostra o caminho).
type FileDeliverer interface {
	DeliverFile(path string) error
}

// spoolDir: pasta dos arquivos gerados (ADVPP_SPOOL_DIR ou a temporária).
func spoolDir() string {
	if d := os.Getenv("ADVPP_SPOOL_DIR"); d != "" {
		return d
	}
	return os.TempDir()
}

// spoolPath: caminho para name num diretório novo e privado do spool (0700),
// para duas sessões não gravarem nem lerem o arquivo uma da outra.
func spoolPath(name string) (string, error) {
	dir, err := os.MkdirTemp(spoolDir(), "xpolio-")
	if err != nil {
		return "", fmt.Errorf("spool: %w", err)
	}
	return filepath.Join(dir, name), nil
}

// deliverFile entrega o arquivo: interface própria, programa padrão do SO
// com tela, ou só o caminho no console sem interface.
func (v *VM) deliverFile(path string) error {
	if d, ok := v.uiProvider.(FileDeliverer); ok {
		return d.DeliverFile(path)
	}
	if v.uiProvider == nil && v.mvcUI == nil { // sem interface (IsBlind)
		msg := "Arquivo gerado: " + path
		fmt.Fprintln(stdoutW, msg)
		v.writeOut(msg)
		v.output.WriteString(msg + "\n")
		return nil
	}
	a := openArgv(path)
	return exec.Command(a[0], a[1:]...).Start()
}

type xlsCol struct {
	title string
	total bool
}

type xlsTable struct {
	sheet, title string
	cols         []xlsCol
	rows         [][]advplrt.Value
}

func xmlEsc(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// xlsOut é uma célula já resolvida: número, texto (com ou sem negrito) ou vazia.
type xlsOut struct {
	num   *float64
	str   string
	bold  bool
	empty bool
}

func xlsValue(x advplrt.Value) xlsOut {
	switch val := x.(type) {
	case *advplrt.NumberValue:
		f := val.Val
		return xlsOut{num: &f}
	case *advplrt.DateValue:
		if val.Val.IsZero() {
			return xlsOut{}
		}
		return xlsOut{str: val.Val.Format("02/01/2006")}
	case *advplrt.BoolValue:
		if val.Val {
			return xlsOut{str: "Sim"}
		}
		return xlsOut{str: "Não"}
	}
	return xlsOut{str: strings.TrimRight(advplrt.ToString(x), " ")}
}

type xlsSheet struct {
	name string
	rows [][]xlsOut // linha nil = linha em branco
}

// xlsSheets organiza as tabelas: as da mesma planilha ficam em sequência,
// cada uma com título, cabeçalho e, se alguma coluna pede, linha de total.
func xlsSheets(tabs []*xlsTable) []xlsSheet {
	var order []string
	bySheet := map[string][]*xlsTable{}
	for _, t := range tabs {
		if bySheet[t.sheet] == nil {
			order = append(order, t.sheet)
		}
		bySheet[t.sheet] = append(bySheet[t.sheet], t)
	}
	var out []xlsSheet
	for _, sh := range order {
		name := []rune(strings.NewReplacer("/", "-", "\\", "-", "?", "", "*", "", "[", "(", "]", ")", ":", "-").Replace(sh))
		if len(name) > 31 {
			name = name[:31]
		}
		ws := xlsSheet{name: string(name)}
		for _, t := range bySheet[sh] {
			if t.title != "" {
				ws.rows = append(ws.rows, []xlsOut{{str: t.title, bold: true}})
			}
			var head []xlsOut
			for _, c := range t.cols {
				head = append(head, xlsOut{str: c.title, bold: true})
			}
			ws.rows = append(ws.rows, head)
			sums := make([]float64, len(t.cols))
			anyTotal := false
			for _, r := range t.rows {
				var row []xlsOut
				for i, c := range r {
					row = append(row, xlsValue(c))
					if i < len(t.cols) && t.cols[i].total {
						sums[i] += advplrt.ToFloat(c)
						anyTotal = true
					}
				}
				ws.rows = append(ws.rows, row)
			}
			if anyTotal {
				var row []xlsOut
				for i, c := range t.cols {
					if c.total {
						f := sums[i]
						row = append(row, xlsOut{num: &f})
					} else {
						row = append(row, xlsOut{empty: true})
					}
				}
				ws.rows = append(ws.rows, row)
			}
			ws.rows = append(ws.rows, nil)
		}
		out = append(out, ws)
	}
	return out
}

func numText(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// xlsWrite grava as tabelas: .xlsx em Office Open XML, os demais em XML
// Spreadsheet 2003 (abre no Excel e no LibreOffice).
func xlsWrite(path string, tabs []*xlsTable) error {
	sheets := xlsSheets(tabs)
	var data []byte
	if strings.EqualFold(filepath.Ext(path), ".xlsx") {
		var err error
		if data, err = xlsxBytes(sheets); err != nil {
			return err
		}
	} else {
		data = []byte(xml2003(sheets))
	}
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o644)
}

func xml2003(sheets []xlsSheet) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<?mso-application progid="Excel.Sheet"?>` + "\n" +
		`<Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet">` + "\n" +
		`<Styles><Style ss:ID="h"><Font ss:Bold="1"/></Style></Styles>` + "\n")
	for _, ws := range sheets {
		b.WriteString(`<Worksheet ss:Name="` + xmlEsc(ws.name) + `"><Table>` + "\n")
		for _, r := range ws.rows {
			if r == nil {
				b.WriteString("<Row/>\n")
				continue
			}
			b.WriteString("<Row>")
			for _, c := range r {
				switch {
				case c.empty:
					b.WriteString("<Cell/>")
				case c.num != nil:
					b.WriteString(`<Cell><Data ss:Type="Number">` + numText(*c.num) + `</Data></Cell>`)
				case c.bold:
					b.WriteString(`<Cell ss:StyleID="h"><Data ss:Type="String">` + xmlEsc(c.str) + `</Data></Cell>`)
				default:
					b.WriteString(`<Cell><Data ss:Type="String">` + xmlEsc(c.str) + `</Data></Cell>`)
				}
			}
			b.WriteString("</Row>\n")
		}
		b.WriteString("</Table></Worksheet>\n")
	}
	b.WriteString("</Workbook>\n")
	return b.String()
}

// xlsxBytes: pacote Office Open XML mínimo (texto inline, estilo negrito).
func xlsxBytes(sheets []xlsSheet) ([]byte, error) {
	if len(sheets) == 0 {
		sheets = []xlsSheet{{name: "Planilha1"}}
	}
	const hdr = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"
	files := [][2]string{}
	var ct, wbSheets, rels strings.Builder
	for i, ws := range sheets {
		n := strconv.Itoa(i + 1)
		ct.WriteString(`<Override PartName="/xl/worksheets/sheet` + n + `.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`)
		wbSheets.WriteString(`<sheet name="` + xmlEsc(ws.name) + `" sheetId="` + n + `" r:id="rId` + n + `"/>`)
		rels.WriteString(`<Relationship Id="rId` + n + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet` + n + `.xml"/>`)
		var sb strings.Builder
		sb.WriteString(hdr + `<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
		for ri, r := range ws.rows {
			if r == nil {
				continue
			}
			rn := strconv.Itoa(ri + 1)
			sb.WriteString(`<row r="` + rn + `">`)
			for ci, c := range r {
				ref := xlsxCol(ci) + rn
				switch {
				case c.empty:
				case c.num != nil:
					sb.WriteString(`<c r="` + ref + `"><v>` + numText(*c.num) + `</v></c>`)
				default:
					st := ""
					if c.bold {
						st = ` s="1"`
					}
					sb.WriteString(`<c r="` + ref + `" t="inlineStr"` + st + `><is><t xml:space="preserve">` + xmlEsc(c.str) + `</t></is></c>`)
				}
			}
			sb.WriteString(`</row>`)
		}
		sb.WriteString(`</sheetData></worksheet>`)
		files = append(files, [2]string{"xl/worksheets/sheet" + n + ".xml", sb.String()})
	}
	n := strconv.Itoa(len(sheets) + 1)
	rels.WriteString(`<Relationship Id="rId` + n + `" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`)
	files = append(files,
		[2]string{"[Content_Types].xml", hdr + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` + ct.String() + `</Types>`},
		[2]string{"_rels/.rels", hdr + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		[2]string{"xl/workbook.xml", hdr + `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>` + wbSheets.String() + `</sheets></workbook>`},
		[2]string{"xl/_rels/workbook.xml.rels", hdr + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rels.String() + `</Relationships>`},
		[2]string{"xl/styles.xml", hdr + `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders><cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs><cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs></styleSheet>`},
	)
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := z.Create(f[0])
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f[1])); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// xlsxCol: índice 0 -> "A", 26 -> "AA".
func xlsxCol(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

// headerTitles: aHeader do GetDados ({titulo, campo, ...}) ou lista simples.
func headerTitles(h advplrt.Value) []xlsCol {
	var cols []xlsCol
	for _, e := range arr(h) {
		if a := arr(e); a != nil {
			cols = append(cols, xlsCol{title: strings.TrimSpace(advplrt.ToString(at(a, 0)))})
		} else {
			cols = append(cols, xlsCol{title: strings.TrimSpace(advplrt.ToString(e))})
		}
	}
	return cols
}

// dlgExportTables monta as tabelas do aExport do DlgToExcel.
func dlgExportTables(aExport advplrt.Value) ([]*xlsTable, error) {
	var tabs []*xlsTable
	for i, it := range arr(aExport) {
		a := arr(it)
		if len(a) < 4 {
			return nil, fmt.Errorf("DlgToExcel: item %d deve ser {cTipo, cTitulo, aCabec, aDados}", i+1)
		}
		tipo := strings.ToUpper(strings.TrimSpace(advplrt.ToString(a[0])))
		t := &xlsTable{sheet: strings.TrimSpace(advplrt.ToString(a[1])), cols: headerTitles(a[2])}
		if t.sheet == "" {
			t.sheet = fmt.Sprintf("Planilha%d", i+1)
		}
		switch tipo {
		case "CABECALHO":
			t.rows = [][]advplrt.Value{arr(a[3])}
		case "GETDADOS", "ARRAY":
			for _, r := range arr(a[3]) {
				row := arr(r)
				if tipo == "GETDADOS" && len(row) > len(t.cols) {
					if advplrt.ToBool(row[len(row)-1]) {
						continue // linha apagada
					}
					row = row[:len(t.cols)]
				}
				t.rows = append(t.rows, row)
			}
		default:
			return nil, fmt.Errorf("DlgToExcel: tipo %q (use CABECALHO, GETDADOS ou ARRAY)", tipo)
		}
		tabs = append(tabs, t)
	}
	return tabs, nil
}

type fwExcel struct {
	tabs   []*xlsTable
	sheets []string
	active bool
}

func (x *fwExcel) table(sheet, title string) *xlsTable {
	for _, t := range x.tabs {
		if strings.EqualFold(t.sheet, sheet) && strings.EqualFold(t.title, title) {
			return t
		}
	}
	return nil
}

func (v *VM) registerExcelNatives(n map[string]nativeFn) {
	n["DLGTOEXCEL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		tabs, err := dlgExportTables(getArg(args, 0))
		if err != nil {
			return advplrt.Nil, err
		}
		path, err := spoolPath(tmpName("XL") + ".xml")
		if err != nil {
			return advplrt.Nil, err
		}
		if err := xlsWrite(path, tabs); err != nil {
			return advplrt.Nil, fmt.Errorf("DlgToExcel: %w", err)
		}
		return advplrt.Nil, v.deliverFile(path)
	}
	newExcel := func(args []advplrt.Value) (advplrt.Value, error) {
		obj := advplrt.NewObject("FWMsExcel", nil)
		obj.Native = &fwExcel{}
		return obj, nil
	}
	n["FWMSEXCEL"] = newExcel
	n["FWMSEXCELEX"] = newExcel
	n["FWMSEXCELXLSX"] = newExcel
	// ApOleClient("MsExcel"): há programa que abre a planilha (o do SO).
	n["APOLECLIENT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.True, nil
	}
	n["MSEXCEL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		obj := advplrt.NewObject("MsExcel", nil)
		wb := advplrt.NewObject("MsExcelWorkBooks", nil)
		obj.SetProp("WORKBOOKS", wb)
		return obj, nil
	}
}

func (v *VM) callFWExcelMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	x, ok := obj.Native.(*fwExcel)
	if !ok {
		return fmt.Errorf("FWMsExcel: objeto sem estado interno")
	}
	ret := advplrt.Value(advplrt.Nil)
	s := func(i int) string { return strings.TrimSpace(getArgString(args, i, "")) }
	switch method {
	case "NEW":
		ret = obj
	case "ADDWORKSHEET":
		x.sheets = append(x.sheets, s(0))
	case "ADDTABLE":
		x.tabs = append(x.tabs, &xlsTable{sheet: s(0), title: s(1)})
	case "ADDCOLUMN":
		t := x.table(s(0), s(1))
		if t == nil {
			return fmt.Errorf("FWMsExcel:AddColumn: tabela %q/%q não criada (AddTable)", s(0), s(1))
		}
		t.cols = append(t.cols, xlsCol{title: s(2), total: advplrt.ToBool(getArg(args, 5))})
	case "ADDROW":
		t := x.table(s(0), s(1))
		if t == nil {
			return fmt.Errorf("FWMsExcel:AddRow: tabela %q/%q não criada (AddTable)", s(0), s(1))
		}
		t.rows = append(t.rows, append([]advplrt.Value(nil), arr(getArg(args, 2))...))
	case "ACTIVATE":
		x.active = true
	case "DEACTIVATE", "DESTROY":
		x.tabs, x.sheets, x.active = nil, nil, false
	case "GETXMLFILE":
		path := s(0)
		if path == "" {
			return fmt.Errorf("FWMsExcel:GetXMLFile: informe o arquivo")
		}
		tabs := x.tabs
		for _, sh := range x.sheets { // planilha sem tabela também aparece
			found := false
			for _, t := range tabs {
				found = found || strings.EqualFold(t.sheet, sh)
			}
			if !found {
				tabs = append(tabs, &xlsTable{sheet: sh})
			}
		}
		if err := xlsWrite(path, tabs); err != nil {
			return fmt.Errorf("FWMsExcel:GetXMLFile: %w", err)
		}
		ret = advplrt.True
	default:
		// Set*: estilo (fonte, cor, negrito) — o XML sai com o estilo padrão.
		if !strings.HasPrefix(method, "SET") {
			return fmt.Errorf("FWMsExcel: método %s não suportado", method)
		}
	}
	v.push(ret)
	return nil
}

func (v *VM) callMsExcelMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	switch method {
	case "NEW":
		v.push(obj)
		return nil
	case "OPEN": // WorkBooks:Open(cArquivo)
		path := getArgString(args, 0, "")
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("MsExcel:WorkBooks:Open: %w", err)
		}
		v.push(advplrt.Nil)
		return v.deliverFile(path)
	case "SETVISIBLE", "DESTROY", "QUIT", "CLOSE":
		v.push(advplrt.Nil)
		return nil
	}
	return fmt.Errorf("MsExcel: método %s não suportado", method)
}
