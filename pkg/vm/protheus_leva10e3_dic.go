package vm

import (
	"fmt"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 10, frente E3: dicionário (SX1/SX2/SX3/SX5 do banco), medido no
// AppServer 7.00.210324P (Docker P12, 23/12/2026).

type l10e3DicEstado struct {
	ultHlp   [3]advplrt.Value // FWGetUltHlp
	helpArr  advplrt.Value    // SetHelpArray
	lastPerg string           // SetLastPerg
	x3Uso    bool             // SetX3Uso
	tempSeq  int              // FWOpenTemp
	iniciado bool
}

func (v *VM) l10e3Dic() *l10e3DicEstado {
	if v.l10e3E().dic == nil {
		v.l10e3E().dic = &l10e3DicEstado{helpArr: advplrt.NewArray(nil)}
		v.l10e3E().dic.ultHlp = [3]advplrt.Value{advplrt.NewString(padR("", 10)), advplrt.NewArray(nil), advplrt.NewArray(nil)}
	}
	return v.l10e3E().dic
}

// l10e3NaArea roda fn com o alias selecionado e volta à área anterior.
func (v *VM) l10e3NaArea(alias string, fn func() (advplrt.Value, error)) (advplrt.Value, error) {
	ant, _ := v.callNat("SELECT")
	if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(alias)); err != nil {
		return advplrt.Nil, err
	}
	defer func() { _, _ = v.callNat("DBSELECTAREA", ant) }()
	return fn()
}

func (v *VM) l10e3Campo(nome string) (advplrt.Value, error) {
	p, err := v.callNat("FIELDPOS", advplrt.NewString(nome))
	if err != nil {
		return advplrt.Nil, err
	}
	if advplrt.ToFloat(p) == 0 {
		return v.blankField(nome)
	}
	return v.callNat("FIELDGET", p)
}

// l10e3Busca: DbSetOrder + DbSeek no alias; devolve o(s) campo(s) pedido(s)
// ou, sem campo, se achou.
func (v *VM) l10e3Busca(alias string, ordem advplrt.Value, chave string, campos advplrt.Value) (advplrt.Value, error) {
	return v.l10e3NaArea(alias, func() (advplrt.Value, error) {
		if advplrt.IsNil(ordem) {
			ordem = advplrt.NewNumber(1)
		}
		if _, err := v.callNat("DBSETORDER", ordem); err != nil {
			return advplrt.Nil, err
		}
		achou, err := v.callNat("DBSEEK", advplrt.NewString(chave))
		if err != nil {
			return advplrt.Nil, err
		}
		um := func(c string) (advplrt.Value, error) {
			if !advplrt.ToBool(achou) {
				return v.blankField(c)
			}
			return v.l10e3Campo(c)
		}
		switch c := advplrt.Deref(campos).(type) {
		case *advplrt.StringValue:
			return um(c.Val)
		case *advplrt.ArrayValue:
			out := make([]advplrt.Value, len(c.Elements))
			for i, e := range c.Elements {
				if out[i], err = um(advplrt.ToString(e)); err != nil {
					return advplrt.Nil, err
				}
			}
			return advplrt.NewArray(out), nil
		}
		return achou, nil
	})
}

// l10e3Opcoes: as opções do X3_CBOX ("F=Fisica;J=Juridica").
func (v *VM) l10e3Opcoes(campo string) ([]string, bool) {
	r, ok := v.l6X3Row(campo, "X3_CBOX", "X3_TITULO")
	if !ok {
		return nil, false
	}
	var op []string
	for _, o := range strings.Split(rowGet(r, "X3_CBOX"), ";") {
		if strings.TrimSpace(o) != "" {
			op = append(op, o)
		}
	}
	return op, true
}

func l10e3MaiorLen(s []string) int {
	m := 0
	for _, x := range s {
		m = max(m, len(x))
	}
	return m
}

// l10e3X3Reserv: X3_RESERV gravado compacto. 1 byte: "x" + 7 bits do
// byte>>1 + "x" + bit 0 + 6 espaços; 2 bytes: os 7 bits baixos de cada um;
// outro tamanho volta igual (medido nos 256 bytes e em pares).
func l10e3X3Reserv(b []byte) string {
	bits := func(n byte, k int) string {
		s := make([]byte, k)
		for i := 0; i < k; i++ {
			s[i] = ' '
			if n>>(k-1-i)&1 == 1 {
				s[i] = 'x'
			}
		}
		return string(s)
	}
	switch len(b) {
	case 1:
		return "x" + bits(b[0]>>1, 7) + "x" + bits(b[0]&1, 1) + "      "
	case 2:
		return bits(b[0]&0x7f, 7) + bits(b[1]&0x7f, 7)
	}
	return string(b)
}

func (v *VM) registerLeva10e3Dic(n map[string]nativeFn) {
	str := func(s string) (advplrt.Value, error) { return advplrt.NewString(s), nil }
	nada := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	verdade := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	errDBSeek := func() error { return l10eErr("DBSeek - data type is not valid", 33) }

	for _, nome := range []string{"CHECKHLP", "DELCRIATRAB", "WRITESX2"} {
		n[nome] = nada
	}
	for _, nome := range []string{"DELTABTMP", "FWOPENXX1", "TCSETDUMMY"} {
		n[nome] = verdade
	}
	n["EXIBEHELP"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	n["INDEXEXT"] = func(args []advplrt.Value) (advplrt.Value, error) { return str("") }
	n["RETEXTHLP"] = func(args []advplrt.Value) (advplrt.Value, error) { return str(".HLP") }
	n["RETHLPFILE"] = func(args []advplrt.Value) (advplrt.Value, error) { return str("SIGAHLP.HLP") }
	n["X31DRIVER"] = func(args []advplrt.Value) (advplrt.Value, error) { return str("TOPCONN") }
	n["OPENSX2EXCL"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, l10e3Mismatch("+=") }
	// SearchIDXS(...,@aResult): sem índice de busca no X-Polio; aResult {} (medido).
	n["SEARCHIDXS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.gravaRefArg(3, advplrt.NewArray([]advplrt.Value{}))
		return advplrt.Nil, nil
	}
	// TCSysExe(cCmd): 0 (medido também com comando inválido); não executa.
	n["TCSYSEXE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10eArgErr(0, "C", getArg(args, 0), "TCSysExe")
		}
		return advplrt.NewNumber(0), nil
	}
	n["X3RESERV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		return str(l10e3X3Reserv(l10e3Bytes(s)))
	}
	// FDelSX1(cGrupo[, cPergunta, cOrdem]): apaga as perguntas do grupo; .F. se
	// não havia nenhuma (medido). ponytail: o caminho com perguntas não foi medido.
	n["FDELSX1"] = func(args []advplrt.Value) (advplrt.Value, error) {
		g, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10e3Mismatch("+")
		}
		have := v.l4Cols("SX1")
		if !have["X1_GRUPO"] {
			return advplrt.False, nil
		}
		q, qa := "RTRIM(X1_GRUPO) = ?", []any{strings.TrimRight(g, " ")}
		if o, ok := l10e3Str(args, 2); ok && have["X1_ORDEM"] {
			q, qa = q+" AND X1_ORDEM = ?", append(qa, o)
		}
		rows, err := v.l4Rows("SELECT X1_GRUPO FROM SX1 WHERE "+q+notDel(have), qa...)
		if err != nil || len(rows) == 0 {
			return advplrt.False, err
		}
		eng, ok := v.tcSQLEngine()
		if !ok {
			return advplrt.False, nil
		}
		if have["D_E_L_E_T_"] {
			err = eng.Exec("UPDATE SX1 SET D_E_L_E_T_ = '*' WHERE "+q, qa...)
		} else {
			err = eng.Exec("DELETE FROM SX1 WHERE "+q, qa...)
		}
		return advplrt.NewBool(err == nil), err
	}
	// Help guarda {ID(10), {problema}, {solução}} para FWGetUltHlp.
	if help := n["HELP"]; help != nil {
		n["HELP"] = func(args []advplrt.Value) (advplrt.Value, error) {
			linhas := func(x advplrt.Value) advplrt.Value {
				switch y := advplrt.Deref(x).(type) {
				case *advplrt.ArrayValue:
					return advplrt.NewArray(append([]advplrt.Value{}, y.Elements...))
				case *advplrt.StringValue:
					return advplrt.NewArray([]advplrt.Value{y})
				}
				return advplrt.NewArray([]advplrt.Value{advplrt.NewString("")})
			}
			d := v.l10e3Dic()
			d.ultHlp = [3]advplrt.Value{advplrt.NewString(padR(strings.TrimSpace(getArgString(args, 2, "")), 10)), linhas(getArg(args, 4)), linhas(getArg(args, 12))}
			return help(args)
		}
	}
	n["FWGETULTHLP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d := v.l10e3Dic()
		return advplrt.NewArray([]advplrt.Value{d.ultHlp[0], d.ultHlp[1], d.ultHlp[2]}), nil
	}
	n["SETHELPARRAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d := v.l10e3Dic()
		ant := d.helpArr
		if a, ok := l10eDeref(args, 0).(*advplrt.ArrayValue); ok {
			d.helpArr = a
		}
		return ant, nil
	}
	// SetLastPerg([cPerg]): devolve a anterior; Pergunte grava a sua (10 posições).
	n["SETLASTPERG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d := v.l10e3Dic()
		ant := d.lastPerg
		if s, ok := l10e3Str(args, 0); ok {
			d.lastPerg = s
		}
		return str(ant)
	}
	if perg := n["PERGUNTE"]; perg != nil {
		n["PERGUNTE"] = func(args []advplrt.Value) (advplrt.Value, error) {
			if s, ok := l10e3Str(args, 0); ok {
				v.l10e3Dic().lastPerg = padR(strings.TrimRight(s, " "), 10)
			}
			return perg(args)
		}
	}
	n["SETX3USO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d := v.l10e3Dic()
		ant := d.x3Uso
		if b, ok := l10eDeref(args, 0).(*advplrt.BoolValue); ok {
			d.x3Uso = b.Val
		}
		return advplrt.NewBool(ant), nil
	}
	n["FWCLOSETEMP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if a, ok := l10e3Str(args, 0); ok {
			if s, _ := v.callNat("SELECT", advplrt.NewString(a)); advplrt.ToFloat(s) > 0 {
				_, _ = v.l10e3NaArea(a, func() (advplrt.Value, error) { return v.callNat("DBCLOSEAREA") })
			}
		}
		return advplrt.True, nil
	}
	// FWOpenTemp(cAlias, aStru): cria a tabela temporária, abre com o alias e
	// devolve o nome físico (medido "SC001000" na primeira).
	n["FWOPENTEMP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10eDeref(args, 1).(*advplrt.ArrayValue); !ok {
			return advplrt.Nil, l10eArgErr(1, "A", getArg(args, 1), "dbcreate")
		}
		d := v.l10e3Dic()
		d.tempSeq++
		fis := fmt.Sprintf("SC%03d000", d.tempSeq)
		if _, err := v.callNat("DBCREATE", advplrt.NewString(fis), l10eDeref(args, 1), advplrt.NewString("TOPCONN")); err != nil {
			return advplrt.Nil, err
		}
		alias := strings.TrimSpace(getArgString(args, 0, fis))
		if _, err := v.callNat("DBUSEAREA", advplrt.True, advplrt.NewString("TOPCONN"), advplrt.NewString(fis), advplrt.NewString(alias), advplrt.False, advplrt.False); err != nil {
			return advplrt.Nil, err
		}
		return str(fis)
	}
	// MSOpenTemp(cArq, aStru, @cArq): cria e abre com o alias cArq; .T.
	n["MSOPENTEMP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "C", getArg(args, 0), "dbcreate")
		}
		if _, err := v.callNat("DBCREATE", advplrt.NewString(a), l10eDeref(args, 1), advplrt.NewString("TOPCONN")); err != nil {
			return advplrt.Nil, err
		}
		if _, err := v.callNat("DBUSEAREA", advplrt.True, advplrt.NewString("TOPCONN"), advplrt.NewString(a), advplrt.NewString(a), advplrt.False, advplrt.False); err != nil {
			return advplrt.Nil, err
		}
		v.gravaRefArg(2, advplrt.NewString(a))
		return advplrt.True, nil
	}
	n["MSCLOSETEMP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "C", getArg(args, 0), "upper")
		}
		if s, _ := v.callNat("SELECT", advplrt.NewString(a)); advplrt.ToFloat(s) > 0 {
			_, _ = v.l10e3NaArea(a, func() (advplrt.Value, error) { return v.callNat("DBCLOSEAREA") })
		}
		if f, ok := l10e3Str(args, 1); ok {
			_, _ = v.callNat("TCDELFILE", advplrt.NewString(f))
		}
		return advplrt.Nil, nil
	}
	// FWDBCreate(cNome, aStru, cDriver, lAutoRecno): AutoRecno só no TOPCONN.
	n["FWDBCREATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10eArgErr(0, "C", getArg(args, 0), "dbcreate")
		}
		drv := strings.ToUpper(strings.TrimSpace(getArgString(args, 2, "TOPCONN")))
		if advplrt.ToBool(l10eDeref(args, 3)) && drv != "TOPCONN" {
			return advplrt.Nil, l10eErr("AutoRecno só disponível para driver TOPCONN! cDriver:"+drv, 56)
		}
		return v.callNat("DBCREATE", l10eDeref(args, 0), l10eDeref(args, 1), advplrt.NewString(drv))
	}
	// X31IndErase(cAlias, cArq, cDriver): os índices do TOPCONN vivem no banco
	// e são recriados pelo X31UpdTable; aqui não há o que apagar.
	n["X31INDERASE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10eArgErr(0, "C", getArg(args, 0), "upper")
		}
		return advplrt.Nil, nil
	}
	n["GETMEMVAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, _ := l10e3Str(args, 0)
		if x, ok := v.dynEnv[strings.ToUpper(strings.TrimSpace(s))]; ok {
			return x, nil
		}
		return advplrt.Nil, nil
	}
	// SetMemVar(cCampo, x[, lCria]): só cria a variável com lCria .T. (medido).
	n["SETMEMVAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, _ := l10e3Str(args, 0)
		k := strings.ToUpper(strings.TrimSpace(s))
		x := l10eDeref(args, 1)
		if _, ok := v.dynEnv[k]; ok || advplrt.ToBool(l10eDeref(args, 2)) {
			v.dynEnv[k] = x
		}
		return x, nil
	}
	// MontaCombo(cCampo, @cTitulo): {{.F., opção, chave, descrição}...} + linha em branco.
	n["MONTACOMBO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c, _ := l10e3Str(args, 0)
		r, ok := v.l6X3Row(c, "X3_CBOX", "X3_TITULO")
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "C", advplrt.Nil, "substr")
		}
		v.gravaRefArg(1, advplrt.NewString(rowGet(r, "X3_TITULO")))
		op, _ := v.l10e3Opcoes(c)
		if len(op) == 0 {
			return advplrt.Nil, l10eErr("array out of bounds ( 1 of 0 ) ", 2)
		}
		var chaves, descs []string
		for _, o := range op {
			k, d, _ := strings.Cut(o, "=")
			chaves, descs = append(chaves, k), append(descs, d)
		}
		md, mo, mk := l10e3MaiorLen(descs), l10e3MaiorLen(op), l10e3MaiorLen(chaves)
		out := []advplrt.Value{}
		for i, o := range op {
			out = append(out, advplrt.NewArray([]advplrt.Value{advplrt.False, advplrt.NewString(o), advplrt.NewString(chaves[i]), advplrt.NewString(padR(descs[i], md))}))
		}
		out = append(out, advplrt.NewArray([]advplrt.Value{advplrt.False, advplrt.NewString(padR("", mo)), advplrt.NewString(padR("", mk)), advplrt.NewString(padR("", md))}))
		return advplrt.NewArray(out), nil
	}
	n["SX3BOX2ARR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10eErr("variable is not array - Type ["+l10eType(l10eDeref(args, 0))+"]", 33)
		}
		op, _ := v.l10e3Opcoes(c)
		out := []advplrt.Value{}
		for _, o := range op {
			out = append(out, advplrt.NewString(o))
		}
		if len(op) > 0 {
			out = append(out, advplrt.NewString(padR("", l10e3MaiorLen(op))))
		}
		return advplrt.NewArray(out), nil
	}
	// PosAlias(cAlias, cChave, cFilial, cCampo|aCampos[, nOrdem]): busca filial+chave.
	n["POSALIAS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, errDBSeek()
		}
		fil, ok := l10e3Str(args, 2)
		if !ok { // sem filial: xFilial do alias (medido: achou sem ela)
			f, err := v.callNat("XFILIAL", advplrt.NewString(a))
			if err != nil {
				return advplrt.Nil, err
			}
			fil = advplrt.ToString(f)
		}
		return v.l10e3Busca(a, l10eDeref(args, 4), fil+getArgString(args, 1, ""), l10eDeref(args, 3))
	}
	// RetField(cAlias, nOrdem, cChave, cCampo): campo em array não vale.
	n["RETFIELD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l10e3Str(args, 0)
		ch, ok2 := l10e3Str(args, 2)
		if !ok || !ok2 {
			return advplrt.Nil, errDBSeek()
		}
		c, ok := l10e3Str(args, 3)
		if !ok {
			return advplrt.Nil, l10eErr("invalid expression type on macro", 33)
		}
		return v.l10e3Busca(a, l10eDeref(args, 1), ch, advplrt.NewString(c))
	}
	// RetPergLog(aLog, cPerg): acrescenta "pergunta(30) resposta" de cada X1.
	// Resposta do combo: X1_DEF0{X1_PRESEL}; das demais, X1_CNT01.
	// ponytail: só perguntas de combo foram medidas.
	n["RETPERGLOG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l10eDeref(args, 0).(*advplrt.ArrayValue)
		g, ok2 := l10e3Str(args, 1)
		if !ok || !ok2 {
			return advplrt.Nil, errDBSeek()
		}
		have := v.l4Cols("SX1")
		if !have["X1_GRUPO"] {
			return advplrt.Nil, nil
		}
		sel := []string{"X1_PERGUNT"}
		for _, c := range []string{"X1_GSC", "X1_PRESEL", "X1_DEF01", "X1_DEF02", "X1_DEF03", "X1_DEF04", "X1_DEF05", "X1_CNT01"} {
			if have[c] {
				sel = append(sel, c)
			}
		}
		rows, err := v.l4Rows("SELECT "+strings.Join(sel, ", ")+" FROM SX1 WHERE RTRIM(X1_GRUPO) = ?"+notDel(have)+" ORDER BY X1_ORDEM", strings.TrimRight(g, " "))
		if err != nil {
			return advplrt.Nil, err
		}
		for _, r := range rows {
			resp := rowGet(r, "X1_CNT01")
			if strings.TrimSpace(rowGet(r, "X1_GSC")) == "C" {
				resp = rowGet(r, fmt.Sprintf("X1_DEF%02d", int(valPrefixo(rowGet(r, "X1_PRESEL")))))
			}
			a.Elements = append(a.Elements, advplrt.NewString(padR(rowGet(r, "X1_PERGUNT"), 30)+" "+strings.TrimSpace(resp)))
		}
		return advplrt.Nil, nil
	}
	n["TAMSX1"] = func(args []advplrt.Value) (advplrt.Value, error) {
		g, ok := l10e3Str(args, 0)
		o, ok2 := l10e3Str(args, 1)
		have := v.l4Cols("SX1")
		if !ok || !ok2 || !have["X1_TAMANHO"] {
			return advplrt.NewArray([]advplrt.Value{}), nil
		}
		rows, err := v.l4Rows("SELECT X1_TAMANHO, X1_DECIMAL FROM SX1 WHERE RTRIM(X1_GRUPO) = ? AND X1_ORDEM = ?"+notDel(have), strings.TrimRight(g, " "), o)
		if err != nil || len(rows) == 0 {
			return advplrt.NewArray([]advplrt.Value{}), err
		}
		return advplrt.NewArray([]advplrt.Value{advplrt.NewNumber(valPrefixo(rowGet(rows[0], "X1_TAMANHO"))), advplrt.NewNumber(valPrefixo(rowGet(rows[0], "X1_DECIMAL")))}), nil
	}
	for i := 1; i <= 5; i++ {
		campo := fmt.Sprintf("SX1->X1_DEF%02d", i)
		n[fmt.Sprintf("X1DEF%02d", i)] = func(args []advplrt.Value) (advplrt.Value, error) { return v.evalMacroString(campo) }
	}
	// Sx2ChkModo(cAlias, , l, @cModo): .T.; cModo " " com o alias no SX2 e ""
	// sem (medido; nenhuma coluna do SX2 explica o " ").
	n["SX2CHKMODO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, _ := l10e3Str(args, 0)
		tem, _ := v.aliasInDic(a)
		m := ""
		if tem {
			m = " "
		}
		v.gravaRefArg(3, advplrt.NewString(m))
		return advplrt.True, nil
	}
	n["SX2CHKTABLE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, _ := l10e3Str(args, 0)
		tem, err := v.aliasInDic(a)
		return advplrt.NewBool(tem), err
	}
	n["X2MODACESS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10e3Mismatch("+")
		}
		r, ok := v.l10eX2(strings.ToUpper(a), "X2_MODO")
		if !ok {
			return advplrt.Nil, l10eErr("array out of bounds ( 1 of 0 ) ", 2)
		}
		return str(rowGet(r, "X2_MODO"))
	}
	// FWCalcStruct(oModelCalc): estrutura de view com os campos do AddCalc.
	n["FWLOADBYALIAS"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.l10e3LoadByAlias(args) }
	n["FWCALCSTRUCT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o, ok := l10eDeref(args, 0).(*advplrt.ObjectValue)
		if !ok {
			return advplrt.Nil, l10eFrameErr(0, "oModelCalc", "O", l10eDeref(args, 0))
		}
		if s, ok := o.Native.(*mvcSub); !ok || len(s.Calc) == 0 {
			return advplrt.Nil, l10eErr("argumento #0, parâmetrooModelCalcerro, classe prevista FWFORMCALC", 56)
		}
		st := &mvcStruct{Kind: 2}
		if s, ok := o.Native.(*mvcSub); ok && s.St != nil {
			st.Fields = append(st.Fields, s.St.Fields...)
		}
		return newMvcStructObject(st), nil
	}
}

// l10e3LoadByAlias: FwLoadByAlias(oModel, cAlias, cAliasReal, cCampoRecno,
// lCopia, lTodos). Lê o alias aberto (consulta) do registro corrente ao fim,
// pegando os campos da estrutura do submodelo pelo nome (campo ausente fica em
// branco). Grid: {{nRecno, {valores}}, ...}; formulário: {{valores}, nRecno}
// do primeiro registro. Sem cCampoRecno, o Recno() do alias (medido em
// consulta de dois registros com R_E_C_N_O_ 1 e 2).
func (v *VM) l10e3LoadByAlias(args []advplrt.Value) (advplrt.Value, error) {
	o, ok := l10eDeref(args, 0).(*advplrt.ObjectValue)
	if !ok {
		return advplrt.Nil, l10eFrameErr(0, "oObj", "O", l10eDeref(args, 0))
	}
	vazio := advplrt.NewArray([]advplrt.Value{})
	sub, _ := o.Native.(*mvcSub)
	alias, ok := l10e3Str(args, 1)
	if sub == nil || sub.St == nil || !ok || strings.TrimSpace(alias) == "" {
		return vazio, nil
	}
	ant, _ := v.callNat("SELECT")
	if _, err := v.callNat("DBSELECTAREA", advplrt.NewString(alias)); err != nil {
		return advplrt.Nil, err
	}
	defer func() { _, _ = v.callNat("DBSELECTAREA", ant) }()
	pos := func(campo string) int {
		r, _ := v.callNat("FIELDPOS", advplrt.NewString(campo))
		return int(advplrt.ToFloat(r))
	}
	posRec := 0
	if c, _ := l10e3Str(args, 3); strings.TrimSpace(c) != "" {
		posRec = pos(strings.TrimSpace(c))
	}
	ps := make([]int, len(sub.St.Fields))
	for i, f := range sub.St.Fields {
		ps[i] = pos(f.ID)
	}
	var out []advplrt.Value
	for i := 0; i < 1<<24; i++ {
		e, err := v.callNat("EOF")
		if err != nil || advplrt.ToBool(e) {
			break
		}
		vals := make([]advplrt.Value, len(ps))
		for k, p := range ps {
			if p > 0 {
				vals[k], _ = v.callNat("FIELDGET", advplrt.NewNumber(float64(p)))
			} else {
				vals[k] = mvcBlank(sub.St.Fields[k])
			}
		}
		var rec advplrt.Value
		if posRec > 0 {
			rec, _ = v.callNat("FIELDGET", advplrt.NewNumber(float64(posRec)))
		} else {
			rec, _ = v.callNat("RECNO")
		}
		if !sub.Grid {
			return advplrt.NewArray([]advplrt.Value{advplrt.NewArray(vals), rec}), nil
		}
		out = append(out, advplrt.NewArray([]advplrt.Value{rec, advplrt.NewArray(vals)}))
		if _, err := v.callNat("DBSKIP"); err != nil {
			return advplrt.Nil, err
		}
	}
	if out == nil {
		return vazio, nil
	}
	return advplrt.NewArray(out), nil
}
