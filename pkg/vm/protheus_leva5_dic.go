package vm

import (
	"regexp"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 5 — grupo dic: dicionário (SX3/SX5/SX6/SM0), filial/empresa e
// salvar/restaurar área.

var sqlOrderFn = regexp.MustCompile(`(?i)\b(?:DTOS|DTOC|STR|UPPER|SUBSTR)\(\s*([A-Za-z0-9_]+)[^)]*\)`)

func (v *VM) l5Sx3Row(campo string) (map[string]string, bool, error) {
	have := v.l4Cols("SX3")
	if !have["X3_CAMPO"] {
		return nil, false, nil
	}
	var sel []string
	for _, c := range []string{"X3_ARQUIVO", "X3_ORDEM", "X3_TIPO", "X3_TAMANHO", "X3_DECIMAL", "X3_TITULO",
		"X3_PICTURE", "X3_VALID", "X3_F3", "X3_NIVEL", "X3_OBRIGAT", "X3_BROWSE", "X3_CBOX", "X3_WHEN",
		"X3_FOLDER", "X3_TRIGGER"} {
		if have[c] {
			sel = append(sel, c)
		}
	}
	if len(sel) == 0 {
		return nil, false, nil
	}
	rows, err := v.l4Rows("SELECT "+strings.Join(sel, ", ")+" FROM SX3 WHERE RTRIM(X3_CAMPO) = ?"+notDel(have),
		strings.ToUpper(strings.TrimSpace(campo)))
	if err != nil {
		return nil, false, l4Err("SX3 %s: %w", campo, err)
	}
	if len(rows) == 0 {
		return nil, false, nil
	}
	return rows[0], true, nil
}

// l5Block monta {|| expr}; vazio vira {|| .T.}. Expressão inválida é erro:
// uma validação quebrada não pode passar a aceitar tudo.
func (v *VM) l5Block(expr string) (advplrt.Value, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		expr = ".T."
	}
	b, err := v.evalMacroString("{|| " + expr + "}")
	if err != nil {
		return advplrt.Nil, l4Err("AvSX3: expressão inválida no dicionário (%s): %v", expr, err)
	}
	return b, nil
}

func (v *VM) l5Avsx3(campo string) ([]advplrt.Value, error) {
	s, num := advplrt.NewString, func(f float64) advplrt.Value { return advplrt.NewNumber(f) }
	r, ok, err := v.l5Sx3Row(campo)
	if err != nil {
		return nil, catchable(err)
	}
	if !ok {
		vazio, _ := v.l5Block("")
		return []advplrt.Value{s("0"), s("C"), num(0), num(0), s("#Erro"), s(""), vazio,
			s(""), num(0), s(""), s(""), s(""), vazio, s(""), s("")}, nil
	}
	g := func(c string) string { return strings.TrimRight(rowGet(r, c), " ") }
	pic := g("X3_PICTURE")
	ini := ""
	if pic != "" { // ponytail: não medido no Protheus — posição 14 montada como Transform(ALIAS->CAMPO,'pict'); a origem real é desconhecida
		ini = "Transform(" + g("X3_ARQUIVO") + "->" + strings.ToUpper(strings.TrimSpace(campo)) + ",'" + pic + "')"
	}
	valid, err := v.l5Block(g("X3_VALID"))
	if err != nil {
		return nil, err
	}
	when, err := v.l5Block(g("X3_WHEN"))
	if err != nil {
		return nil, err
	}
	return []advplrt.Value{
		s(g("X3_ORDEM")), s(g("X3_TIPO")), num(l4Num(rowGet(r, "X3_TAMANHO"))), num(l4Num(rowGet(r, "X3_DECIMAL"))),
		s(g("X3_TITULO")), s(pic), valid,
		s(padR(g("X3_F3"), 6)), // ponytail: posições 8, 10, 11, 12, 13, 15 e 16 mapeadas por semelhança com os valores medidos (F3, OBRIGAT, BROWSE, CBOX, WHEN, FOLDER, TRIGGER)
		num(l4Num(rowGet(r, "X3_NIVEL"))), s(padR(g("X3_OBRIGAT"), 1)), s(g("X3_BROWSE")), s(g("X3_CBOX")),
		when, s(ini), s(g("X3_FOLDER")), s(padR(g("X3_TRIGGER"), 1)), s(g("X3_ARQUIVO")),
	}, nil
}

func (v *VM) l5Sm0Row(emp, fil string) (map[string]string, error) {
	fis := v.sm0Phys()
	if fis == "" {
		return nil, nil
	}
	have := v.l4Cols(fis)
	if !have["M0_CODFIL"] {
		return nil, nil
	}
	rows, err := v.l4Rows("SELECT M0_NOME, M0_FILIAL FROM "+fis+" WHERE RTRIM(M0_CODIGO) = ? AND RTRIM(M0_CODFIL) = ?"+notDel(have),
		strings.TrimSpace(emp), strings.TrimSpace(fil))
	if err != nil {
		return nil, l4Err("SM0: %v", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return rows[0], nil
}

func (v *VM) registerLeva5Dic(n map[string]nativeFn) {
	str := advplrt.NewString

	n["AVSX3"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, err := v.l5Avsx3(getArgString(args, 0, ""))
		if err != nil {
			return advplrt.Nil, err
		}
		if len(args) > 1 && !advplrt.IsNil(args[1]) {
			p := int(advplrt.ToFloat(args[1]))
			if p < 1 || p > len(a) {
				return advplrt.Nil, nil
			}
			return a[p-1], nil
		}
		return advplrt.NewArray(a), nil
	}

	// corrente lê o campo do registro corrente da área (a de alias fixo).
	corrente := func(alias, campo string, tam int) (advplrt.Value, error) {
		x, err := v.evalMacroString(alias + "->" + campo)
		if err != nil {
			return advplrt.Nil, err
		}
		if tam == 0 {
			return x, nil
		}
		t := padR(advplrt.ToString(x), tam)
		return str(t + strings.Repeat(" ", tam-len(t))), nil
	}
	n["X3TITULO"] = func(args []advplrt.Value) (advplrt.Value, error) { return corrente("SX3", "X3_TITULO", 12) }
	n["X3DESCRIC"] = func(args []advplrt.Value) (advplrt.Value, error) { return corrente("SX3", "X3_DESCRIC", 25) }
	n["X5DESCRI"] = func(args []advplrt.Value) (advplrt.Value, error) { return corrente("SX5", "X5_DESCRI", 0) }
	// X3Uso(cUsado): o X3_USADO tem 120 posições, 15 grupos de 8 ("x" marca o
	// início do grupo); o campo é usado quando o último grupo tem alguma
	// posição marcada além do "x" (regra medida nos 59 campos do SA1 no
	// Protheus). ponytail: o uso por módulo (nModulo) não é considerado; valor
	// curto (dicionário fora do padrão) vale .T. se não for vazio.
	n["X3USO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		u := getArgString(args, 0, "")
		if len(u) >= 120 {
			return advplrt.NewBool(strings.TrimSpace(u[113:120]) != ""), nil
		}
		return advplrt.NewBool(strings.TrimSpace(u) != ""), nil
	}

	n["TABELA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		have := v.l4Cols("SX5")
		if !have["X5_TABELA"] || !have["X5_CHAVE"] || !have["X5_DESCRI"] {
			return str(""), nil
		}
		fil, err := v.callNat("XFILIAL", str("SX5"))
		if err != nil {
			return advplrt.Nil, err
		}
		q, qa := "SELECT X5_DESCRI FROM SX5 WHERE RTRIM(X5_TABELA) = ? AND RTRIM(X5_CHAVE) = ?"+notDel(have), []any{
			strings.TrimSpace(getArgString(args, 0, "")), strings.TrimSpace(getArgString(args, 1, ""))}
		if have["X5_FILIAL"] {
			c, a := sqlEqTrim("X5_FILIAL", advplrt.ToString(fil))
			q += " AND " + c
			qa = append(qa, a...)
		}
		rows, err := v.l4Rows(q, qa...)
		if err != nil {
			return advplrt.Nil, l4Err("SX5: %w", err)
		}
		if len(rows) == 0 {
			return str(""), nil
		}
		return str(strings.TrimSpace(rowGet(rows[0], "X5_DESCRI"))), nil
	}

	n["MSDECIMAIS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		par := "MV_CENT"
		if m := int(advplrt.ToFloat(getArg(args, 0))); m > 1 {
			par += strings.TrimSpace(advplrt.ToString(advplrt.NewNumber(float64(m))))
		}
		x, ok, err := v.sx6Get(par)
		if err != nil || !ok {
			return advplrt.NewNumber(2), catchable(err)
		}
		return advplrt.NewNumber(l4Num(advplrt.ToString(x))), nil
	}

	n["FWSIZEFILIAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if have := v.l4Cols("SX3"); have["X3_CAMPO"] && have["X3_TAMANHO"] {
			rows, err := v.l4Rows("SELECT X3_TAMANHO FROM SX3 WHERE X3_CAMPO LIKE '%_FILIAL%'" + notDel(have))
			if err != nil {
				return advplrt.Nil, l4Err("FWSizeFilial: %v", err)
			}
			if len(rows) > 0 {
				return advplrt.NewNumber(l4Num(rowGet(rows[0], "X3_TAMANHO"))), nil
			}
		}
		// ponytail: não medido no Protheus — sem SX3 vale o padrão 2 medido
		return advplrt.NewNumber(2), nil
	}

	n["FWCODEMP"] = func(args []advplrt.Value) (advplrt.Value, error) { return str(v.dynStr("CEMPANT")), nil }
	n["FWFILIAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if a := getArgString(args, 0, ""); a != "" {
			r, err := v.callNat("XFILIAL", str(a))
			if err != nil {
				return r, err
			}
			// ponytail: não medido no Protheus — tabela compartilhada vem em brancos do tamanho da filial (medido "  ")
			f := advplrt.ToString(r)
			if strings.TrimSpace(f) == "" {
				sz, _ := v.callNat("FWSIZEFILIAL")
				f = strings.Repeat(" ", int(advplrt.ToFloat(sz)))
			}
			return str(f), nil
		}
		return str(v.dynStr("CFILANT")), nil
	}
	n["FWFILIALNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		emp, fil := getArgString(args, 0, v.dynStr("CEMPANT")), getArgString(args, 1, v.dynStr("CFILANT"))
		r, err := v.l5Sm0Row(emp, fil)
		if err != nil {
			return advplrt.Nil, err
		}
		if r == nil {
			return str(""), nil
		}
		nome, filial := strings.TrimSpace(rowGet(r, "M0_NOME")), strings.TrimSpace(rowGet(r, "M0_FILIAL"))
		// ponytail: nTipo 2 = "M0_NOME/M0_FILIAL" medido; os demais tipos devolvem M0_FILIAL (não medido)
		if int(advplrt.ToFloat(getArg(args, 2))) == 2 {
			return str(nome + "/" + filial), nil
		}
		return str(filial), nil
	}

	n["CONTAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cond := strings.TrimSpace(getArgString(args, 1, ""))
		if cond == "" {
			cond = ".T."
		}
		cnt := 0
		err := v.inArea(getArgString(args, 0, ""), 0, func() error {
			rec := v.dbEngine.RecNo()
			if _, err := v.callNat("DBGOTOP"); err != nil {
				return err
			}
			for {
				eof, err := v.callNat("EOF")
				if err != nil || advplrt.ToBool(eof) {
					if err != nil {
						return err
					}
					break
				}
				ok, err := v.evalMacroString(cond)
				if err != nil {
					return err
				}
				if advplrt.ToBool(ok) {
					cnt++
				}
				if _, err := v.callNat("DBSKIP"); err != nil {
					return err
				}
			}
			_, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(rec)))
			return err
		})
		return advplrt.NewNumber(float64(cnt)), err
	}

	n["SQLORDER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		// ponytail: não medido no Protheus — DTOS/STR/... em volta do campo são descartados
		k := sqlOrderFn.ReplaceAllString(getArgString(args, 0, ""), "$1")
		return str(strings.ReplaceAll(strings.ReplaceAll(k, " ", ""), "+", ",")), nil
	}

	n["SAVEORD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var als []string
		switch a := getArg(args, 0).(type) {
		case *advplrt.ArrayValue:
			for _, e := range a.Elements {
				als = append(als, advplrt.ToString(e))
			}
		default:
			if s := advplrt.ToString(a); s != "" && !advplrt.IsNil(a) {
				als = append(als, s)
			}
		}
		if len(als) == 0 {
			als = []string{v.currentAlias}
		}
		out := make([]advplrt.Value, 0, len(als))
		for _, al := range als {
			var ord advplrt.Value = advplrt.NewNumber(0)
			rec := 0
			err := v.inArea(al, 0, func() error {
				var err error
				if ord, err = v.callNat("INDEXORD"); err != nil {
					return err
				}
				rec = v.dbEngine.RecNo()
				return nil
			})
			if err != nil {
				return advplrt.Nil, err
			}
			out = append(out, advplrt.NewArray([]advplrt.Value{str(strings.ToUpper(strings.TrimSpace(al))), ord, advplrt.NewNumber(float64(rec))}))
		}
		return advplrt.NewArray(out), nil
	}
	n["RESTORD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, _ := getArg(args, 0).(*advplrt.ArrayValue)
		if a == nil {
			return advplrt.Nil, nil
		}
		for _, e := range a.Elements {
			it, _ := e.(*advplrt.ArrayValue)
			if it == nil || len(it.Elements) < 3 {
				continue
			}
			err := v.inArea(advplrt.ToString(it.Elements[0]), 0, func() error {
				if _, err := v.callNat("DBSETORDER", it.Elements[1]); err != nil {
					return err
				}
				_, err := v.callNat("DBGOTO", it.Elements[2])
				return err
			})
			if err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.Nil, nil
	}

	n["DBCLEARFIL"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.callNat("DBCLEARFILTER") }
	n["MSGOTO"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.callNat("DBGOTO", args...) }
}
