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

// MVCViewUI é a extensão de UIProvider que mostra a tela de um FWExecView.
// Recebe o spec (layout + dados + erro) em JSON e bloqueia até o usuário
// agir; devolve a ação em JSON. A VM aplica a ação ao modelo e chama de
// novo com o spec atualizado, até OK aceito ou cancelar.
//
// Ações: {"action":"set","sub","line","field","value"}, {"action":"addline",
// "sub"}, {"action":"deleteline"|"undeleteline","sub","line"},
// {"action":"button","index"}, {"action":"folder","folder","sheet"},
// {"action":"ok"}, {"action":"cancel"} e {"action":"close"}.
type MVCViewUI interface {
	MVCView(spec []byte) []byte
}

type mvcUIAction struct {
	Action string `json:"action"`
	Sub    string `json:"sub"`
	Line   int    `json:"line"`
	Field  string `json:"field"`
	Value  string `json:"value"`
	Index  int    `json:"index"`
	Folder string `json:"folder"`
	Sheet  int    `json:"sheet"`
	// Sets: alterações pendentes da tela (quem edita localmente e só manda
	// ao clicar num botão), aplicadas em ordem antes da ação.
	Sets []mvcUIAction `json:"sets,omitempty"`
}

type mvcUILine struct {
	Values   map[string]any `json:"values"`
	Deleted  bool           `json:"deleted,omitempty"`
	Inserted bool           `json:"inserted,omitempty"`
}

type mvcUISub struct {
	Grid  bool        `json:"grid"`
	Line  int         `json:"line"`
	Lines []mvcUILine `json:"lines"`
	Calc  bool        `json:"calc,omitempty"`
}

type mvcUISpec struct {
	Title      string               `json:"title"`
	Operation  int                  `json:"operation"`
	ReadOnly   bool                 `json:"readOnly"`
	Layout     json.RawMessage      `json:"layout"`
	Data       map[string]*mvcUISub `json:"data"`
	Error      string               `json:"error"`
	ErrorField string               `json:"errorField,omitempty"`
	OkLabel    string               `json:"okLabel,omitempty"`
	CancelLbl  string               `json:"cancelLabel,omitempty"`
	NoOk       bool                 `json:"noOk,omitempty"`
}

// uiValue: valor de um campo para a tela (C sem espaços à direita, D em
// AAAA-MM-DD, N número, L lógico).
func uiValue(x advplrt.Value) any {
	switch t := x.(type) {
	case *advplrt.StringValue:
		return strings.TrimRight(t.Val, " ")
	case *advplrt.NumberValue:
		return t.Val
	case *advplrt.BoolValue:
		return t.Val
	case *advplrt.DateValue:
		if t.Val.IsZero() {
			return ""
		}
		return t.Val.Format("2006-01-02")
	}
	if x == nil || advplrt.IsNil(x) {
		return nil
	}
	return advplrt.ToString(x)
}

// fromUI converte o texto digitado para o tipo do campo; ok=false se o
// texto não é um valor do tipo (o erro vai para a tela, nada é alterado).
func fromUI(f *mvcField, s string) (advplrt.Value, bool) {
	s = strings.TrimSpace(s)
	switch strings.ToUpper(f.Tipo) {
	case "N":
		if s == "" {
			return advplrt.NewNumber(0), true
		}
		t := s
		if strings.Contains(t, ",") { // 1.234,56 ou 7,5
			t = strings.ReplaceAll(strings.ReplaceAll(t, ".", ""), ",", ".")
		}
		n, err := strconv.ParseFloat(t, 64)
		return advplrt.NewNumber(n), err == nil
	case "D":
		if s == "" {
			return advplrt.NewDate(time.Time{}), true
		}
		for _, l := range []string{"2006-01-02", "02/01/2006", "20060102", "02/01/06"} {
			if d, err := time.Parse(l, s); err == nil {
				return advplrt.NewDate(d), true
			}
		}
		return nil, false
	case "L":
		switch strings.ToUpper(s) {
		case "T", "TRUE", ".T.", "1", "S", "SIM":
			return advplrt.True, true
		case "F", "FALSE", ".F.", "0", "N", "NAO", "NÃO", "":
			return advplrt.False, true
		}
		return nil, false
	}
	return advplrt.NewString(s), true
}

func (v *VM) mvcUISpecOf(vw *mvcView, title string, lay []byte, errMsg, errField string, btns []advplrt.Value) ([]byte, error) {
	m := vw.Model
	sp := mvcUISpec{Title: title, Operation: m.Op, ReadOnly: m.Op == mvcOpView || m.Op == mvcOpDelete,
		Layout: lay, Data: map[string]*mvcUISub{}, Error: errMsg, ErrorField: errField}
	for _, s := range m.Subs {
		if err := v.mvcRecalc(s); err != nil {
			return nil, err
		}
		d := &mvcUISub{Grid: s.Grid, Line: s.Cur + 1, Calc: len(s.Calc) > 0}
		for _, l := range s.Lines {
			ul := mvcUILine{Values: map[string]any{}, Deleted: l.Deleted, Inserted: l.Inserted}
			for _, f := range s.St.Fields {
				ul.Values[f.ID] = uiValue(l.Vals[f.ID])
			}
			d.Lines = append(d.Lines, ul)
		}
		sp.Data[s.ID] = d
	}
	// aEnableButtons: [7] Confirmar e [8] Cancelar/Fechar ({lHabilita, cRotulo}).
	btn := func(i int) (bool, string) {
		if i >= len(btns) {
			return true, ""
		}
		p, _ := btns[i].(*advplrt.ArrayValue)
		if p == nil || len(p.Elements) == 0 {
			return true, ""
		}
		lbl := ""
		if len(p.Elements) > 1 && !advplrt.IsNil(p.Elements[1]) {
			lbl = advplrt.ToString(p.Elements[1])
		}
		return advplrt.ToBool(p.Elements[0]), lbl
	}
	if len(btns) > 0 {
		var on bool
		on, sp.OkLabel = btn(6)
		sp.NoOk = !on
		_, sp.CancelLbl = btn(7)
	}
	return json.Marshal(sp)
}

// mvcIncrement preenche o campo de AddIncrementField de uma linha nova com o
// maior valor numérico do grid + 1, com zeros à esquerda no tamanho do campo.
func mvcIncrement(s *mvcSub, l *mvcLine, field string) {
	f := s.St.field(field)
	if f == nil || !isEmptyValue(l.Vals[f.ID]) {
		return
	}
	max := 0
	for _, o := range s.Lines {
		if n, err := strconv.Atoi(strings.TrimSpace(advplrt.ToString(o.Vals[f.ID]))); err == nil && n > max {
			max = n
		}
	}
	w := f.Tam
	if w <= 0 {
		w = 2
	}
	l.Vals[f.ID] = mvcConv(f, advplrt.NewString(fmt.Sprintf("%0*d", w, max+1)))
}

// fwExecView: FWExecView(cTitulo, cPrograma, nOperacao, oDlg, bCloseOnOk,
// bOk, nPercReducao, aEnableButtons, bCancel, cOperatId, cToolBar,
// oModelAct). Devolve 0 se confirmado, 1 se cancelado.
func (v *VM) fwExecView(args []advplrt.Value) (advplrt.Value, error) {
	ui := v.mvcUI
	if ui == nil {
		ui, _ = v.uiProvider.(MVCViewUI)
	}
	if ui == nil {
		return advplrt.Nil, advplrt.NewError("FWExecView: requer interface (advplc serve ou janela); sem tela a rotina não tem como ser confirmada — use FWMVCRotAuto para gravar sem tela")
	}
	title := getArgString(args, 0, "")
	src := strings.TrimSpace(getArgString(args, 1, ""))
	if strings.HasPrefix(strings.ToUpper(src), "VIEWDEF.") {
		src = src[len("VIEWDEF."):]
	}
	key := v.resolveDef(src, "VIEWDEF")
	if key == "" {
		return advplrt.Nil, advplrt.NewError("FWExecView: ViewDef de " + src + " não encontrado")
	}
	r, err := v.callFuncSync(key)
	if err != nil {
		return advplrt.Nil, err
	}
	vw, ok := mvcViewOf(r)
	if !ok || vw.Model == nil {
		return advplrt.Nil, advplrt.NewError("FWExecView: ViewDef de " + src + " não devolveu um FWFormView com modelo")
	}
	if m, isModel := mvcModelOf(getArg(args, 11)); isModel {
		vw.Model = m // oModelAct: modelo já preparado por quem chamou
	}
	m := vw.Model
	if b := getArg(args, 4); isBlock(b) {
		vw.bCloseOnOk = b
	}
	bOk, bCancel := getArg(args, 5), getArg(args, 8)
	var btns []advplrt.Value
	if a, isArr := getArg(args, 7).(*advplrt.ArrayValue); isArr {
		btns = a.Elements
	}
	if !m.Active {
		if op := int(advplrt.ToFloat(getArg(args, 2))); op > 0 {
			m.Op = op
		}
		if ok, err := v.mvcActivate(m); err != nil || !ok {
			if err != nil {
				return advplrt.Nil, err
			}
			return advplrt.Nil, advplrt.NewError("FWExecView: " + advplrt.ToString(m.Err[5]))
		}
	}
	prevView := v.viewActive
	v.viewActive, vw.Active, vw.Closed, vw.Result = vw, true, false, 1
	defer func() {
		vw.Active = false
		v.viewActive = prevView
		if m.Active {
			v.mvcDeActivate(m)
		}
	}()
	for _, it := range vw.Items {
		if it.Kind == "GRID" && it.Incr != "" {
			if s := m.sub(it.Sub); s != nil {
				for _, l := range s.Lines {
					if l.Inserted {
						mvcIncrement(s, l, it.Incr)
					}
				}
			}
		}
	}
	if isBlock(vw.bAfterActivate) {
		if _, err := v.callBlockSync(vw.bAfterActivate, vw.obj); err != nil {
			return advplrt.Nil, err
		}
	}
	lay, err := vw.layoutJSON()
	if err != nil {
		return advplrt.Nil, advplrt.NewError("FWExecView: " + err.Error())
	}
	errMsg, errField := "", ""
	lastErr := func() {
		e := m.Err
		errMsg, errField = strings.TrimSpace(advplrt.ToString(e[5])), strings.TrimSpace(advplrt.ToString(e[3]))
		if errMsg == "" {
			errMsg = "operação recusada"
		}
	}
	for !vw.Closed {
		spec, err := v.mvcUISpecOf(vw, title, lay, errMsg, errField, btns)
		if err != nil {
			return advplrt.Nil, err
		}
		var act mvcUIAction
		if json.Unmarshal(ui.MVCView(spec), &act) != nil {
			act.Action = "close" // sessão encerrada
		}
		errMsg, errField = "", ""
		m.setErr("", "", "")
		subOf := func(a mvcUIAction) *mvcSub {
			s := m.sub(a.Sub)
			if s == nil {
				errMsg = "submodelo " + a.Sub + " não existe"
				return nil
			}
			if s.Grid && a.Line > 0 && a.Line <= len(s.Lines) {
				if err := v.mvcSetCur(s, a.Line-1); err != nil {
					errMsg = err.Error()
					return nil
				}
			}
			return s
		}
		sub := func() *mvcSub { return subOf(act) }
		set := func(a mvcUIAction) (bool, error) {
			s := subOf(a)
			if s == nil {
				return false, nil
			}
			f := s.St.field(a.Field)
			if f == nil {
				errMsg, errField = s.ID+": campo "+a.Field+" não existe", a.Field
				return false, nil
			}
			x, ok := fromUI(f, a.Value)
			if !ok {
				errMsg, errField = fmt.Sprintf("%s: %q não é um valor válido para %s (%s)", s.ID, a.Value, f.ID, strings.TrimSpace(f.Titulo)), f.ID
				return false, nil
			}
			ok, err := v.mvcViewSetValue(vw, s, f.ID, x)
			if err == nil && !ok {
				lastErr()
			}
			return ok, err
		}
		pendOk := true
		for _, a := range act.Sets {
			ok, err := set(a)
			if err != nil {
				return advplrt.Nil, err
			}
			if !ok {
				pendOk = false
				break
			}
		}
		if !pendOk && act.Action != "cancel" && act.Action != "close" {
			continue // a alteração recusada volta como erro; a ação não roda
		}
		switch act.Action {
		case "set":
			if _, err := set(act); err != nil {
				return advplrt.Nil, err
			}
		case "addline":
			s := sub()
			if s == nil {
				break
			}
			if it := vw.gridItem(s.ID); it != nil && it.NoInsert {
				errMsg = s.ID + ": a view não permite incluir linhas"
				break
			}
			r, err := v.mvcSubCall(s, "ADDLINE")
			if err != nil {
				return advplrt.Nil, err
			}
			if advplrt.ToFloat(r) == 0 {
				lastErr()
				break
			}
			if it := vw.gridItem(s.ID); it != nil && it.Incr != "" {
				mvcIncrement(s, s.line(), it.Incr)
			}
		case "deleteline", "undeleteline":
			s := sub()
			if s == nil {
				break
			}
			if it := vw.gridItem(s.ID); it != nil && it.NoDelete {
				errMsg = s.ID + ": a view não permite apagar linhas"
				break
			}
			r, err := v.mvcSubCall(s, strings.ToUpper(act.Action))
			if err != nil {
				return advplrt.Nil, err
			}
			if !advplrt.ToBool(r) {
				lastErr()
			}
		case "folder":
			if f := vw.folder(act.Folder); f != nil && act.Sheet >= 1 && act.Sheet <= len(f.Sheets) {
				f.Active = act.Sheet - 1
			}
		case "button":
			if act.Index < 0 || act.Index >= len(vw.Buttons) {
				errMsg = "botão inexistente"
				break
			}
			if b := vw.Buttons[act.Index].Action; isBlock(b) {
				if _, err := v.callBlockSync(b, vw.obj); err != nil {
					return advplrt.Nil, err
				}
			}
		case "ok":
			if isBlock(bOk) {
				r, err := v.callBlockSync(bOk, m.obj)
				if err != nil {
					return advplrt.Nil, err
				}
				if !advplrt.ToBool(r) {
					errMsg = "confirmação recusada pela rotina"
					break
				}
			}
			ok, err := v.mvcViewOk(vw)
			if err != nil {
				return advplrt.Nil, err
			}
			if !ok {
				lastErr()
			}
		case "cancel", "close":
			if isBlock(bCancel) && act.Action == "cancel" {
				r, err := v.callBlockSync(bCancel, m.obj)
				if err != nil {
					return advplrt.Nil, err
				}
				if !advplrt.ToBool(r) {
					break // a rotina recusou fechar: a tela continua
				}
			}
			if !v.mvcViewCancel(vw) {
				lastErr()
			}
			if act.Action == "close" {
				vw.Closed = true
			}
		default:
			errMsg = "ação desconhecida: " + act.Action
		}
	}
	return advplrt.NewNumber(float64(vw.Result)), nil
}

func (vw *mvcView) gridItem(sub string) *mvcViewItem {
	for _, it := range vw.Items {
		if it.Kind == "GRID" && strings.EqualFold(it.Sub, sub) {
			return it
		}
	}
	return nil
}
