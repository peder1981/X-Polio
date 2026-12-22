package vm

// Leva 6 — cadastro padrão sobre o dicionário: AxInclui, AxAltera, AxVisual
// e AxDeleta. A tela vem do SX3 do alias (um SAY/GET por campo) e a gravação
// usa os mesmos RecLock/FieldPut/DbDelete do programa — vale em todos os
// bancos. Sem interface dão o erro de job; com aAuto (rotina automática)
// gravam direto, sem tela.

import (
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

const (
	axInclui = iota
	axAltera
	axVisual
	axDeleta
)

// axCampos: campos mostrados — SX3 do alias sem virtuais nem a filial,
// filtrados por aAcho (se informado).
func (v *VM) axCampos(alias string, acho advplrt.Value) ([]sx3Campo, error) {
	todos, err := v.sx3Campos(alias)
	if err != nil {
		return nil, err
	}
	lista := map[string]bool{}
	for _, e := range arr(acho) {
		lista[strings.ToUpper(strings.TrimSpace(advplrt.ToString(e)))] = true
	}
	var out []sx3Campo
	for _, f := range todos {
		nome := strings.ToUpper(f.campo)
		if f.virtual || strings.HasSuffix(nome, "_FILIAL") {
			continue
		}
		if len(lista) > 0 && !lista[nome] {
			continue
		}
		out = append(out, f)
	}
	return out, nil
}

// axVazio é o valor inicial de um campo novo, pelo tipo do SX3.
func axVazio(f sx3Campo) advplrt.Value {
	switch f.tipo {
	case "N":
		return advplrt.NewNumber(0)
	case "L":
		return advplrt.False
	case "D":
		return advplrt.NewDate(time.Time{})
	}
	return advplrt.NewString(strings.Repeat(" ", f.tam))
}

// axTexto mostra o valor do campo como a tela o edita.
func (v *VM) axTexto(x advplrt.Value, f sx3Campo) string {
	switch f.tipo {
	case "D":
		r, _ := v.callNat("DTOC", x)
		return strings.TrimSpace(advplrt.ToString(r))
	case "N":
		return strings.TrimSpace(advplrt.ToString(x))
	}
	return strings.TrimRight(advplrt.ToString(x), " ")
}

// axValor converte o texto digitado de volta ao tipo do campo.
func (v *VM) axValor(raw string, f sx3Campo) (advplrt.Value, error) {
	switch f.tipo {
	case "N", "L":
		return convertDialogValue(raw, map[string]string{"N": "N", "L": "L"}[f.tipo]), nil
	case "D":
		return v.callNat("CTOD", advplrt.NewString(strings.TrimSpace(raw)))
	}
	s := raw
	if f.tam > 0 {
		if r := []rune(s); len(r) > f.tam {
			s = string(r[:f.tam])
		} else {
			s += strings.Repeat(" ", f.tam-len(r))
		}
	}
	return advplrt.NewString(s), nil
}

// axLer lê o registro nReg (0: o corrente) do alias.
func (v *VM) axLer(alias string, nReg int, campos []sx3Campo) (map[string]advplrt.Value, int, error) {
	vals := map[string]advplrt.Value{}
	err := v.withArea(alias, func() error {
		if nReg > 0 {
			if _, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(nReg))); err != nil {
				return err
			}
		}
		nReg = v.dbEngine.RecNo()
		for _, f := range campos {
			x, err := v.dbEngine.FieldGet(f.campo)
			if err != nil {
				return err
			}
			vals[f.campo] = x
		}
		return nil
	})
	return vals, nReg, err
}

// axGrava inclui (nReg 0) ou altera o registro com os valores dados.
func (v *VM) axGrava(alias string, nReg int, op int, campos []sx3Campo, vals map[string]advplrt.Value) error {
	return v.withArea(alias, func() error {
		if op == axInclui {
			if _, err := v.callNat("RECLOCK", advplrt.NewString(alias), advplrt.True); err != nil {
				return err
			}
			if cf := axFilialCampo(alias); v.dbEngine.FieldPos(cf) > 0 {
				fil, _ := v.callNat("FWXFILIAL", advplrt.NewString(alias))
				if err := v.dbEngine.FieldPut(cf, fil); err != nil {
					return err
				}
			}
		} else {
			if _, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(nReg))); err != nil {
				return err
			}
			if _, err := v.callNat("RECLOCK", advplrt.NewString(alias), advplrt.False); err != nil {
				return err
			}
		}
		for _, f := range campos {
			if x, ok := vals[f.campo]; ok {
				if err := v.dbEngine.FieldPut(f.campo, x); err != nil {
					return err
				}
			}
		}
		_, err := v.callNat("MSUNLOCK")
		return err
	})
}

// axFilialCampo: S + 2 = A1, SA1 -> A1_FILIAL (alias de 3 letras tira o S).
func axFilialCampo(alias string) string {
	if len(alias) == 3 && alias[0] == 'S' {
		return alias[1:] + "_FILIAL"
	}
	return alias + "_FILIAL"
}

// axMem publica os campos como M->CAMPO enquanto a validação roda e devolve
// quem restaura os valores de antes.
func (v *VM) axMem(op int, vals map[string]advplrt.Value) func() {
	prev := map[string]advplrt.Value{}
	set := func(k string, x advplrt.Value) {
		prev[k] = v.dynEnv[k]
		v.dynEnv[k] = x
	}
	for k, x := range vals {
		set(strings.ToUpper(k), x)
	}
	set("INCLUI", advplrt.NewBool(op == axInclui))
	set("ALTERA", advplrt.NewBool(op == axAltera))
	return func() {
		for k, x := range prev {
			if x == nil {
				delete(v.dynEnv, k)
			} else {
				v.dynEnv[k] = x
			}
		}
	}
}

// axRoda abre a tela do cadastro e devolve os valores digitados; ok=false se
// cancelou. A validação (cTudoOk) roda com M->CAMPO e, recusada, reabre.
func (v *VM) axRoda(fn, titulo string, op int, campos []sx3Campo, vals map[string]advplrt.Value, editaveis map[string]bool, tudoOk advplrt.Value) (map[string]advplrt.Value, bool, error) {
	// sem interface: o erro de job (medido para as telas do Protheus)
	if err := v.l6TelaVisual(); err != nil {
		return nil, false, err
	}
	ui, err := v.dialogUI(fn)
	if err != nil {
		return nil, false, err
	}
	somenteLer := op == axVisual || op == axDeleta
	for {
		novos := map[string]advplrt.Value{}
		dlg := &webDialog{title: titulo, soBotao: true}
		for i, f := range campos {
			f := f
			novos[f.campo] = vals[f.campo]
			y := float64(i * 20)
			rot := f.descr
			if rot == "" {
				rot = f.campo
			}
			get := &dlgControl{Kind: "get", Name: f.campo, Y: y, X: 2, Value: v.axTexto(vals[f.campo], f), valType: dlgValType(vals[f.campo])}
			if f.tipo == "D" {
				get.valType = "D"
			}
			get.set = func(x advplrt.Value) error {
				x, err := v.axValor(v.axTexto(x, f), f)
				if err != nil {
					return err
				}
				novos[f.campo] = x
				return nil
			}
			if somenteLer || (len(editaveis) > 0 && !editaveis[strings.ToUpper(f.campo)]) {
				get.Kind = "say"
				get.Text = get.Value
				get.Name = ""
			}
			dlg.controls = append(dlg.controls, &dlgControl{Kind: "say", Text: rot, Y: y, X: 1}, get)
		}
		rotulo := map[int]string{axInclui: "Confirmar", axAltera: "Confirmar", axVisual: "Fechar", axDeleta: "Excluir"}[op]
		dlg.controls = append(dlg.controls, &dlgControl{Kind: "button", Text: rotulo})
		if op != axVisual {
			dlg.controls = append(dlg.controls, &dlgControl{Kind: "button", Text: "Cancelar", cancel: true})
		}
		act, err := v.runDialogAct(ui, dlg)
		if err != nil {
			return nil, false, catchable(err)
		}
		if act == nil || act.Action != "button" || act.Index != 0 {
			return nil, false, nil
		}
		if op == axVisual {
			return novos, true, nil
		}
		rest := v.axMem(op, novos)
		ok, err := v.evalOk(tudoOk)
		rest()
		if err != nil {
			return nil, false, err
		}
		if ok {
			return novos, true, nil
		}
		vals = novos // validação recusou: a tela volta com o que foi digitado
	}
}

// axAuto aplica a rotina automática {{campo, valor, validacao}}: os valores
// entram sobre os atuais.
func (v *VM) axAuto(campos []sx3Campo, vals map[string]advplrt.Value, auto advplrt.Value) {
	for _, e := range arr(auto) {
		a := arr(e)
		nome := strings.ToUpper(strings.TrimSpace(advplrt.ToString(at(a, 0))))
		for _, f := range campos {
			if strings.EqualFold(f.campo, nome) {
				x := at(a, 1)
				if f.tipo == "C" {
					x, _ = v.axValor(advplrt.ToString(x), f)
				}
				vals[f.campo] = x
			}
		}
	}
}

func (v *VM) axCadastro(fn string, op int, args []advplrt.Value) (advplrt.Value, error) {
	alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
	nReg := int(advplrt.ToFloat(getArg(args, 1)))
	var acho, cpos, tudoOk, auto advplrt.Value = advplrt.Nil, advplrt.Nil, advplrt.Nil, advplrt.Nil
	switch op {
	case axInclui, axAltera:
		acho, cpos, tudoOk, auto = getArg(args, 3), getArg(args, 5), getArg(args, 6), getArg(args, 11)
	case axVisual:
		acho = getArg(args, 3)
	case axDeleta:
		cpos = getArg(args, 4)
	}
	if v.dbEngine == nil {
		return advplrt.Nil, advplrt.NewError(fn + ": sem banco de dados")
	}
	campos, err := v.axCampos(alias, acho)
	if err != nil {
		return advplrt.Nil, catchable(err)
	}
	vals := map[string]advplrt.Value{}
	if op == axInclui {
		for _, f := range campos {
			vals[f.campo] = axVazio(f)
		}
	} else {
		if vals, nReg, err = v.axLer(alias, nReg, campos); err != nil {
			return advplrt.Nil, catchable(err)
		}
	}
	editaveis := map[string]bool{}
	for _, e := range arr(cpos) {
		editaveis[strings.ToUpper(strings.TrimSpace(advplrt.ToString(e)))] = true
	}
	if op == axDeleta {
		editaveis = nil
	}
	novos := vals
	if _, auto := auto.(*advplrt.ArrayValue); auto && (op == axInclui || op == axAltera) {
		v.axAuto(campos, novos, getArg(args, 11))
	} else {
		var ok bool
		titulo := map[int]string{axInclui: "Incluir", axAltera: "Alterar", axVisual: "Visualizar", axDeleta: "Excluir"}[op]
		novos, ok, err = v.axRoda(fn, titulo, op, campos, vals, editaveis, tudoOk)
		if err != nil {
			return advplrt.Nil, err
		}
		if !ok {
			if op == axDeleta {
				return advplrt.NewNumber(1), nil
			}
			return advplrt.NewNumber(0), nil
		}
	}
	switch op {
	case axInclui, axAltera:
		if err := v.axGrava(alias, nReg, op, campos, novos); err != nil {
			return advplrt.Nil, catchable(err)
		}
		return advplrt.NewNumber(1), nil
	case axDeleta:
		err := v.withArea(alias, func() error {
			if _, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(nReg))); err != nil {
				return err
			}
			if _, err := v.callNat("RECLOCK", advplrt.NewString(alias), advplrt.False); err != nil {
				return err
			}
			if _, err := v.callNat("DBDELETE"); err != nil {
				return err
			}
			_, err := v.callNat("MSUNLOCK")
			return err
		})
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		return advplrt.NewNumber(2), nil
	}
	return advplrt.NewNumber(1), nil
}

func (v *VM) registerLeva6TelaAx(n map[string]nativeFn) {
	for nome, op := range map[string]int{"AXINCLUI": axInclui, "AXALTERA": axAltera, "AXVISUAL": axVisual, "AXDELETA": axDeleta} {
		nome, op := nome, op
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) { return v.axCadastro(nome, op, args) }
	}
}
