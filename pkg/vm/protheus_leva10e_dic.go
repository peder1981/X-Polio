package vm

// Leva 10 (frente E) — dicionário de dados (SX2, SX3, SX6) e GetLastQuery.
// Tudo medido no AppServer 7.00.210324P; leitura pelo mesmo banco do programa.

import (
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l10eX2 lê as colunas do SX2 pela chave exata (o Protheus distingue caixa).
func (v *VM) l10eX2(alias string, cols ...string) (map[string]string, bool) {
	have := v.l4Cols("SX2")
	alias = strings.TrimRight(alias, " ")
	if !have["X2_CHAVE"] || alias == "" {
		return nil, false
	}
	var sel []string
	for _, c := range cols {
		if have[c] {
			sel = append(sel, c)
		}
	}
	if len(sel) == 0 {
		return nil, false
	}
	rows, err := v.l4Rows("SELECT "+strings.Join(sel, ", ")+" FROM SX2 WHERE RTRIM(X2_CHAVE) = ?"+notDel(have), alias)
	if err != nil || len(rows) == 0 {
		return nil, false
	}
	return rows[0], true
}

// l10eCbox acha a descrição da opção do X3_CBOX ("F=Cons.Final;L=...").
func (v *VM) l10eCbox(campo, valor string) string {
	r, ok := v.l6X3Row(campo, "X3_CBOX")
	if !ok {
		return ""
	}
	valor = strings.TrimRight(valor, " ")
	for _, op := range strings.Split(rowGet(r, "X3_CBOX"), ";") {
		if i := strings.IndexByte(op, '='); i >= 0 && strings.TrimRight(op[:i], " ") == valor && valor != "" {
			return op[i+1:]
		}
	}
	return ""
}

func (v *VM) registerLeva10eDic(n map[string]nativeFn) {
	str := advplrt.NewString
	nome := func(args []advplrt.Value) string { return advplrt.ToString(l10eDeref(args, 0)) }

	// TableIndic(cAlias): a chave dada abre alguma tabela do SX2 — vale como
	// prefixo, com caixa (medido: "S", "SB" e "" dão .T.; "sa1", "SA1 " e
	// "ZZ" dão .F.). Sem argumento texto o Protheus dá "DBSeek - data type
	// is not valid". Sem SX2 vale a tabela física.
	n["TABLEINDIC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a0 := l10eDeref(args, 0)
		if !l6IsStr(a0) {
			return advplrt.Nil, l10eErr("DBSeek - data type is not valid", 33)
		}
		p := advplrt.ToString(a0)
		have := v.l4Cols("SX2")
		if !have["X2_CHAVE"] {
			ok, err := v.aliasInDic(p)
			return advplrt.NewBool(ok), err
		}
		q := "SELECT X2_CHAVE FROM SX2 WHERE X2_CHAVE >= ?"
		args2 := []any{p}
		if p != "" {
			q += " AND X2_CHAVE < ?"
			args2 = append(args2, p[:len(p)-1]+string(rune(p[len(p)-1]+1)))
		}
		rows, err := v.l4Rows(q+notDel(have), args2...)
		if err != nil {
			return advplrt.Nil, err
		}
		for _, r := range rows {
			if strings.HasPrefix(rowGet(r, "X2_CHAVE"), p) {
				return advplrt.True, nil
			}
		}
		return advplrt.False, nil
	}
	n["EXISTESX2"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ok, err := v.aliasInDic(nome(args))
		return advplrt.NewBool(ok), err
	}
	// FWX2Nome/X2Path: X2_NOME (30) e X2_PATH (50) com o tamanho do campo.
	n["FWX2NOME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, ok := v.l10eX2(nome(args), "X2_NOME")
		if !ok {
			return str(""), nil
		}
		return str(padR(strings.TrimRight(rowGet(r, "X2_NOME"), " "), 30)), nil
	}
	n["X2PATH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, ok := v.l10eX2(nome(args), "X2_PATH")
		if !ok {
			return str(""), nil
		}
		return str(padR(strings.TrimRight(rowGet(r, "X2_PATH"), " "), 50)), nil
	}
	n["SX2MODO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, ok := v.l10eX2(nome(args), "X2_MODO")
		if !ok {
			return advplrt.Nil, l10eErr("Falta Registro no SX2 --> "+nome(args), 56)
		}
		return str(strings.TrimSpace(rowGet(r, "X2_MODO"))), nil
	}
	n["RETTABLENAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if ok, _ := v.aliasInDic(nome(args)); !ok {
			return str(""), nil
		}
		return v.callNat("RETSQLNAME", str(nome(args)))
	}
	// RetSqlCond(cAlias): filtro de filial e de registros apagados no formato
	// do Protheus (prefixo = alias sem o "S" inicial das tabelas de 3 letras).
	n["RETSQLCOND"] = func(args []advplrt.Value) (advplrt.Value, error) {
		al := strings.ToUpper(strings.TrimSpace(nome(args)))
		pre := al
		if len(al) == 3 && al[0] == 'S' {
			pre = al[1:]
		}
		fil := "  "
		if f, err := v.callNat("XFILIAL", str(al)); err == nil && advplrt.ToString(f) != "" {
			fil = advplrt.ToString(f)
		}
		return str(" " + pre + "_FILIAL = '" + fil + "' AND  " + al + ".D_E_L_E_T_ = ' ' "), nil
	}

	n["X3COMBO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return str(v.l10eCbox(nome(args), advplrt.ToString(l10eDeref(args, 1)))), nil
	}
	n["X3CBOXDESC"] = n["X3COMBO"]
	// TitSX3(cCampo): {título (12), descrição (25)}; campo fora do SX3 dá {}.
	n["TITSX3"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, ok := v.l6X3Row(nome(args), "X3_TITULO", "X3_DESCRIC")
		if !ok {
			return advplrt.NewArray(nil), nil
		}
		return advplrt.NewArray([]advplrt.Value{
			str(padR(strings.TrimRight(rowGet(r, "X3_TITULO"), " "), 12)),
			str(padR(strings.TrimRight(rowGet(r, "X3_DESCRIC"), " "), 25))}), nil
	}
	n["RETTITSX3"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, ok := v.l6X3Row(nome(args), "X3_TITULO")
		if !ok {
			return str(strings.Repeat(" ", 12)), nil
		}
		return str(padR(strings.TrimRight(rowGet(r, "X3_TITULO"), " "), 12)), nil
	}
	n["ALIASCPO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, ok := v.l6X3Row(nome(args), "X3_ARQUIVO")
		if !ok {
			return str(""), nil
		}
		return str(strings.TrimSpace(rowGet(r, "X3_ARQUIVO"))), nil
	}
	n["CPOUSADO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, ok := v.l6X3Row(nome(args), "X3_USADO")
		return advplrt.NewBool(ok && l6UsoMarcado(rowGet(r, "X3_USADO"))), nil
	}
	n["CPOOBRIGAT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, ok := v.l6X3Row(nome(args), "X3_RESERV", "X3_OBRIGAT")
		return advplrt.NewBool(ok && l6Obrigat(r)), nil
	}
	// X6Descric(cParametro): X6_DESCRIC com 50 posições. Parâmetro que não
	// existe devolve "" (o Protheus devolve a descrição de outro registro,
	// efeito do posicionamento, medido).
	n["X6DESCRIC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		have := v.l4Cols("SX6")
		if !have["X6_VAR"] || !have["X6_DESCRIC"] {
			return str(""), nil
		}
		rows, err := v.l4Rows("SELECT X6_DESCRIC FROM SX6 WHERE RTRIM(X6_VAR) = ?"+notDel(have), strings.TrimRight(nome(args), " "))
		if err != nil || len(rows) == 0 {
			return str(""), nil
		}
		return str(padR(strings.TrimRight(rowGet(rows[0], "X6_DESCRIC"), " "), 50)), nil
	}
}

// GetLastQuery(): {cAlias, cQuery, aParametros, lFlag, nSegundos} da última
// consulta aberta por BeginSql (medido: MPSysOpenQuery, TCGenQry e TCSqlExec
// não mexem nela). Sem consulta nenhuma devolve o mesmo desenho vazio.
func (v *VM) registerLeva10eLastQuery(n map[string]nativeFn) {
	if bs := n["__BEGINSQL"]; bs != nil {
		n["__BEGINSQL"] = func(args []advplrt.Value) (advplrt.Value, error) {
			ini := time.Now()
			r, err := bs(args)
			if err == nil {
				v.lastQuery = &l10eLast{alias: strings.TrimSpace(getArgString(args, 0, "")),
					query: getArgString(args, 1, ""), secs: l10eRound(time.Since(ini).Seconds(), 3)}
			}
			return r, err
		}
	}
	n["GETLASTQUERY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		l := v.lastQuery
		if l == nil {
			l = &l10eLast{}
		}
		return advplrt.NewArray([]advplrt.Value{advplrt.NewString(l.alias), advplrt.NewString(l.query),
			advplrt.NewArray(nil), advplrt.False, advplrt.NewNumber(l.secs)}), nil
	}
}
