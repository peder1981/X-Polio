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
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 3e: objetos de tela clássicos (TButton, EnchoiceBar, FormBatch,
// MsObjSize) sobre o diálogo genérico (DialogUI).

// dialogOf: o MsDialog do objeto pai, ou o diálogo em montagem (TButton
// num TGroup/TPanel cai no diálogo corrente).
func (v *VM) dialogOf(x advplrt.Value) *webDialog {
	if o, ok := x.(*advplrt.ObjectValue); ok {
		if d, ok := o.Native.(*webDialog); ok {
			return d
		}
	}
	return v.curDialog
}

func addDlgButton(d *webDialog, text string, action advplrt.Value) {
	if d != nil {
		d.controls = append(d.controls, &dlgControl{Kind: "button", Text: text, action: action})
	}
}

// batchLabels: rótulos dos tipos de botão do FormBatch.
var batchLabels = map[int]string{1: "OK", 2: "Cancelar", 5: "Parâmetros", 6: "Imprimir"}

// objSize reparte [ini, fim) entre os tamanhos: fixo mantém o seu, os que
// dimensionam dividem a sobra; sep entre objetos. Devolve início e fim.
func objSize(ini, fim, sep float64, size []float64, grow []bool) [][2]float64 {
	livre := fim - ini - sep*float64(len(size)-1)
	nGrow := 0
	for i, s := range size {
		if grow[i] {
			nGrow++
		} else {
			livre -= s
		}
	}
	out := make([][2]float64, len(size))
	pos := ini
	for i, s := range size {
		if grow[i] {
			s = livre / float64(nGrow)
		}
		out[i] = [2]float64{pos, pos + s}
		pos += s + sep
	}
	return out
}

func (v *VM) registerLeva3eNatives(n map[string]nativeFn) {
	n["TBUTTON"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewObject("TButton", nil), nil
	}
	n["TBRUSH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewObject("TBrush", nil), nil
	}
	// Imagens/recursos do RPO: sem efeito fora da tela clássica.
	n["GETRESOURCES"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, nil // medido no Protheus: Nil (só repassado a LoadBitmap)
	}
	n["LOADBITMAP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(getArgString(args, 1, "")), nil
	}

	// EnchoiceBar(oDlg, bOk, bCancel, [lMsgDel], [aButtons]): Confirmar,
	// Cancelar e os botões extras {cRecurso, bAcao, cTitulo}.
	n["ENCHOICEBAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d := v.dialogOf(getArg(args, 0))
		if d == nil {
			return advplrt.Nil, fmt.Errorf("EnchoiceBar: sem diálogo")
		}
		addDlgButton(d, "Confirmar", getArg(args, 1))
		addDlgButton(d, "Cancelar", getArg(args, 2))
		for _, b := range arr(getArg(args, 4)) {
			a := arr(b)
			titulo := strings.TrimSpace(advplrt.ToString(at(a, 2)))
			if titulo == "" {
				titulo = strings.TrimSpace(advplrt.ToString(at(a, 0)))
			}
			addDlgButton(d, titulo, at(a, 1))
		}
		return advplrt.Nil, nil
	}

	// MsObjSize(aInfo, aObjetos, [lProp], [lHorizontal]) -> {{top, left,
	// bottom, right}, ...}: aInfo {x1, y1, x2, y2, sepH, sepV}; cada objeto
	// {largura, altura, lDimensionaLargura, lDimensionaAltura}.
	n["MSOBJSIZE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		info := arr(getArg(args, 0))
		f := func(i int) float64 { return advplrt.ToFloat(at(info, i)) }
		horiz := advplrt.ToBool(getArg(args, 3))
		var sizes []float64
		var grow, growCross []bool
		var cross []float64
		for _, o := range arr(getArg(args, 1)) {
			a := arr(o)
			w, h := advplrt.ToFloat(at(a, 0)), advplrt.ToFloat(at(a, 1))
			gw, gh := advplrt.ToBool(at(a, 2)), advplrt.ToBool(at(a, 3))
			if horiz {
				sizes, grow, cross, growCross = append(sizes, w), append(grow, gw), append(cross, h), append(growCross, gh)
			} else {
				sizes, grow, cross, growCross = append(sizes, h), append(grow, gh), append(cross, w), append(growCross, gw)
			}
		}
		top, left, bottom, right := f(0), f(1), f(2), f(3)
		var main [][2]float64
		if horiz {
			main = objSize(left, right, f(4), sizes, grow)
		} else {
			main = objSize(top, bottom, f(5), sizes, grow)
		}
		out := make([]advplrt.Value, len(sizes))
		for i := range sizes {
			var t, l, b, r float64
			if horiz {
				l, r, t, b = main[i][0], main[i][1], top, bottom
				if !growCross[i] {
					b = top + cross[i]
				}
			} else {
				t, b, l, r = main[i][0], main[i][1], left, right
				if !growCross[i] {
					r = left + cross[i]
				}
			}
			out[i] = advplrt.NewArray([]advplrt.Value{advplrt.NewNumber(t), advplrt.NewNumber(l), advplrt.NewNumber(b), advplrt.NewNumber(r)})
		}
		return advplrt.NewArray(out), nil
	}

	// FormBatch(cTitulo, aSays, aButtons, [bValid]): tela de rotina em lote;
	// aButtons {nTipo, lHabilita, bAcao}. Fica aberta até FechaBatch().
	n["FORMBATCH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ui, err := v.dialogUI("FormBatch")
		if err != nil {
			return advplrt.Nil, err
		}
		spec := dialogSpec{Title: getArgString(args, 0, ""), Rows: [][]*dlgControl{}, Buttons: []*dlgControl{}}
		for _, s := range arr(getArg(args, 1)) {
			spec.Rows = append(spec.Rows, []*dlgControl{{Kind: "say", Text: advplrt.ToString(s)}})
		}
		var acoes []advplrt.Value
		for _, b := range arr(getArg(args, 2)) {
			a := arr(b)
			if len(a) > 1 && !advplrt.IsNil(a[1]) && !advplrt.ToBool(a[1]) {
				continue // desabilitado
			}
			tipo := int(advplrt.ToFloat(at(a, 0)))
			rot := batchLabels[tipo]
			if rot == "" {
				rot = fmt.Sprintf("Opção %d", tipo)
			}
			spec.Buttons = append(spec.Buttons, &dlgControl{Kind: "button", Text: rot, Index: len(spec.Buttons)})
			acoes = append(acoes, at(a, 2))
		}
		data, _ := json.Marshal(spec)
		anterior := v.batchFecha
		defer func() { v.batchFecha = anterior }()
		v.batchFecha = false
		for !v.batchFecha {
			var act dialogAction
			if err := json.Unmarshal(ui.Dialog(data), &act); err != nil || act.Action != "button" {
				return advplrt.Nil, nil // fechou a janela / sessão encerrada
			}
			if act.Index < 0 || act.Index >= len(acoes) {
				return advplrt.Nil, fmt.Errorf("FormBatch: botão %d inexistente", act.Index)
			}
			if isBlock(acoes[act.Index]) {
				if _, err := v.callBlockSync(acoes[act.Index]); err != nil {
					return advplrt.Nil, err
				}
			}
		}
		return advplrt.Nil, nil
	}
	n["FECHABATCH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.batchFecha = true
		return advplrt.Nil, nil
	}
}

// callTButtonMethod: New(nLin, nCol, cTexto, oPai, bAcao, ...) põe o botão no
// diálogo; o resto (estilo, habilitar) não muda a tela genérica.
func (v *VM) callTButtonMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	if method == "NEW" {
		if obj.ClassName == "TButton" {
			addDlgButton(v.dialogOf(getArg(args, 3)), getArgString(args, 2, ""), getArg(args, 4))
		}
		v.push(obj)
		return nil
	}
	if obj.ClassName == "TBrush" {
		return v.semEfeito(obj, method, tBrushSemEfeito)
	}
	return v.semEfeito(obj, method, tButtonSemEfeito)
}
