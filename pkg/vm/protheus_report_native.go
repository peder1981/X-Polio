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
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Relatórios: TReport (TRSection, TRCell, TRFunction, TRBreak) e a
// impressão antiga (SetPrint, @ PSAY, Cabec, OurSpool, MS_FLUSH).

func (v *VM) callNat(name string, args ...advplrt.Value) (advplrt.Value, error) {
	f, ok := v.natives[name]
	if !ok {
		return advplrt.Nil, fmt.Errorf("função %s indisponível", name)
	}
	return f.Fn(args)
}

// printSetup é a tela de impressão: formato de saída e parâmetros
// (Pergunte). Sem interface carrega os parâmetros e segue no formato padrão.
func (v *VM) printSetup(title, desc, perg, format string) (string, bool, error) {
	ui, ok := v.uiProvider.(DialogUI)
	if !ok {
		if perg != "" {
			if _, err := v.callNat("PERGUNTE", advplrt.NewString(perg), advplrt.False); err != nil {
				return "", false, err
			}
		}
		return format, true, nil
	}
	idx := 1
	for i, f := range repFormats {
		if f == format {
			idx = i + 1
		}
	}
	for {
		spec := dialogSpec{Title: title, Rows: [][]*dlgControl{}, Buttons: []*dlgControl{}}
		if strings.TrimSpace(desc) != "" {
			spec.Rows = append(spec.Rows, []*dlgControl{{Kind: "say", Text: desc}})
		}
		spec.Rows = append(spec.Rows, []*dlgControl{{Kind: "say", Text: "Formato"},
			{Kind: "combo", Name: "FORMATO", Value: strconv.Itoa(idx), Options: repFormats}})
		botoes := []string{"Imprimir"}
		if perg != "" {
			botoes = append(botoes, "Parâmetros")
		}
		botoes = append(botoes, "Cancelar")
		for i, b := range botoes {
			spec.Buttons = append(spec.Buttons, &dlgControl{Kind: "button", Text: b, Index: i})
		}
		data, _ := json.Marshal(spec)
		var act dialogAction
		if err := json.Unmarshal(ui.Dialog(data), &act); err != nil || act.Action != "button" || act.Index < 0 || act.Index >= len(botoes) {
			return "", false, nil
		}
		if n, err := strconv.Atoi(act.Data["FORMATO"]); err == nil && n >= 1 && n <= len(repFormats) {
			idx = n
		}
		switch botoes[act.Index] {
		case "Imprimir":
			if perg != "" {
				if _, err := v.callNat("PERGUNTE", advplrt.NewString(perg), advplrt.False); err != nil {
					return "", false, err
				}
			}
			return repFormats[idx-1], true, nil
		case "Parâmetros":
			if _, err := v.callNat("PERGUNTE", advplrt.NewString(perg), advplrt.True); err != nil {
				return "", false, err
			}
		default:
			return "", false, nil
		}
	}
}

// formatValue: valor com picture (Transform) ou no formato padrão do tipo.
func (v *VM) formatValue(x advplrt.Value, pic string) string {
	if strings.TrimSpace(pic) != "" {
		if r, err := v.callNat("TRANSFORM", x, advplrt.NewString(pic)); err == nil {
			return advplrt.ToString(r)
		}
	}
	switch val := x.(type) {
	case *advplrt.NumberValue:
		return strconv.FormatFloat(val.Val, 'f', -1, 64)
	case *advplrt.DateValue:
		if val.Val.IsZero() {
			return ""
		}
		return val.Val.Format("02/01/2006")
	case *advplrt.BoolValue:
		if val.Val {
			return ".T."
		}
		return ".F."
	case *advplrt.NilValue:
		return ""
	}
	return strings.TrimRight(advplrt.ToString(x), " ")
}

func fit(s string, w int, right bool) string {
	r := []rune(s)
	if len(r) > w {
		return string(r[:w])
	}
	pad := strings.Repeat(" ", w-len(r))
	if right {
		return pad + s
	}
	return s + pad
}

// ---------------------------------------------------------------- TReport

type trAcc struct {
	sum, max, min float64
	n             int
}

func (a *trAcc) add(x float64) {
	if a.n == 0 || x > a.max {
		a.max = x
	}
	if a.n == 0 || x < a.min {
		a.min = x
	}
	a.sum += x
	a.n++
}

func (a *trAcc) result(fn string) float64 {
	switch fn {
	case "COUNT":
		return float64(a.n)
	case "MAX":
		return a.max
	case "MIN":
		return a.min
	case "AVERAGE":
		if a.n == 0 {
			return 0
		}
		return a.sum / float64(a.n)
	}
	return a.sum
}

type trReport struct {
	obj                     *advplrt.ObjectValue
	name, title, perg, desc string
	bParam, bAction         advplrt.Value
	sections                []*trSection // de primeiro nível
	out                     repOut
	cancel, landscape       bool
	format                  string
	l8d                     trReportL8d // leva 8d: SetTotalInLine, SetColSpace...
}

type trSection struct {
	obj               *advplrt.ObjectValue
	rep               *trReport
	parent            *trSection
	children          []*trSection
	title, alias      string
	tables            []string
	cells             []*trCell
	funcs             []*trFunc
	breaks            []*trBreak
	headerOn, printed bool
	totalText         string
	posicoes          []*advplrt.ObjectValue // TRPosition da seção, na ordem de criação
	l8d               trSectionL8d           // leva 8d: SetPageBreak, SetHeaderPage...
}

type trCell struct {
	obj                        *advplrt.ObjectValue
	sec                        *trSection
	name, alias, title, pic    string
	align                      string
	size                       int
	block, value, fieldBlock   advplrt.Value
	hasValue, hidden, headerOn bool
	numeric                    bool      // último valor numérico: alinha à direita
	l8d                        trCellL8d // leva 8d: SetHeaderAlign, SetCanPrint...
}

func (c *trCell) right() bool { return c.align == "RIGHT" || (c.align == "" && c.numeric) }

type trFunc struct {
	obj                 *advplrt.ObjectValue
	cell                *trCell
	name, fn, title     string
	pic                 string
	brk                 *trBreak
	formula             advplrt.Value
	endSection, endRep  bool
	secAcc, brkAcc, rep trAcc
	l8d                 trFuncL8d // leva 8d: PageValue, GetLastValue...
}

type trBreak struct {
	obj     *advplrt.ObjectValue
	sec     *trSection
	cell    *trCell
	cond    advplrt.Value
	title   string
	last    string
	started bool
	l8d     trBreakL8d // leva 8d: OnBreak, SetPageBreak...
}

func newTRObj(class string, state any) *advplrt.ObjectValue {
	o := advplrt.NewObject(class, nil)
	o.Native = state
	return o
}

func (v *VM) registerReportNatives(n map[string]nativeFn) {
	n["TREPORT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r := &trReport{format: "PDF"}
		r.obj = newTRObj("TReport", r)
		page := advplrt.NewObject("TRPage", nil)
		page.SetProp("NPAPERSIZE", advplrt.NewNumber(9))
		r.obj.SetProp("OPAGE", page)
		r.obj.SetProp("NDEVICE", advplrt.NewNumber(6))
		r.obj.SetProp("NFONTBODY", advplrt.NewNumber(8))
		r.obj.SetProp("CFONTBODY", advplrt.NewString("Courier New"))
		r.obj.SetProp("LBOLD", advplrt.False)
		r.obj.SetProp("LPARAMPAGE", advplrt.False)
		r.obj.SetProp("LEDIT", advplrt.False)
		r.obj.SetProp("LDISABLEORIENTATION", advplrt.False)
		return r.obj, nil
	}
	n["TRSECTION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := &trSection{headerOn: true}
		s.obj = newTRObj("TRSection", s)
		return s.obj, nil
	}
	n["TRCELL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c := &trCell{headerOn: true}
		c.obj = newTRObj("TRCell", c)
		return c.obj, nil
	}
	n["TRFUNCTION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f := &trFunc{endSection: true, endRep: true}
		f.obj = newTRObj("TRFunction", f)
		return f.obj, nil
	}
	n["TRBREAK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		b := &trBreak{}
		b.obj = newTRObj("TRBreak", b)
		return b.obj, nil
	}
	v.registerLegacyPrintNatives(n)
	v.registerPrinterNatives(n)
}

func nativeOf[T any](x advplrt.Value) (T, bool) {
	var zero T
	o, ok := x.(*advplrt.ObjectValue)
	if !ok {
		return zero, false
	}
	t, ok := o.Native.(T)
	return t, ok
}

func (v *VM) callTRMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	var ret advplrt.Value = advplrt.Nil
	var err error
	switch st := obj.Native.(type) {
	case *trReport:
		ret, err = v.trReportMethod(st, method, args)
	case *trSection:
		ret, err = v.trSectionMethod(st, method, args)
	case *trCell:
		ret, err = v.trCellMethod(st, method, args)
	case *trFunc:
		ret, err = v.trFuncMethod(st, method, args)
	case *trBreak:
		if method == "NEW" {
			st.sec, _ = nativeOf[*trSection](getArg(args, 0))
			if st.sec == nil {
				return fmt.Errorf("TRBreak:New: o primeiro parâmetro deve ser uma TRSection")
			}
			switch u := getArg(args, 1).(type) {
			case *advplrt.ObjectValue:
				st.cell, _ = u.Native.(*trCell)
			case *advplrt.CodeBlockValue:
				st.cond = u
			case *advplrt.StringValue:
				if strings.TrimSpace(u.Val) != "" {
					st.cond, err = v.evalMacroString("{|| " + u.Val + " }")
				}
			}
			st.title = advplrt.ToString(getArg(args, 2))
			l8dTRBreakNew(st, args)
			st.sec.breaks = append(st.sec.breaks, st)
			ret = obj
		} else if method == "SETTITLE" {
			st.title = advplrt.ToString(getArg(args, 0))
		} else {
			ret, err = v.l8dTRBreak(st, method, args)
		}
	default:
		if method == "NEW" {
			ret = obj
		} else {
			ret, err = l8dTRSemEstado(obj, method, args)
		}
	}
	if err != nil {
		return err
	}
	v.push(ret)
	return nil
}

func (v *VM) trReportMethod(r *trReport, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		r.name = strings.TrimSpace(getArgString(args, 0, ""))
		r.title = getArgString(args, 1, "")
		switch p := getArg(args, 2).(type) {
		case *advplrt.StringValue:
			r.perg = strings.TrimSpace(p.Val)
		case *advplrt.CodeBlockValue:
			r.bParam = p
		}
		r.bAction = getArg(args, 3)
		r.desc = getArgString(args, 4, "")
		r.obj.SetProp("UPARAM", getArg(args, 2))
		return r.obj, nil
	case "PRINTDIALOG", "PRINT":
		return advplrt.Nil, v.trRun(r, method == "PRINTDIALOG")
	case "SECTION":
		return sectionAt(r.sections, getArg(args, 0))
	case "SETTITLE":
		r.title = getArgString(args, 0, "")
	case "TITLE":
		return advplrt.NewString(r.title), nil
	case "SETLANDSCAPE", "SETLANDSCAPED":
		r.landscape = true
	case "SETPORTRAIT":
		r.landscape = false
	case "SETDEVICE":
		r.obj.SetProp("NDEVICE", getArg(args, 0))
	case "CANCEL":
		return advplrt.NewBool(r.cancel), nil
	case "PRINTTEXT", "SAY":
		txt := getArgString(args, 0, "")
		col := 0.0
		if method == "SAY" {
			txt, col = getArgString(args, 2, ""), advplrt.ToFloat(getArg(args, 1))
		} else {
			col = advplrt.ToFloat(getArg(args, 2))
		}
		r.out.add(repLine{text: strings.Repeat(" ", int(col/20)) + txt})
	case "SKIPLINE", "INCROW":
		k := int(advplrt.ToFloat(getArg(args, 0)))
		if k < 1 {
			k = 1
		}
		for i := 0; i < k; i++ {
			r.out.add(repLine{})
		}
	case "THINLINE", "FATLINE":
		r.out.add(repLine{rule: true})
	case "ENDPAGE", "STARTPAGE":
		if method == "ENDPAGE" {
			r.out.newPage()
		}
	case "ROW":
		n := 0
		if len(r.out.pages) > 0 {
			n = len(r.out.pages[len(r.out.pages)-1])
		}
		return advplrt.NewNumber(float64(n * 50)), nil
	case "COL":
		return advplrt.NewNumber(0), nil
	case "PAGE":
		return advplrt.NewNumber(float64(len(r.out.pages))), nil
	case "GETORIENTATION":
		if r.landscape {
			return advplrt.NewNumber(2), nil
		}
		return advplrt.NewNumber(1), nil
	default:
		// SetTotalInLine, GetFunction...; aparência sem efeito ou erro de
		// método inexistente — ver protheus_leva8d_report.go.
		return v.l8dTReport(r, method, args)
	}
	return advplrt.Nil, nil
}

func sectionAt(list []*trSection, x advplrt.Value) (advplrt.Value, error) {
	if s, ok := x.(*advplrt.StringValue); ok {
		for _, sec := range list {
			if strings.EqualFold(strings.TrimSpace(sec.title), strings.TrimSpace(s.Val)) {
				return sec.obj, nil
			}
		}
		return advplrt.Nil, fmt.Errorf("TReport: seção %q não existe", s.Val)
	}
	i := int(advplrt.ToFloat(x))
	if i < 1 || i > len(list) {
		return advplrt.Nil, fmt.Errorf("TReport: seção %d não existe", i)
	}
	return list[i-1].obj, nil
}

// trRun executa o relatório: tela de impressão, bloco de impressão, totais
// e gravação no formato escolhido.
func (v *VM) trRun(r *trReport, dialog bool) error {
	format := deviceFormat(int(advplrt.ToFloat(r.obj.Props["NDEVICE"])))
	if dialog {
		var ok bool
		var err error
		if format, ok, err = v.printSetup(r.title, r.desc, r.perg, format); err != nil || !ok {
			r.cancel = !ok
			return err
		}
		if isBlock(r.bParam) {
			if _, err := v.callBlockSync(r.bParam, r.obj); err != nil {
				return err
			}
		}
	}
	r.out = repOut{title: r.title, landscape: r.landscape}
	r.out.add(repLine{text: r.title})
	r.out.add(repLine{text: "Emissão: " + time.Now().Format("02/01/2006 15:04")})
	r.out.add(repLine{rule: true})
	if isBlock(r.bAction) {
		if _, err := v.callBlockSync(r.bAction, r.obj); err != nil {
			return err
		}
	} else {
		for _, s := range r.sections {
			if err := v.trPrintSection(s); err != nil {
				return err
			}
		}
	}
	for _, s := range allSections(r.sections) {
		if s.printed {
			if err := v.trFinish(s); err != nil {
				return err
			}
		}
	}
	v.trTotals(r)
	r.out.landscape = r.landscape
	_, err := v.writeReport(r.name, &r.out, format)
	return err
}

func allSections(list []*trSection) []*trSection {
	var out []*trSection
	for _, s := range list {
		out = append(out, s)
		out = append(out, allSections(s.children)...)
	}
	return out
}

// trTotals: totais gerais (TRFunction com lEndReport).
func (v *VM) trTotals(r *trReport) {
	for _, s := range allSections(r.sections) {
		var fs []*trFunc
		for _, f := range s.funcs {
			if f.endRep && f.rep.n > 0 {
				fs = append(fs, f)
			}
		}
		if len(fs) > 0 {
			r.out.add(repLine{text: "Total geral " + strings.TrimSpace(s.title)})
			v.trTotalLine(s, fs, func(f *trFunc) *trAcc { return &f.rep })
		}
	}
}

func (c *trCell) width() int {
	w := c.size
	if n, ok := c.obj.Props["NSIZE"].(*advplrt.NumberValue); ok && int(n.Val) > 0 {
		w = int(n.Val)
	}
	for _, l := range strings.Split(strings.ReplaceAll(c.title, "\r", ""), "\n") {
		if len([]rune(l)) > w {
			w = len([]rune(l))
		}
	}
	if w < 1 {
		w = 10
	}
	return w
}

func (s *trSection) visible() []*trCell {
	var out []*trCell
	for _, c := range s.cells {
		if !c.hidden {
			out = append(out, c)
		}
	}
	return out
}

func (s *trSection) header() {
	cells := s.visible()
	lines := 1
	parts := make([][]string, len(cells))
	for i, c := range cells {
		parts[i] = strings.Split(strings.ReplaceAll(c.title, "\r", ""), "\n")
		if len(parts[i]) > lines {
			lines = len(parts[i])
		}
	}
	if t := strings.TrimSpace(s.title); t != "" && len(s.rep.sections) > 1 {
		s.rep.out.add(repLine{text: t})
	}
	for l := 0; l < lines; l++ {
		var row []string
		var cellVals []advplrt.Value
		for i, c := range cells {
			t := ""
			if c.headerOn && l < len(parts[i]) {
				t = strings.TrimSpace(parts[i][l])
			}
			row = append(row, c.fitHeader(t))
			cellVals = append(cellVals, advplrt.NewString(t))
		}
		s.rep.out.add(repLine{text: strings.Join(row, s.sep()), cells: cellVals})
	}
	s.rep.out.add(repLine{rule: true})
	s.l8d.headerPg = len(s.rep.out.pages)
}

func (v *VM) cellValue(c *trCell) (advplrt.Value, error) {
	if isBlock(c.block) {
		return v.callBlockSync(c.block)
	}
	if c.hasValue {
		return c.value, nil
	}
	alias := c.alias
	if alias == "" {
		alias = c.sec.alias
	}
	if alias == "" && len(c.sec.tables) > 0 {
		alias = c.sec.tables[0]
	}
	if alias == "" || !identRe.MatchString(c.name) {
		return advplrt.Nil, nil
	}
	if c.fieldBlock == nil {
		b, err := v.evalMacroString("{|| " + alias + "->" + c.name + " }")
		if err != nil {
			return advplrt.Nil, err
		}
		c.fieldBlock = b
	}
	return v.callBlockSync(c.fieldBlock)
}

func (v *VM) trPrintLine(s *trSection) error {
	// TRPosition da seção posiciona as tabelas antes de ler as células
	if err := v.l6ImprApplyPositions(s); err != nil {
		return err
	}
	if ok, err := v.l8dLinhaImprime(s); err != nil || !ok {
		return err
	}
	vals := make([]advplrt.Value, len(s.cells))
	for i, c := range s.cells {
		x, err := v.cellValue(c)
		if err != nil {
			return fmt.Errorf("TRCell %s: %w", c.name, err)
		}
		vals[i] = x
		_, c.numeric = x.(*advplrt.NumberValue)
	}
	if err := v.trCheckBreaks(s, vals); err != nil {
		return err
	}
	if !s.printed {
		s.printed = true
		if s.headerOn && !s.l8d.lineStyle {
			s.header()
		}
	} else if s.l8d.headerPage && s.headerOn && !s.l8d.lineStyle && s.l8d.headerPg != len(s.rep.out.pages) {
		s.header() // SetHeaderPage: cabeçalho da seção em cada página
	}
	if err := v.l8dImprimeCelulas(s, vals); err != nil {
		return err
	}
	for _, f := range s.funcs {
		x := 0.0
		for i, c := range s.cells {
			if c == f.cell {
				x = advplrt.ToFloat(vals[i])
			}
		}
		f.secAcc.add(x)
		f.brkAcc.add(x)
		f.rep.add(x)
		f.l8d.pageAdd(x, len(s.rep.out.pages))
	}
	return nil
}

func (v *VM) breakKey(b *trBreak, s *trSection, vals []advplrt.Value) (string, error) {
	if b.cell != nil {
		for i, c := range s.cells {
			if c == b.cell {
				return advplrt.ToString(vals[i]), nil
			}
		}
	}
	if isBlock(b.cond) {
		r, err := v.callBlockSync(b.cond)
		return advplrt.ToString(r), err
	}
	return "", nil
}

func (v *VM) trCheckBreaks(s *trSection, vals []advplrt.Value) error {
	for _, b := range s.breaks {
		k, err := v.breakKey(b, s, vals)
		if err != nil {
			return err
		}
		if b.started && k != b.last {
			if err := v.l8dOnBreak(b, k); err != nil {
				return err
			}
			v.trBreakTotal(s, b)
			if err := v.l8dDepoisDaQuebra(s, b); err != nil {
				return err
			}
		}
		b.last, b.started = k, true
		b.l8d.lastVal = v.l8dValorQuebra(b, s, vals)
	}
	return nil
}

func (v *VM) trBreakTotal(s *trSection, b *trBreak) {
	var fs []*trFunc
	for _, f := range s.funcs {
		if f.brk == b {
			fs = append(fs, f)
		}
	}
	if len(fs) > 0 {
		t := strings.TrimSpace(b.l8d.totalText)
		if t == "" {
			t = strings.TrimSpace(b.title)
		}
		if t == "" {
			t = "Total " + b.last
		}
		s.rep.out.add(repLine{text: t})
		s.l8d.brk = b
		v.trTotalLine(s, fs, func(f *trFunc) *trAcc { return &f.brkAcc })
		s.l8d.brk = nil
	}
	for _, f := range fs {
		f.l8d.last, f.l8d.hasLast = f.brkAcc.result(f.fn), true
		f.brkAcc = trAcc{}
	}
}

func (v *VM) trTotalLine(s *trSection, fs []*trFunc, acc func(*trFunc) *trAcc) {
	if !s.totalInLine() {
		v.l8dTotalEmColuna(s, fs, acc)
		return
	}
	var row []string
	var cellVals []advplrt.Value
	for _, c := range s.visible() {
		txt := ""
		var val advplrt.Value = advplrt.NewString("")
		for _, f := range fs {
			if f.cell == c {
				var x advplrt.Value = advplrt.NewNumber(acc(f).result(f.fn))
				if f.fn == "ONPRINT" && isBlock(f.formula) {
					if r, err := v.callBlockSync(f.formula); err == nil {
						x = r
					}
				}
				pic := f.pic
				if pic == "" {
					pic = c.pic
				}
				txt, val = v.formatValue(x, pic), x
			}
		}
		row = append(row, fit(txt, c.width(), true))
		cellVals = append(cellVals, val)
	}
	s.rep.out.add(repLine{text: strings.Join(row, s.sep()), cells: cellVals})
}

// trFinish fecha a seção: totais das quebras abertas e da seção.
func (v *VM) trFinish(s *trSection) error {
	if !s.printed {
		return nil
	}
	for _, b := range s.breaks {
		if b.started {
			v.trBreakTotal(s, b)
			b.started = false
		}
	}
	var fs []*trFunc
	for _, f := range s.funcs {
		if f.endSection && f.secAcc.n > 0 {
			fs = append(fs, f)
		}
	}
	if len(fs) > 0 {
		t := strings.TrimSpace(s.totalText)
		if t == "" {
			t = "Total " + strings.TrimSpace(s.title)
		}
		s.rep.out.add(repLine{text: t})
		v.trTotalLine(s, fs, func(f *trFunc) *trAcc { return &f.secAcc })
	}
	for _, f := range s.funcs {
		if f.secAcc.n > 0 {
			f.l8d.last, f.l8d.hasLast = f.secAcc.result(f.fn), true
		}
		f.secAcc = trAcc{}
	}
	s.printed = false
	s.rep.out.add(repLine{})
	if s.l8d.pageBreak {
		s.rep.out.newPage() // SetPageBreak: salta página ao fim da seção
	}
	return nil
}

// trPrintSection: Print() da seção — percorre a área da seção (query do
// BEGIN REPORT QUERY ou primeira tabela) do início ao fim.
func (v *VM) trPrintSection(s *trSection) error {
	if s.l8d.parentQuery && s.parent != nil {
		return v.l8dPrintFilha(s)
	}
	alias := s.alias
	if alias == "" && len(s.tables) > 0 {
		alias = s.tables[0]
	}
	if alias == "" {
		return fmt.Errorf("TRSection %q: Print sem tabela nem query", s.title)
	}
	if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(alias)); err != nil {
		return err
	}
	if _, err := v.callNat("DBGOTOP"); err != nil {
		return err
	}
	for v.dbEngine != nil && !v.dbEngine.EOF() && !s.rep.cancel {
		if err := v.trPrintLine(s); err != nil {
			return err
		}
		consumiu, err := v.l8dFilhas(s, alias) // SetParentQuery/SetParentFilter
		if err != nil {
			return err
		}
		if consumiu {
			continue
		}
		if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(alias)); err != nil {
			return err
		}
		if _, err := v.callNat("DBSKIP"); err != nil {
			return err
		}
	}
	return v.trFinish(s)
}

func (v *VM) trSectionMethod(s *trSection, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		switch p := getArg(args, 0).(type) {
		case *advplrt.ObjectValue:
			if r, ok := p.Native.(*trReport); ok {
				s.rep = r
				r.sections = append(r.sections, s)
			} else if ps, ok := p.Native.(*trSection); ok {
				s.rep, s.parent = ps.rep, ps
				ps.children = append(ps.children, s)
			}
		}
		if s.rep == nil {
			return nil, fmt.Errorf("TRSection:New: o primeiro parâmetro deve ser o TReport ou outra TRSection")
		}
		s.title = getArgString(args, 1, "")
		switch t := getArg(args, 2).(type) {
		case *advplrt.StringValue:
			s.tables = []string{strings.TrimSpace(t.Val)}
		default:
			for _, x := range strs(t) {
				s.tables = append(s.tables, strings.TrimSpace(x))
			}
		}
		s.obj.SetProp("OREPORT", s.rep.obj)
		return s.obj, nil
	case "INIT":
		s.printed = false
	case "PRINTLINE":
		return advplrt.Nil, v.trPrintLine(s)
	case "FINISH":
		return advplrt.Nil, v.trFinish(s)
	case "PRINT":
		return advplrt.Nil, v.trPrintSection(s)
	case "CELL":
		if sx, ok := getArg(args, 0).(*advplrt.StringValue); ok {
			for _, c := range s.cells {
				if strings.EqualFold(c.name, strings.TrimSpace(sx.Val)) {
					return c.obj, nil
				}
			}
			return advplrt.Nil, fmt.Errorf("TRSection %q: célula %q não existe", s.title, sx.Val)
		}
		i := int(advplrt.ToFloat(getArg(args, 0)))
		if i < 1 || i > len(s.cells) {
			return advplrt.Nil, fmt.Errorf("TRSection %q: célula %d não existe", s.title, i)
		}
		return s.cells[i-1].obj, nil
	case "SECTION":
		return sectionAt(s.children, getArg(args, 0))
	case "BEGINQUERY":
	case "ENDQUERY":
		s.alias = v.currentAlias
	case "SETHEADERSECTION", "SHOWHEADER", "HIDEHEADER":
		s.headerOn = method == "SHOWHEADER" || (method == "SETHEADERSECTION" && optBool(args, 0, true))
	case "SETTOTALTEXT":
		s.totalText = advplrt.ToString(getArg(args, 0))
	case "GETFUNCTION":
		nome := strings.TrimSpace(getArgString(args, 0, ""))
		for _, f := range s.funcs {
			if strings.EqualFold(f.name, nome) {
				return f.obj, nil
			}
		}
		return advplrt.Nil, fmt.Errorf("TRSection %q: função %q não existe", s.title, nome)
	case "GETORDER":
		return advplrt.NewNumber(1), nil
	case "OREPORT":
		return s.rep.obj, nil
	default:
		return v.l8dTRSection(s, method, args)
	}
	return advplrt.Nil, nil
}

func (v *VM) trCellMethod(c *trCell, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		s, ok := nativeOf[*trSection](getArg(args, 0))
		if !ok {
			return nil, fmt.Errorf("TRCell:New: o primeiro parâmetro deve ser uma TRSection")
		}
		c.sec = s
		c.name = strings.TrimSpace(getArgString(args, 1, ""))
		c.alias = strings.TrimSpace(getArgString(args, 2, ""))
		c.title = getArgString(args, 3, "")
		c.pic = getArgString(args, 4, "")
		c.size = int(advplrt.ToFloat(getArg(args, 5)))
		c.block = getArg(args, 7)
		c.align = strings.ToUpper(strings.TrimSpace(getArgString(args, 8, "")))
		if c.align == "" {
			c.align = strings.ToUpper(strings.TrimSpace(getArgString(args, 10, "")))
		}
		if c.size == 0 && c.alias != "" {
			if r, err := v.callNat("TAMSX3", advplrt.NewString(c.name)); err == nil {
				if a := arr(r); len(a) > 0 {
					c.size = int(advplrt.ToFloat(a[0]))
				}
			}
		}
		c.obj.SetProp("NSIZE", advplrt.NewNumber(float64(c.size)))
		s.cells = append(s.cells, c)
		return c.obj, nil
	case "SETVALUE":
		c.value, c.hasValue = getArg(args, 0), true
	case "GETVALUE":
		return v.cellValue(c)
	case "SETBLOCK":
		c.block = getArg(args, 0)
	case "SETALIGN":
		c.align = strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
	case "SETSIZE":
		c.size = int(advplrt.ToFloat(getArg(args, 0)))
		c.obj.SetProp("NSIZE", advplrt.NewNumber(float64(c.size)))
	case "SETPICTURE":
		c.pic = getArgString(args, 0, "")
	case "SETTITLE":
		c.title = getArgString(args, 0, "")
	case "HIDE", "DISABLE":
		c.hidden = true
	case "SHOW", "ENABLE":
		c.hidden = false
	case "HIDEHEADER":
		c.headerOn = false
	case "SHOWHEADER":
		c.headerOn = true
	default:
		return v.l8dTRCell(c, method, args)
	}
	return advplrt.Nil, nil
}

func (v *VM) trFuncMethod(f *trFunc, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		c, ok := nativeOf[*trCell](getArg(args, 0))
		if !ok {
			return nil, fmt.Errorf("TRFunction:New: o primeiro parâmetro deve ser uma TRCell")
		}
		f.cell = c
		f.name = strings.TrimSpace(getArgString(args, 1, ""))
		f.fn = strings.ToUpper(strings.TrimSpace(getArgString(args, 2, "SUM")))
		switch f.fn {
		case "SUM", "COUNT", "MAX", "MIN", "AVERAGE", "ONPRINT":
		default:
			return nil, fmt.Errorf("TRFunction:New: função %q (use SUM, COUNT, MAX, MIN, AVERAGE ou ONPRINT)", f.fn)
		}
		f.brk, _ = nativeOf[*trBreak](getArg(args, 3))
		f.title = getArgString(args, 4, "")
		f.pic = getArgString(args, 5, "")
		f.formula = getArg(args, 6)
		f.endSection = optBool(args, 7, true)
		f.endRep = optBool(args, 8, true)
		c.sec.funcs = append(c.sec.funcs, f)
		return f.obj, nil
	case "GETVALUE":
		return advplrt.NewNumber(f.secAcc.result(f.fn)), nil
	case "SETENDSECTION":
		f.endSection = optBool(args, 0, true)
	case "SETENDREPORT":
		f.endRep = optBool(args, 0, true)
	default:
		return v.l8dTRFunc(f, method, args)
	}
	return advplrt.Nil, nil
}
