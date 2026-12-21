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

func xlsCell(x advplrt.Value) string {
	switch val := x.(type) {
	case *advplrt.NumberValue:
		return `<Cell><Data ss:Type="Number">` + strconv.FormatFloat(val.Val, 'f', -1, 64) + `</Data></Cell>`
	case *advplrt.DateValue:
		if val.Val.IsZero() {
			return `<Cell><Data ss:Type="String"></Data></Cell>`
		}
		return `<Cell><Data ss:Type="String">` + val.Val.Format("02/01/2006") + `</Data></Cell>`
	case *advplrt.BoolValue:
		s := "Não"
		if val.Val {
			s = "Sim"
		}
		return `<Cell><Data ss:Type="String">` + s + `</Data></Cell>`
	}
	return `<Cell><Data ss:Type="String">` + xmlEsc(strings.TrimRight(advplrt.ToString(x), " ")) + `</Data></Cell>`
}

// xlsWrite grava as tabelas; tabelas da mesma planilha ficam em sequência,
// cada uma com título, cabeçalho e, se alguma coluna pede, linha de total.
func xlsWrite(path string, tabs []*xlsTable) error {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<?mso-application progid="Excel.Sheet"?>` + "\n" +
		`<Workbook xmlns="urn:schemas-microsoft-com:office:spreadsheet" xmlns:ss="urn:schemas-microsoft-com:office:spreadsheet">` + "\n" +
		`<Styles><Style ss:ID="h"><Font ss:Bold="1"/></Style></Styles>` + "\n")
	var order []string
	bySheet := map[string][]*xlsTable{}
	for _, t := range tabs {
		if bySheet[t.sheet] == nil {
			order = append(order, t.sheet)
		}
		bySheet[t.sheet] = append(bySheet[t.sheet], t)
	}
	for _, sh := range order {
		name := []rune(strings.NewReplacer("/", "-", "\\", "-", "?", "", "*", "", "[", "(", "]", ")", ":", "-").Replace(sh))
		if len(name) > 31 {
			name = name[:31]
		}
		b.WriteString(`<Worksheet ss:Name="` + xmlEsc(string(name)) + `"><Table>` + "\n")
		for _, t := range bySheet[sh] {
			if t.title != "" {
				b.WriteString(`<Row><Cell ss:StyleID="h"><Data ss:Type="String">` + xmlEsc(t.title) + `</Data></Cell></Row>` + "\n")
			}
			b.WriteString("<Row>")
			for _, c := range t.cols {
				b.WriteString(`<Cell ss:StyleID="h"><Data ss:Type="String">` + xmlEsc(c.title) + `</Data></Cell>`)
			}
			b.WriteString("</Row>\n")
			sums := make([]float64, len(t.cols))
			anyTotal := false
			for _, r := range t.rows {
				b.WriteString("<Row>")
				for i, c := range r {
					b.WriteString(xlsCell(c))
					if i < len(t.cols) && t.cols[i].total {
						sums[i] += advplrt.ToFloat(c)
						anyTotal = true
					}
				}
				b.WriteString("</Row>\n")
			}
			if anyTotal {
				b.WriteString("<Row>")
				for i, c := range t.cols {
					if c.total {
						b.WriteString(xlsCell(advplrt.NewNumber(sums[i])))
					} else {
						b.WriteString("<Cell/>")
					}
				}
				b.WriteString("</Row>\n")
			}
			b.WriteString("<Row/>\n")
		}
		b.WriteString("</Table></Worksheet>\n")
	}
	b.WriteString("</Workbook>\n")
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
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
		path := filepath.Join(spoolDir(), tmpName("XL")+".xml")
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
