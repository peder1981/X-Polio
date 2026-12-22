package vm

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6b, grupo dicsis: dicionário, usuário/senha e utilitários de sistema.
// Comportamento medido no Protheus real (sondas XP6DS1..XP6DSA); o código dessas
// funções vive no RPO e o TDN não as documenta.

// l6dsEncript reproduz PswEncript: inverte a ordem dos bytes e desloca cada
// byte de 14..255 de forma cíclica (242 valores); 0..13 ficam como estão.
// Sem opção (ou 0) o deslocamento é 120; com qualquer opção diferente de 0, 122
// (por isso as duas operações são inversas: 120+122 = 242).
func l6dsEncript(s string, desloc int) string {
	out := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		b := int(s[len(s)-1-i])
		if b >= 14 {
			b = 14 + (b-14+desloc)%242
		}
		out[i] = byte(b)
	}
	return string(out)
}

func l6dsIsString(x advplrt.Value) bool {
	_, ok := x.(*advplrt.StringValue)
	return ok
}

func (v *VM) registerLeva6bDicsis(n map[string]nativeFn) {
	str := advplrt.NewString
	var noMV advplrt.Value = advplrt.False
	thisMark := ""

	n["PSWENCRIPT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := getArg(args, 0)
		if !l6dsIsString(x) {
			return advplrt.Nil, advplrt.NewError("argument error in function Len()")
		}
		desloc := 120
		if o := getArg(args, 1); !advplrt.IsNil(o) {
			if _, ok := o.(*advplrt.NumberValue); !ok {
				return advplrt.Nil, advplrt.NewError("type mismatch on compare")
			}
			if advplrt.ToFloat(o) != 0 {
				desloc = 122
			}
		}
		return str(l6dsEncript(advplrt.ToString(x), desloc)), nil
	}

	// Zero: medido, devolve 0 para qualquer argumento.
	n["ZERO"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewNumber(0), nil }
	n["FWHASMVC"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	n["SETAPILHA"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["GETMARKBROW"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["THISINV"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	// MakeAdvplExpr: medido Nil para qualquer entrada, sem erro; o efeito
	// colateral (variáveis MV_PAR) não foi medido.
	n["MAKEADVPLEXPR"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }

	// ThisMark([cMarca]): sem argumento devolve a marca; com texto a grava;
	// com outro tipo a zera ("").
	n["THISMARK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x := getArg(args, 0); !advplrt.IsNil(x) {
			thisMark = ""
			if l6dsIsString(x) {
				thisMark = advplrt.ToString(x)
			}
		}
		return str(thisMark), nil
	}

	// __Ap5NoMV([xNovo]): devolve o valor anterior; grava xNovo se informado.
	n["__AP5NOMV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ant := noMV
		if x := getArg(args, 0); !advplrt.IsNil(x) {
			noMV = x
		}
		return ant, nil
	}

	// EasyEntryPoint(cNome): existe o ponto de entrada U_<nome> (ExistBlock);
	// nome em branco vale .T.; não-texto é erro.
	n["EASYENTRYPOINT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := getArg(args, 0)
		if !l6dsIsString(x) {
			return advplrt.Nil, advplrt.NewError("Chamada invalida do EasyBuffers - Chave do tipo C - EASYENTRYPOINT - 14179")
		}
		if strings.TrimSpace(advplrt.ToString(x)) == "" {
			return advplrt.True, nil
		}
		return v.callNat("EXISTBLOCK", x)
	}

	// ValidAll(oObj): medido em job com objeto sem controles -> .T.; sem objeto é erro.
	n["VALIDALL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := getArg(args, 0).(*advplrt.ObjectValue); !ok {
			return advplrt.Nil, advplrt.NewError("variable is not an object")
		}
		return advplrt.True, nil
	}

	// MsgDbg(aMsg): em job devolve Nil; só aceita array.
	n["MSGDBG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := getArg(args, 0)
		if _, ok := x.(*advplrt.ArrayValue); !ok {
			if l6dsIsString(x) {
				return advplrt.Nil, advplrt.NewError("variable is not array - Type [C]")
			}
			return advplrt.Nil, advplrt.NewError("argument error in function Len()")
		}
		return advplrt.Nil, nil
	}

	// Ap5GetHelp(cCampo): o texto vem do repositório de helps do RPO, que o
	// X-Polio não tem; devolve "" (como o Protheus faz com chave inexistente).
	n["AP5GETHELP"] = func(args []advplrt.Value) (advplrt.Value, error) { return str(""), nil }

	idioma := func(pt, es, en string) string {
		r, _ := v.callNat("FWRETIDIOM")
		switch s := strings.ToLower(advplrt.ToString(r)); {
		case strings.HasPrefix(s, "es"):
			return es
		case strings.HasPrefix(s, "en"):
			return en
		}
		return pt
	}
	corrente := func(alias, campo string, tam int) (advplrt.Value, error) {
		x, err := v.evalMacroString(alias + "->" + campo)
		if err != nil {
			return advplrt.Nil, err
		}
		t := advplrt.ToString(x)
		if len(t) < tam {
			t += strings.Repeat(" ", tam-len(t))
		}
		return str(t), nil
	}
	// SIXDescricao(): descrição do índice corrente do SIX no idioma (70 posições).
	n["SIXDESCRICAO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return corrente("SIX", idioma("DESCRICAO", "DESCSPA", "DESCENG"), 70)
	}
	// X1Pergunt(): pergunta corrente do SX1 no idioma (30 posições).
	n["X1PERGUNT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return corrente("SX1", idioma("X1_PERGUNT", "X1_PERSPA", "X1_PERENG"), 30)
	}

	// FWLoadBrw(cFonte): executa a Static BrowseDef do fonte; Nil se não tem.
	n["FWLOADBRW"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if k := v.resolveDef(getArgString(args, 0, ""), "BROWSEDEF"); k != "" {
			r, err := v.callFuncSync(k)
			return r, catchable(err)
		}
		return advplrt.Nil, nil
	}

	// FWFilName(cEmp, cFil): M0_FILIAL (sem espaços) da empresa exata e filial
	// por prefixo; "" se não achar. Os dois parâmetros são obrigatoriamente texto.
	n["FWFILNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		for i, nome := range []string{"cEmp", "cFil"} {
			if !l6dsIsString(getArg(args, i)) {
				return advplrt.Nil, advplrt.NewError("argumento #" + string(rune('0'+i)) + " , parâmetro " + nome + " erro, previsto C")
			}
		}
		emp := strings.TrimSpace(getArgString(args, 0, ""))
		fil := strings.TrimSpace(getArgString(args, 1, ""))
		have := v.l4Cols("SM0")
		if !have["M0_FILIAL"] {
			return str(""), nil
		}
		order := ""
		if have["R_E_C_N_O_"] {
			order = " ORDER BY R_E_C_N_O_"
		}
		rows, err := v.l4Rows("SELECT M0_FILIAL FROM SM0 WHERE RTRIM(M0_CODIGO) = ? AND M0_CODFIL LIKE ?"+notDel(have)+order,
			emp, fil+"%")
		if err != nil || len(rows) == 0 {
			return str(""), nil
		}
		return str(strings.TrimSpace(rowGet(rows[0], "M0_FILIAL"))), nil
	}

	// PswAdmin(cLogin, cSenha, cID): 0 administrador, 1 não administrador,
	// 2 usuário inexistente. Por ID: administrador é o 000000 ou quem está no
	// grupo 000000. Sem ID não há como conferir a senha: 2. Com ID, login e
	// senha são ignorados (medido: senha errada, vazia, login vazio ou
	// inexistente com ID 000000 dão 0).
	n["PSWADMIN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		num := func(f float64) (advplrt.Value, error) { return advplrt.NewNumber(f), nil }
		x := getArg(args, 2)
		if advplrt.IsNil(x) && len(args) < 3 {
			if !l6dsIsString(getArg(args, 0)) {
				return advplrt.Nil, advplrt.NewError("argument error in function Len()")
			}
			return num(2)
		}
		if !l6dsIsString(x) {
			if advplrt.IsNil(x) {
				return advplrt.Nil, advplrt.NewError("argument error in function Len()")
			}
			return advplrt.Nil, advplrt.NewError("argumento #2 , parâmetro cID erro, previsto C")
		}
		id := strings.TrimSpace(advplrt.ToString(x))
		if id == "" {
			return advplrt.Nil, advplrt.NewError("argument error in function Len()")
		}
		r, err := v.pswSeek(id, 1)
		if err != nil || r == nil {
			return num(2)
		}
		if id == "000000" {
			return num(0)
		}
		gr, err := v.l4List("SYS_USR_GROUPS", "USR_GRUPO", id)
		if err != nil {
			return advplrt.Nil, err
		}
		for _, g := range gr {
			if strings.TrimSpace(g) == "000000" {
				return num(0)
			}
		}
		return num(1)
	}

	// AConfig(): configuração padrão do usuário (29 posições), medida em job.
	n["ACONFIG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		arr := advplrt.NewArray
		num := func(f float64) advplrt.Value { return advplrt.NewNumber(f) }
		return arr([]advplrt.Value{
			str(strings.Repeat("*", 20)), num(0), num(0), advplrt.False, num(0), advplrt.False,
			advplrt.Nil, advplrt.Nil, advplrt.Nil, advplrt.False, num(0), str(""), arr(nil),
			arr([]advplrt.Value{advplrt.False, str(""), num(0), str(""), str("")}),
			arr([]advplrt.Value{advplrt.False, num(0), num(0)}),
			advplrt.True, advplrt.False, arr(nil), arr(nil), advplrt.False, advplrt.False,
			str(strings.Repeat(" ", 20)), v.l4Date(""), advplrt.False, advplrt.False, str(""), str(""),
			arr([]advplrt.Value{advplrt.False, num(0), num(0)}),
			arr([]advplrt.Value{str(""), advplrt.False, advplrt.False}),
		}), nil
	}
}
