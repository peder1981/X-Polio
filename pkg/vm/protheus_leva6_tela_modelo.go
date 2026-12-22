package vm

// Leva 6 — Modelo2 e Modelo3: telas de cabeçalho + itens. Como no Protheus
// elas só mostram e editam: os valores voltam para as variáveis de memória
// (cabeçalho do Modelo2: a Private de cada campo; Modelo3: M->CAMPO) e o
// aHeader/aCols seguem como a rotina os montou; quem grava é a rotina,
// conforme o retorno (.T. confirmou).

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l6Campo é um campo de cabeçalho/rodapé da tela.
type l6Campo struct {
	nome, rotulo, tipo string
	linha, col         float64
	editavel           bool
	sx3                sx3Campo
}

// l6ValTexto mostra o valor de memória como a tela o edita.
func (v *VM) l6ValTexto(x advplrt.Value, tipo string) string {
	switch tipo {
	case "D":
		r, _ := v.callNat("DTOC", x)
		return strings.TrimSpace(advplrt.ToString(r))
	case "N", "L":
		return strings.TrimSpace(advplrt.ToString(x))
	}
	return strings.TrimRight(advplrt.ToString(x), " ")
}

// l6TelaCampos roda a tela de campos de memória + grade opcional. Devolve
// false se cancelou. Os campos gravam pelo gancho set do diálogo (só ao
// confirmar); ok roda a validação do OK com os valores já gravados.
func (v *VM) l6TelaCampos(fn, titulo string, campos []l6Campo, grid *dlgControl, linhaOk, tudoOk advplrt.Value, memoria func(string) string, grava func(string, advplrt.Value)) (bool, error) {
	if err := v.l6TelaVisual(); err != nil {
		return false, err
	}
	ui, err := v.dialogUI(fn)
	if err != nil {
		return false, err
	}
	for {
		dlg := &webDialog{title: titulo, soBotao: true}
		for _, c := range campos {
			c := c
			cur := v.dynVal(memoria(c.nome))
			get := &dlgControl{Kind: "get", Name: c.nome, Y: c.linha, X: c.col + 1, Value: v.l6ValTexto(cur, c.tipo), valType: dlgValType(cur)}
			if c.tipo == "D" {
				get.valType = "D"
			}
			get.set = func(x advplrt.Value) error { grava(c.nome, x); return nil }
			if !c.editavel {
				get.Kind, get.Text, get.Name = "say", get.Value, ""
			}
			dlg.controls = append(dlg.controls, &dlgControl{Kind: "say", Text: c.rotulo, Y: c.linha, X: c.col}, get)
		}
		if grid != nil {
			dlg.controls = append(dlg.controls, grid)
		}
		dlg.controls = append(dlg.controls, &dlgControl{Kind: "button", Text: "Confirmar"}, &dlgControl{Kind: "button", Text: "Cancelar", cancel: true})
		act, err := v.runDialogAct(ui, dlg)
		if err != nil {
			return false, catchable(err)
		}
		if act == nil || act.Action != "button" || act.Index != 0 {
			return false, nil
		}
		for _, x := range []advplrt.Value{linhaOk, tudoOk} {
			ok, err := v.evalOk(x)
			if err != nil {
				return false, err
			}
			if !ok {
				goto reabre
			}
		}
		return true, nil
	reabre:
	}
}

// l6Itens: a grade de itens editável, do aHeader/aCols Private.
func (v *VM) l6Itens(nOpc int, linhaOk, tudoOk, fieldOk, aAlter advplrt.Value, apagar bool, max int) *dlgControl {
	st := &telaObj{}
	g := &gridState{}
	st.g = g
	obj := advplrt.NewObject("MsGetDados", nil)
	g.owner = obj
	v.loadGetDados(st, obj)
	ctl := &dlgControl{Kind: "grid", Name: "__GRID", Y: 1e6, grid: g}
	v.l6EditNovo(ctl, obj, nOpc, linhaOk, tudoOk, fieldOk, aAlter, apagar, max, func() (advplrt.Value, advplrt.Value) {
		return v.dynVal("AHEADER"), v.dynVal("ACOLS")
	})
	return ctl
}

// Modelo2(cTitulo, aC, aR, aGd, nOpcx, cLinhaOk, cTudoOk, ...) -> lConfirmou.
// aC/aR: {cVar, {nLin, nCol}, cTitulo, cTipo, cPicture, cValid, aF3, lEdita}.
func (v *VM) modelo2(args []advplrt.Value) (advplrt.Value, error) {
	var campos []l6Campo
	for _, lista := range []advplrt.Value{getArg(args, 1), getArg(args, 2)} {
		for _, e := range arr(lista) {
			a := arr(e)
			pos := arr(at(a, 1))
			c := l6Campo{
				nome:     strings.ToUpper(strings.TrimSpace(advplrt.ToString(at(a, 0)))),
				rotulo:   advplrt.ToString(at(a, 2)),
				tipo:     strings.ToUpper(strings.TrimSpace(advplrt.ToString(at(a, 3)))),
				linha:    advplrt.ToFloat(at(pos, 0)),
				col:      advplrt.ToFloat(at(pos, 1)),
				editavel: true,
			}
			if len(a) > 7 {
				c.editavel = advplrt.ToBool(at(a, 7))
			}
			if int(advplrt.ToFloat(getArg(args, 4))) == 2 || int(advplrt.ToFloat(getArg(args, 4))) == 5 {
				c.editavel = false // visualizar e excluir não editam
			}
			campos = append(campos, c)
		}
	}
	grava := func(n string, x advplrt.Value) { v.dynEnv[n] = x }
	mem := func(n string) string { return n }
	ok, err := v.l6TelaCampos("Modelo2", getArgString(args, 0, ""), campos, v.l6Itens(int(advplrt.ToFloat(getArg(args, 4))), getArg(args, 5), getArg(args, 6), advplrt.Nil, getArg(args, 7), advplrt.ToBool(getArg(args, 12)), int(advplrt.ToFloat(getArg(args, 10)))), getArg(args, 5), getArg(args, 6), mem, grava)
	return advplrt.NewBool(ok), err
}

// Modelo3(cTitulo, cAlias1, cAlias2, aMyEncho, cLinhaOk, cTudoOk, nOpcE,
// nOpcG, ...) -> lConfirmou: campos do alias 1 em M->CAMPO, itens do aCols.
func (v *VM) modelo3(args []advplrt.Value) (advplrt.Value, error) {
	alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 1, "")))
	sx, err := v.axCampos(alias, getArg(args, 3))
	if err != nil {
		return advplrt.Nil, catchable(err)
	}
	opc := int(advplrt.ToFloat(getArg(args, 6)))
	var campos []l6Campo
	for i, f := range sx {
		rot := f.descr
		if rot == "" {
			rot = f.campo
		}
		campos = append(campos, l6Campo{nome: strings.ToUpper(f.campo), rotulo: rot, tipo: f.tipo, linha: float64(i * 20), col: 1, editavel: opc != 2 && opc != 5, sx3: f})
	}
	grava := func(n string, x advplrt.Value) { v.dynEnv[n] = x }
	ok, err := v.l6TelaCampos("Modelo3", getArgString(args, 0, ""), campos, v.l6Itens(int(advplrt.ToFloat(getArg(args, 7))), getArg(args, 4), getArg(args, 5), getArg(args, 8), advplrt.Nil, true, int(advplrt.ToFloat(getArg(args, 10)))), getArg(args, 4), getArg(args, 5), func(n string) string { return n }, grava)
	return advplrt.NewBool(ok), err
}

func (v *VM) registerLeva6TelaModelo(n map[string]nativeFn) {
	n["MODELO2"] = v.modelo2
	n["MODELO3"] = v.modelo3
}
