package vm

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6 — grupo dic (parte 3): aHeader/aCols da GetDados.

const l6UsadoWT = "x       x       x       x       x       x       x       x       x       x       x       x       x       x       x       "

// l6HeaderCol é um item do aHeader (17 posições, como o GdMontaHeader).
func l6HeaderCol(r map[string]string) advplrt.Value {
	s, num := advplrt.NewString, func(f float64) advplrt.Value { return advplrt.NewNumber(f) }
	tr := func(c string) advplrt.Value { return s(strings.TrimRight(rowGet(r, c), " ")) }
	raw := func(c string) advplrt.Value { return s(rowGet(r, c)) }
	return advplrt.NewArray([]advplrt.Value{
		tr("X3_TITULO"), tr("X3_CAMPO"), tr("X3_PICTURE"), num(l4Num(rowGet(r, "X3_TAMANHO"))), num(l4Num(rowGet(r, "X3_DECIMAL"))),
		tr("X3_VALID"), raw("X3_USADO"), tr("X3_TIPO"), raw("X3_F3"), raw("X3_CONTEXT"), raw("X3_CBOX"), tr("X3_RELACAO"),
		tr("X3_WHEN"), raw("X3_VISUAL"), tr("X3_VLDUSER"), tr("X3_PICTVAR"), advplrt.NewBool(l6Obrigat(r)),
	})
}

func l6WTCol(titulo, campo string, tam int, tipo, alias string) advplrt.Value {
	s := advplrt.NewString
	return advplrt.NewArray([]advplrt.Value{s(titulo), s(campo), s(""), advplrt.NewNumber(float64(tam)), advplrt.NewNumber(0), s(""),
		s(l6UsadoWT), s(tipo), s(alias), s("V"), s(""), s(""), s(""), s("V"), s(""), s(""), advplrt.False})
}

// GdMontaHeader(@nUsado, @aVirtual, @aVisual, [cAlias], [aNoFields], [lTodos],
// [lSemVirtual], [lFantasma], [lInverte], [lChecaUsado]) -> aHeader.
func (v *VM) l6GdMontaHeader(args []advplrt.Value) (advplrt.Value, error) {
	alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 3, "")))
	if alias == "" {
		r, err := v.callNat("ALIAS")
		if err != nil {
			return advplrt.Nil, err
		}
		alias = strings.ToUpper(strings.TrimSpace(advplrt.ToString(r)))
	}
	todos, semVirt := advplrt.ToBool(l6Arg(args, 5)), advplrt.ToBool(l6Arg(args, 6))
	inverte := advplrt.ToBool(l6Arg(args, 8))
	checa := advplrt.IsNil(l6Arg(args, 9)) || advplrt.ToBool(l6Arg(args, 9))
	lista := map[string]bool{}
	for _, e := range arr(l6Arg(args, 4)) {
		lista[strings.ToUpper(strings.TrimSpace(advplrt.ToString(e)))] = true
	}
	var cols []advplrt.Value
	var virt, visu []advplrt.Value
	have := v.l4Cols("SX3")
	if have["X3_CAMPO"] && alias != "" {
		rows, err := v.l4Rows("SELECT * FROM SX3 WHERE RTRIM(X3_ARQUIVO) = ?"+notDel(have)+" ORDER BY X3_ORDEM", alias)
		if err != nil {
			return advplrt.Nil, l4Err("GdMontaHeader: %w", err)
		}
		for _, r := range rows {
			campo := strings.ToUpper(strings.TrimSpace(rowGet(r, "X3_CAMPO")))
			if lista[campo] != inverte { // na lista: fora; com lInverte, só os da lista
				continue
			}
			ctx := strings.TrimSpace(rowGet(r, "X3_CONTEXT"))
			if semVirt && ctx == "V" {
				continue
			}
			if !todos && checa && !l6UsoMarcado(rowGet(r, "X3_USADO")) {
				continue
			}
			cols = append(cols, l6HeaderCol(r))
			if ctx == "V" {
				virt = append(virt, advplrt.NewString(campo))
			}
			if strings.TrimSpace(rowGet(r, "X3_VISUAL")) == "V" {
				visu = append(visu, advplrt.NewString(campo))
			}
		}
		if len(cols) > 0 && !semVirt {
			for _, w := range [][2]string{{"Alias WT", "ALI_WT"}, {"Recno WT", "REC_WT"}} {
				pref := strings.TrimPrefix(alias, "S")
				if len(alias) != 3 || alias[0] != 'S' {
					pref = alias
				}
				campo := pref + "_" + w[1]
				tam, tipo := 3, "C"
				if w[1] == "REC_WT" {
					tam, tipo = 10, "N"
				}
				cols = append(cols, l6WTCol(w[0], campo, tam, tipo, alias))
				virt = append(virt, advplrt.NewString(campo))
				visu = append(visu, advplrt.NewString(campo))
			}
		}
	}
	v.gravaRefArg(0, advplrt.NewNumber(float64(len(cols))))
	v.gravaRefArg(1, advplrt.NewArray(virt))
	v.gravaRefArg(2, advplrt.NewArray(visu))
	return advplrt.NewArray(cols), nil
}

// l6BlankCol é o valor em branco de um item do aHeader.
func (v *VM) l6BlankCol(h *advplrt.ArrayValue, ini bool) (advplrt.Value, error) {
	campo := strings.ToUpper(strings.TrimSpace(advplrt.ToString(h.Elements[1])))
	alias := strings.TrimSpace(advplrt.ToString(h.Elements[8]))
	if strings.HasSuffix(campo, "_ALI_WT") {
		return advplrt.NewString(alias), nil
	}
	if strings.HasSuffix(campo, "_REC_WT") {
		return advplrt.NewNumber(0), nil
	}
	if _, ok, _ := v.sx3Campo1(campo); ok {
		return v.callNat("CRIAVAR", advplrt.NewString(campo), advplrt.NewBool(ini))
	}
	tam := int(advplrt.ToFloat(h.Elements[3]))
	switch strings.TrimSpace(advplrt.ToString(h.Elements[7])) {
	case "N":
		return advplrt.NewNumber(0), nil
	case "D":
		return v.callNat("CTOD", advplrt.NewString(""))
	case "L":
		return advplrt.False, nil
	case "M":
		return advplrt.NewString(""), nil
	}
	return advplrt.NewString(strings.Repeat(" ", tam)), nil
}

// GdMontaCols(@aHeader, @nUsado, @aVirt, @aVisu, [cAlias], [aNoFields],
// [@aRecnos], [cAliasPai], [cChave], [bWhile], [bSkip], [lDelet], [lPublic],
// [lIni], ...) -> aCols. Sem chave ou sem registros: uma linha em branco.
func (v *VM) l6GdMontaCols(args []advplrt.Value) (advplrt.Value, error) {
	hdr, ok := l6Arg(args, 0).(*advplrt.ArrayValue)
	if !ok {
		return advplrt.Nil, l4Err("GdMontaCols: aHeader inválido")
	}
	alias := strings.TrimSpace(getArgString(args, 4, ""))
	chave := getArgString(args, 8, "")
	ini := advplrt.IsNil(l6Arg(args, 13)) || advplrt.ToBool(l6Arg(args, 13))
	linhaBranco := func() (advplrt.Value, error) {
		row := make([]advplrt.Value, 0, len(hdr.Elements)+1)
		for _, e := range hdr.Elements {
			h, _ := e.(*advplrt.ArrayValue)
			if h == nil || len(h.Elements) < 9 {
				row = append(row, advplrt.Nil)
				continue
			}
			x, err := v.l6BlankCol(h, ini)
			if err != nil {
				return advplrt.Nil, err
			}
			row = append(row, x)
		}
		return advplrt.NewArray(append(row, advplrt.False)), nil
	}
	var cols []advplrt.Value
	var recs []advplrt.Value
	if alias != "" && strings.TrimSpace(chave) != "" && v.dbEngine != nil {
		err := v.inArea(alias, 1, func() error {
			achou, err := v.seekArea(chave)
			if err != nil || !achou {
				return err
			}
			for {
				if eof, err := v.callNat("EOF"); err != nil || advplrt.ToBool(eof) {
					return err
				}
				if b := l6Arg(args, 9); isBlock(b) {
					if ok, err := v.callBlockSync(b); err != nil || !advplrt.ToBool(ok) {
						return err
					}
				} else if expr := v.l6SixKey(alias, 1); expr == "" {
					return nil // sem o índice no SIX não há como saber o fim da chave
				} else if kv, err := v.evalMacroString(expr); err != nil || !strings.HasPrefix(advplrt.ToString(kv), chave) {
					return err
				}
				rec, _ := v.callNat("RECNO")
				row := make([]advplrt.Value, 0, len(hdr.Elements)+1)
				for _, e := range hdr.Elements {
					h, _ := e.(*advplrt.ArrayValue)
					if h == nil || len(h.Elements) < 9 {
						row = append(row, advplrt.Nil)
						continue
					}
					campo := strings.ToUpper(strings.TrimSpace(advplrt.ToString(h.Elements[1])))
					var x advplrt.Value
					var err error
					switch {
					case strings.HasSuffix(campo, "_ALI_WT"):
						x = advplrt.NewString(alias)
					case strings.HasSuffix(campo, "_REC_WT"):
						x = rec
					case strings.TrimSpace(advplrt.ToString(h.Elements[9])) == "V":
						x, err = v.l6BlankCol(h, ini)
					default:
						x, err = v.evalMacroString(alias + "->" + campo)
					}
					if err != nil {
						return err
					}
					row = append(row, x)
				}
				cols = append(cols, advplrt.NewArray(append(row, advplrt.False)))
				recs = append(recs, rec)
				if _, err := v.callNat("DBSKIP"); err != nil {
					return err
				}
			}
		})
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
	}
	if len(cols) == 0 {
		b, err := linhaBranco()
		if err != nil {
			return advplrt.Nil, err
		}
		cols = append(cols, b)
	}
	v.gravaRefArg(6, advplrt.NewArray(recs))
	return advplrt.NewArray(cols), nil
}

func (v *VM) registerLeva6DicC(n map[string]nativeFn) {
	n["GDMONTAHEADER"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.l6GdMontaHeader(args) }
	n["GDMONTACOLS"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.l6GdMontaCols(args) }
	// RunTrigger(nTipo, [nLinha], [bApos], [oObj], cCampo): só o 5º argumento
	// nomeia o campo (medido); nTipo 0 não faz nada.
	n["RUNTRIGGER"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.l6RunTrigger(args) }
	// EvalTrigger(): em lote não age (medido); depende da tela corrente.
	n["EVALTRIGGER"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
}

// l6RunTrigger roda os gatilhos (SX7) do campo, em ordem de sequência, sobre
// as variáveis de memória M-> (nTipo 1) ou a linha do aCols (nTipo 2).
func (v *VM) l6RunTrigger(args []advplrt.Value) (advplrt.Value, error) {
	tipo := int(advplrt.ToFloat(l6Arg(args, 0)))
	campo := strings.TrimRight(getArgString(args, 4, ""), " ")
	have := v.l4Cols("SX7")
	if tipo == 0 || campo == "" || !have["X7_CAMPO"] {
		return advplrt.Nil, nil
	}
	if r, ok := v.l6X3Row(campo, "X3_TRIGGER"); ok && have["X7_CAMPO"] && strings.TrimSpace(rowGet(r, "X3_TRIGGER")) != "" && !strings.EqualFold(strings.TrimSpace(rowGet(r, "X3_TRIGGER")), "S") {
		return advplrt.Nil, nil
	}
	rows, err := v.l4Rows("SELECT * FROM SX7 WHERE RTRIM(X7_CAMPO) = ?"+notDel(have)+" ORDER BY X7_SEQUENC", campo)
	if err != nil {
		return advplrt.Nil, catchable(l4Err("RunTrigger: %w", err))
	}
	for _, r := range rows {
		g := func(c string) string { return strings.TrimSpace(rowGet(r, c)) }
		if cond := g("X7_CONDIC"); cond != "" {
			ok, err := v.evalMacroString(cond)
			if err != nil {
				return advplrt.Nil, catchable(l4Err("RunTrigger: condição do gatilho %s/%s: %w", campo, g("X7_SEQUENC"), err))
			}
			if !advplrt.ToBool(ok) {
				continue
			}
		}
		var val advplrt.Value
		calc := func() error {
			x, err := v.evalMacroString(g("X7_REGRA"))
			val = x
			return err
		}
		if strings.EqualFold(g("X7_SEEK"), "S") && g("X7_ALIAS") != "" && v.dbEngine != nil {
			err = v.inArea(g("X7_ALIAS"), int(l4Num(g("X7_ORDEM"))), func() error {
				k, err := v.evalMacroString(g("X7_CHAVE"))
				if err != nil {
					return err
				}
				if _, err := v.seekArea(advplrt.ToString(k)); err != nil {
					return err
				}
				return calc()
			})
		} else {
			err = calc()
		}
		if err != nil {
			return advplrt.Nil, catchable(l4Err("RunTrigger: gatilho %s/%s: %w", campo, g("X7_SEQUENC"), err))
		}
		dest := strings.ToUpper(g("X7_CDOMIN"))
		if dest == "" {
			continue
		}
		if s, ok := val.(*advplrt.StringValue); ok {
			if t, ok := v.l6X3Row(dest, "X3_TAMANHO"); ok {
				val = advplrt.NewString(padR(s.Val, int(l4Num(rowGet(t, "X3_TAMANHO")))))
			}
		}
		if tipo == 2 {
			h, c := v.gdArrays(advplrt.Nil, advplrt.Nil)
			lin := v.gdLine(getArg(args, 1))
			if p := gdPos(h, dest); p > 0 && c != nil && lin >= 1 && lin <= len(c.Elements) {
				if row, ok := c.Elements[lin-1].(*advplrt.ArrayValue); ok && p <= len(row.Elements) {
					row.Elements[p-1] = val
				}
			}
			continue
		}
		v.setCallerPrivate(dest, val)
	}
	return advplrt.Nil, nil
}

// l6SixKey é a expressão de chave do índice (SIX) do alias.
func (v *VM) l6SixKey(alias string, ordem int) string {
	have := v.l4Cols("SIX")
	if !have["INDICE"] || !have["CHAVE"] {
		return ""
	}
	rows, err := v.l4Rows("SELECT CHAVE FROM SIX WHERE RTRIM(INDICE) = ? AND RTRIM(ORDEM) = ?"+notDel(have), strings.ToUpper(alias), l6Itoa(ordem))
	if err != nil || len(rows) == 0 {
		return ""
	}
	return strings.TrimSpace(rowGet(rows[0], "CHAVE"))
}
