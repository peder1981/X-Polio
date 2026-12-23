package vm

import (
	"fmt"
	"os"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
	"golang.org/x/term"
)

// Leva 10, frente E3: funções de interface e do terminal VT (coletor).
//
// Interface: sem tela (job, testes) devolvem o que o Protheus devolveu em job
// (medido). Com interface (advplc serve / IDE) as que conversam com o usuário
// usam o UIProvider, como as telas da leva 8b.
//
// VT/Ter*: o terminal VT100 não existe no X-Polio; com `advplc run` num
// terminal elas escrevem/leem no console com as sequências VT100 (posição
// ESC[l;cH, limpar ESC[2J). Fora de terminal, o resultado medido em job.

const l10e3ErrJobVisual = "JOB threads doesn't support remote/visual components. in file ../../../interface/srvobject.cpp at line 30\n"

// l10e3Tty: stdin e stdout são terminal (advplc run interativo).
func l10e3Tty() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

// l10e3Estados: Set* que devolvem o valor anterior e gravam o novo (Nil
// grava .F.), medido em SetBrwSeeAll (.T. de início), SetBrwChgAll e
// __SetBmpStretch (.F. de início).
type l10e3Estados struct{ seeAll, chgAll, stretch bool }

func (v *VM) registerLeva10e3UI(n map[string]nativeFn) {
	nada := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	semObj := func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, l10eErr("variable is not an object ", 57)
	}
	visual := func(fn func(args []advplrt.Value) (advplrt.Value, error)) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			if v.uiProvider == nil {
				return advplrt.Nil, l10eErr(l10e3ErrJobVisual, 0)
			}
			return fn(args)
		}
	}
	exigeC := func(fn string) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			if _, ok := l10e3Str(args, 0); !ok {
				return advplrt.Nil, l10eArgErr(0, "C", l10eDeref(args, 0), fn)
			}
			return advplrt.Nil, nil
		}
	}
	est := &l10e3Estados{seeAll: true}
	troca := func(p *bool) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			ant := *p
			*p = advplrt.ToBool(l10eDeref(args, 0))
			return advplrt.NewBool(ant), nil
		}
	}

	for _, nome := range []string{"ADDCOLMARK", "FWCREATETRANSPARENT", "FWDESTROYTRANSPARENT", "GDSEEK", "GETMBROWSE",
		"GETOBJBROW", "MBROWSEAUTO", "MSCALCULATOR", "RESETINVERT", "RESETMBRWCTRLS", "SENDOFFICEEVENT", "SETDEFFONT",
		"SETINVERT", "SETKEYBLOCK", "SETSDEFAULTS", "SHOWBITMAP"} {
		n[nome] = nada
	}
	for _, nome := range []string{"BARGAUGE1SET", "BARGAUGE2SET", "LINELSTBOX", "POSDLG", "TRANSLATEBOTTOM"} {
		n[nome] = semObj
	}
	n["ADDCSSRULE"] = exigeC("AddCssRule")
	n["CSSDICTADD"] = exigeC("CSSDictAdd")
	n["SETIMGDICT"] = exigeC("SetImgDict")
	n["SETBRWSEEALL"] = troca(&est.seeAll)
	n["SETBRWCHGALL"] = troca(&est.chgAll)
	n["__SETBMPSTRETCH"] = troca(&est.stretch)
	n["SETONEXIT"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	n["GETMENUBMP"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewString("PROJETOAP"), nil }
	n["OFFICEEVENTS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, l10eErr("invalid function name", 12)
	}
	n["SETFLATCONTROLS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10eDeref(args, 0).(*advplrt.BoolValue); !ok {
			return advplrt.Nil, l10eArgErr(0, "L", l10eDeref(args, 0), "SetFlatControls")
		}
		return advplrt.Nil, nil
	}
	n["SETMBTOPFILTER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10eErr("type mismatch on AliasSelect (char expected on left side )", 33)
		}
		return advplrt.Nil, nil
	}
	n["ALIGNOBJECT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) == 0 {
			return advplrt.Nil, l10e3ErrLen()
		}
		if _, ok := l10eDeref(args, 0).(*advplrt.ObjectValue); !ok {
			return advplrt.Nil, l10eErr("variable is not an object ", 57)
		}
		return advplrt.Nil, nil
	}
	n["RECREATEBROW"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10eArgErr(0, "C", l10eDeref(args, 0), "substr")
		}
		return advplrt.Nil, l10eErr("variable is not an object ", 57)
	}
	// ArrayBrowse: em job falha no DBSeek com e sem argumentos (medido).
	n["ARRAYBROWSE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, l10eErr("DBSeek - data type is not valid", 33)
	}
	// ButtonOff([aBotoes]): desliga as teclas de atalho; o argumento vai ao
	// SetKey como bloco (array dá o erro medido).
	n["BUTTONOFF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x := l10eDeref(args, 0); !advplrt.IsNil(x) {
			if _, ok := x.(*advplrt.CodeBlockValue); !ok {
				return advplrt.Nil, l10eArgErr(1, "B", x, "SetKey")
			}
		}
		return advplrt.True, nil
	}
	// ConPad1(,,,cAlias,...): consulta F3. Alias sem consulta: .F. (medido);
	// com consulta o Protheus abre a tela (em job cai), aqui .F. sem tela.
	n["CONPAD1"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 3); !ok {
			return advplrt.Nil, l10eArgErr(0, "C", advplrt.Nil, "rtrim")
		}
		return advplrt.False, nil
	}
	// FWExecModalView(cTitulo, cPrograma, nOperacao, ...): fonte sem ModelDef
	// devolve Nil (medido); com tela, abre o programa pelo FWExecView.
	n["FWEXECMODALVIEW"] = func(args []advplrt.Value) (advplrt.Value, error) {
		prog, ok := l10e3Str(args, 1)
		if !ok {
			return advplrt.Nil, l10eFrameErr(1, "cPrograma", "C", l10eDeref(args, 1))
		}
		if v.uiProvider == nil || v.natives["FWEXECVIEW"].Fn == nil {
			return advplrt.Nil, nil
		}
		return v.callNat("FWEXECVIEW", getArg(args, 0), advplrt.NewString(prog), getArg(args, 2))
	}
	// EnchAuto(cAlias, aCampos, bOk, nOpc): devolve o resultado de bOk
	// (medido .T./.F.); não cria M->.
	n["ENCHAUTO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10e3Mismatch("+")
		}
		cb, ok := l10eDeref(args, 2).(*advplrt.CodeBlockValue)
		if !ok {
			return advplrt.True, nil
		}
		r, err := v.callBlockSync(cb)
		if err != nil {
			return advplrt.Nil, err
		}
		return advplrt.NewBool(advplrt.ToBool(r)), nil
	}
	// GdCheckKey(aCampos, nOpc): .F. se outra linha não apagada de aCols tem
	// os mesmos valores da linha n nos campos (medido; nOpc 3 também .F.).
	n["GDCHECKKEY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		campos, ok := l10eDeref(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		return advplrt.NewBool(v.l10e3GdChave(campos)), nil
	}
	// MsFilter(cFiltro): filtro no alias corrente (avalia a expressão uma vez,
	// como o Protheus, que falha se o campo não existe). Sem argumento limpa.
	n["MSFILTER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f, ok := l10e3Str(args, 0)
		if !ok || strings.TrimSpace(f) == "" {
			_, err := v.callNat("DBCLEARFILTER")
			return advplrt.Nil, err
		}
		if al, _ := v.callNat("ALIAS"); strings.TrimSpace(advplrt.ToString(al)) == "" {
			// sem área aberta o primeiro campo da expressão não existe (medido)
			campo := strings.FieldsFunc(f, func(r rune) bool {
				return !(r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
			})
			if len(campo) > 0 {
				return advplrt.Nil, l10eErr("variable does not exist "+strings.ToUpper(campo[0]), 14)
			}
		}
		if _, err := v.evalMacroString(f); err != nil {
			return advplrt.Nil, err
		}
		cb, err := v.evalMacroString("{|| " + f + "}")
		if err != nil {
			return advplrt.Nil, err
		}
		_, err = v.callNat("DBSETFILTER", cb, advplrt.NewString(f))
		return advplrt.Nil, err
	}
	// MessageBox(cMsg, cTitulo, nTipo): em job 0 (medido); com tela, os
	// códigos do Windows (IDOK 1, IDCANCEL 2, IDRETRY 4, IDYES 6, IDNO 7).
	n["MESSAGEBOX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := l10eDeref(args, 2).(*advplrt.NumberValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(2, "N", l10eDeref(args, 2), "MessageBox")
		}
		if v.uiProvider == nil {
			return advplrt.NewNumber(0), nil
		}
		msg, tit := getArgString(args, 0, ""), getArgString(args, 1, "")
		sim := func(a, b float64) (advplrt.Value, error) {
			if v.uiProvider.MsgYesNo(msg, tit) {
				return advplrt.NewNumber(a), nil
			}
			return advplrt.NewNumber(b), nil
		}
		switch int(t.Val) & 0xF {
		case 1:
			return sim(1, 2)
		case 4, 3:
			return sim(6, 7)
		case 5:
			return sim(4, 2)
		}
		v.uiProvider.MsgInfo(msg, tit)
		return advplrt.NewNumber(1), nil
	}
	n["MSGRETRYCANCEL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.uiProvider == nil {
			return advplrt.False, nil
		}
		return advplrt.NewBool(v.uiProvider.MsgYesNo(getArgString(args, 0, ""), getArgString(args, 1, ""))), nil
	}
	n["SIMNAO"] = visual(func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(v.uiProvider.MsgYesNo(getArgString(args, 0, ""), getArgString(args, 1, ""))), nil
	})
	n["FWALERTEXITPAGE"] = visual(func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(v.uiProvider.MsgYesNo(getArgString(args, 0, ""), "")), nil
	})
	n["APEXCEL"] = visual(func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil })
	n["LISTBOXALL"] = visual(func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil })
	// Proc2BarGauge(bAcao, cTitulo, ...): a tela de duas réguas depende das
	// Private nTotCalFunc, nTotCalReg e nRecRchAux (medido nessa ordem).
	n["PROC2BARGAUGE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		for _, p := range []string{"NTOTCALFUNC", "NTOTCALREG", "NRECRCHAUX"} {
			if _, ok := v.dynEnv[p]; !ok {
				return advplrt.Nil, l10eErr("variable does not exist "+p, 14)
			}
		}
		if cb, ok := l10eDeref(args, 0).(*advplrt.CodeBlockValue); ok {
			if _, err := v.callBlockSync(cb); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.Nil, nil
	}

	v.registerLeva10e3VT(n)
}

// l10e3GdChave: a chave (campos) da linha n se repete em outra linha viva?
func (v *VM) l10e3GdChave(campos *advplrt.ArrayValue) bool {
	hdr, _ := advplrt.Deref(v.dynEnv["AHEADER"]).(*advplrt.ArrayValue)
	cols, _ := advplrt.Deref(v.dynEnv["ACOLS"]).(*advplrt.ArrayValue)
	if hdr == nil || cols == nil {
		return true
	}
	lin := int(advplrt.ToFloat(v.dynEnv["N"]))
	pos := []int{}
	for _, c := range campos.Elements {
		nome := strings.ToUpper(strings.TrimSpace(advplrt.ToString(c)))
		for i, h := range hdr.Elements {
			if ha, ok := advplrt.Deref(h).(*advplrt.ArrayValue); ok && len(ha.Elements) > 1 &&
				strings.ToUpper(strings.TrimSpace(advplrt.ToString(ha.Elements[1]))) == nome {
				pos = append(pos, i)
			}
		}
	}
	linha := func(i int) []advplrt.Value {
		if a, ok := advplrt.Deref(cols.Elements[i]).(*advplrt.ArrayValue); ok {
			return a.Elements
		}
		return nil
	}
	if lin < 1 || lin > len(cols.Elements) || len(pos) == 0 {
		return true
	}
	cur := linha(lin - 1)
	for i := range cols.Elements {
		o := linha(i)
		if i == lin-1 || len(o) == 0 || advplrt.ToBool(o[len(o)-1]) {
			continue
		}
		igual := true
		for _, p := range pos {
			if p >= len(o) || p >= len(cur) || advplrt.ToString(o[p]) != advplrt.ToString(cur[p]) {
				igual = false
				break
			}
		}
		if igual {
			return false
		}
	}
	return true
}

func (v *VM) registerLeva10e3VT(n map[string]nativeFn) {
	tty := l10e3Tty
	escreve := func(s string) {
		if tty() {
			v.saidaTexto(s, false)
		}
	}
	// TerSay/VTSay(nLin, nCol, cTexto): posição 0-based do VT.
	say := func(args []advplrt.Value) (advplrt.Value, error) {
		escreve(fmt.Sprintf("\x1b[%d;%dH%s", int(advplrt.ToFloat(getArg(args, 0)))+1, int(advplrt.ToFloat(getArg(args, 1)))+1, advplrt.ToString(getArg(args, 2))))
		return advplrt.True, nil
	}
	n["TERSAY"] = say
	n["TERCLS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		escreve("\x1b[2J\x1b[H")
		return advplrt.True, nil
	}
	n["TERPRINT"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	n["TERBEEP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		escreve("\a")
		return advplrt.Nil, nil
	}
	for _, nome := range []string{"TERESC", "TERCBUFFER", "TERPBEGIN", "TERPEND", "TERNUMTER"} {
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	}
	// TerInkey([nSeg]): a tecla como caractere; nada, Chr(0) (medido em job).
	n["TERINKEY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if !tty() {
			return advplrt.NewString("\x00"), nil
		}
		ms := advplrt.Value(advplrt.NewNumber(advplrt.ToFloat(getArg(args, 0)) * 1000))
		if advplrt.IsNil(l10eDeref(args, 0)) {
			ms = advplrt.Nil
		}
		k := advplrt.ToString(v.conKey(ms))
		if len(k) != 1 {
			if k == "ESC" {
				return advplrt.NewString("\x1b"), nil
			}
			return advplrt.NewString("\x00"), nil
		}
		return advplrt.NewString(k), nil
	}
	// TerIsQuit()/TerGetRead(): em job falham pelo número do terminal (Nil);
	// no console, sem tecla de saída pendente e com leitura de linha.
	n["TERISQUIT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x := l10eDeref(args, 0); !advplrt.IsNil(x) {
			if _, ok := x.(*advplrt.StringValue); !ok {
				return advplrt.Nil, l10eArgErr(0, "C", x, "upper")
			}
		}
		if !tty() {
			return advplrt.Nil, l10eErr("argument #0 error, expected N or F->U,  function strzero", 1)
		}
		return advplrt.False, nil
	}
	n["TERGETREAD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ini := advplrt.ToString(l10eDeref(args, 3))
		if v.uiProvider != nil {
			return advplrt.NewString(v.uiProvider.InputText(advplrt.ToString(l10eDeref(args, 2)), ini, false)), nil
		}
		if !tty() {
			return advplrt.Nil, l10eErr("argument #0 error, expected N or F->U,  function strzero", 1)
		}
		say(args)
		return v.readLine("")
	}
	// TermGo(...): termos de abertura/encerramento de livros; sem argumentos
	// cai no Len() (medido), com eles Nil.
	n["TERMGO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) == 0 {
			return advplrt.Nil, l10e3ErrLen()
		}
		return advplrt.Nil, nil
	}
	n["VTNUMRF"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewString(""), nil }
	n["VTEXISTCPO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10eErr("type mismatch on AliasSelect (char expected on left side )", 33)
		}
		return v.callNat("EXISTCPO", args...)
	}
	// VTPergunte(cGrupo, lMostra): carrega MV_PARnn como o Pergunte; .T.
	// mesmo com grupo inexistente; sem argumentos Nil (medido).
	n["VTPERGUNTE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		g, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, nil
		}
		if _, err := v.callNat("PERGUNTE", advplrt.NewString(g), advplrt.False); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.True, nil
	}
	n["VTREADVAR"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.callNat("READVAR") }
	// VTInkey([nSeg]): código da tecla como o Inkey (0 sem tecla).
	n["VTINKEY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if !tty() {
			return advplrt.NewNumber(0), nil
		}
		k, _ := n["TERINKEY"](args)
		s := advplrt.ToString(k)
		if s == "" {
			return advplrt.NewNumber(0), nil
		}
		return advplrt.NewNumber(float64(s[0])), nil
	}
	// VTAChoice(nTop, nLeft, nBottom, nRight, aItens, ...): índice escolhido;
	// sem tela nem terminal, 0.
	n["VTACHOICE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, _ := l10eDeref(args, 4).(*advplrt.ArrayValue)
		if a == nil || len(a.Elements) == 0 {
			return advplrt.NewNumber(0), nil
		}
		itens := make([]string, len(a.Elements))
		for i, e := range a.Elements {
			itens[i] = advplrt.ToString(e)
		}
		if v.uiProvider != nil {
			return advplrt.NewNumber(float64(v.uiProvider.Menu(itens, ""))), nil
		}
		if !tty() {
			return advplrt.NewNumber(0), nil
		}
		top, left := int(advplrt.ToFloat(getArg(args, 0))), int(advplrt.ToFloat(getArg(args, 1)))
		for i, it := range itens {
			escreve(fmt.Sprintf("\x1b[%d;%dH%d %s", top+i+1, left+1, i+1, it))
		}
		r, err := v.readLine("")
		if err != nil {
			return advplrt.Nil, err
		}
		k := int(valPrefixo(strings.TrimSpace(advplrt.ToString(r))))
		if k < 1 || k > len(itens) {
			k = 0
		}
		return advplrt.NewNumber(float64(k)), nil
	}
}
