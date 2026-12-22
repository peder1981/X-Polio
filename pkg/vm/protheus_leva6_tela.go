package vm

// Leva 6 — grupo tela: mensagens, utilidades de janela e browse.
//
// Sem interface (lote/job) as funções visuais dão o mesmo erro que o
// Protheus mediu em job: "JOB threads doesn't support remote/visual
// components." (ApMsgNoYes, FWAlert*).

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

const l6TelaErroJob = "JOB threads doesn't support remote/visual components."

// l6TelaVisual devolve o erro de job quando não há interface.
func (v *VM) l6TelaVisual() error {
	if v.uiProvider == nil {
		return advplrt.NewError(l6TelaErroJob)
	}
	return nil
}

// l6LarguraAscii: largura em pixels de cada caractere de 32 a 126, medida no
// Protheus com GetTextWidth (a fonte pedida não muda o resultado).
var l6LarguraAscii = [95]int{3, 2, 4, 6, 6, 10, 7, 2, 4, 4, 4, 6, 3, 4, 3, 3, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 3, 3, 6, 6, 6, 6, 11, 8, 7, 7, 7, 6, 6, 8, 7, 2, 5, 7, 6, 8, 7, 8, 6, 8, 7, 7, 6, 7, 8, 10, 7, 8, 7, 3, 3, 3, 5, 6, 4, 6, 6, 6, 6, 6, 4, 6, 6, 2, 2, 5, 2, 8, 6, 6, 6, 6, 4, 6, 3, 6, 6, 10, 6, 6, 6, 4, 2, 4, 6}

func l6LarguraTexto(s string) int {
	n := 0
	for _, r := range s {
		if r >= 32 && r <= 126 {
			n += l6LarguraAscii[r-32]
		} else {
			n += 8 // ponytail: fora do ASCII não medido caractere a caractere
		}
	}
	return n
}

func (v *VM) registerLeva6Tela(n map[string]nativeFn) {
	v.registerLeva6TelaAx(n)
	v.registerLeva6Tela2(n)
	v.registerLeva6TelaCtl(n)
	v.registerLeva6TelaModelo(n)
	v.registerLeva6TelaPos(n)
	v.registerLeva6TelaBrw(n)
	v.registerLeva6TelaMenu(n)
	v.registerLeva6TelaBar(n)
	v.registerLeva6TelaMeter(n)
	// ApMsgNoYes(cMsg, [cTitulo]) -> .T. se Sim (o padrão da tela é "Não").
	n["APMSGNOYES"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.l6TelaVisual(); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.NewBool(v.uiProvider.MsgYesNo(getArgString(args, 0, ""), getArgString(args, 1, ""))), nil
	}
	n["FWALERTNOYES"] = n["APMSGNOYES"]
	n["FWALERTYESNO"] = n["APMSGNOYES"]
	n["FWALERTSUCESS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := v.l6TelaVisual(); err != nil {
			return advplrt.Nil, err
		}
		v.uiProvider.MsgInfo(getArgString(args, 0, ""), getArgString(args, 1, ""))
		return advplrt.True, nil
	}
	n["FWALERTSUCCESS"] = n["FWALERTSUCESS"]

	// medido em job: ProcessMessages() -> .F.; ProcessMessage() -> .T.
	n["PROCESSMESSAGES"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	n["PROCESSMESSAGE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }

	// medido em job: GetTextWidth(nWnd, cTexto, [cFonte]) soma a largura de
	// cada caractere (a fonte pedida não altera); sem texto dá 0.
	n["GETTEXTWIDTH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := getArg(args, 1).(*advplrt.StringValue); !ok {
			return advplrt.NewNumber(0), nil
		}
		return advplrt.NewNumber(float64(l6LarguraTexto(getArgString(args, 1, "")))), nil
	}
	// medido em job: SetCursor() -> Nil; GetFocus() -> 0
	n["SETCURSOR"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["GETFOCUS"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewNumber(0), nil }
}

func (v *VM) registerLeva6TelaPos(n map[string]nativeFn) {
	// MsObjGetPos(nLargura, nRef, aColunas) -> colunas reescaladas por
	// nLargura/nRef (medido; nRef 0 dá 0; texto no lugar do número é erro).
	n["MSOBJGETPOS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		w, ref := advplrt.ToFloat(getArg(args, 0)), advplrt.ToFloat(getArg(args, 1))
		a, ok := getArg(args, 2).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, advplrt.NewError("argument error in function Len() on MSOBJGETPOS")
		}
		out := make([]advplrt.Value, 0, len(a.Elements))
		for _, e := range a.Elements {
			lin, ok := e.(*advplrt.ArrayValue)
			if !ok {
				return advplrt.Nil, advplrt.NewError("argument error in function Len() on MSOBJGETPOS")
			}
			cols := make([]advplrt.Value, 0, len(lin.Elements))
			for _, c := range lin.Elements {
				if _, ok := c.(*advplrt.NumberValue); !ok {
					return advplrt.Nil, advplrt.NewError("type mismatch on * on MSOBJGETPOS")
				}
				x := 0.0
				if ref != 0 {
					x = advplrt.ToFloat(c) * w / ref
				}
				cols = append(cols, advplrt.NewNumber(x))
			}
			out = append(out, advplrt.NewArray(cols))
		}
		return advplrt.NewArray(out), nil
	}
}

func (v *VM) registerLeva6TelaBrw(n map[string]nativeFn) {
	nada := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	// medido em job: devolvem Nil
	n["FWMBRWACTIVE"] = nada
	n["MENUADDITEM"] = nada
	n["MBRCHGLOOP"] = nada
	n["RESTKEYS"] = nada // as teclas de atalho (SetKey) não têm tela para restaurar
	// MarkBRefresh recarrega a MarkBrow: a grade é relida a cada tela.
	n["MARKBREFRESH"] = nada
	// GetKeys() -> 13 posições (teclas de atalho salvas), todas Nil sem tela.
	n["GETKEYS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		out := make([]advplrt.Value, 13)
		for i := range out {
			out[i] = advplrt.Nil
		}
		return advplrt.NewArray(out), nil
	}
	n["SNDPLAYSOUND"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	// IsMark(cCampo, [cMarca], [lInverte]): o campo do registro corrente está
	// marcado (igual à marca; com lInverte, diferente). Sem marca dá .F.
	n["ISMARK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		campo, marca := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, ""))), strings.TrimSpace(getArgString(args, 1, ""))
		if campo == "" || v.dbEngine == nil {
			return advplrt.False, nil
		}
		x, err := v.dbEngine.FieldGet(campo)
		if err != nil {
			return advplrt.False, nil
		}
		igual := marca != "" && strings.TrimSpace(advplrt.ToString(x)) == marca
		return advplrt.NewBool(igual != advplrt.ToBool(getArg(args, 2))), nil
	}
	// CloseBrowse(oBrowse): fecha o browse; sem objeto é erro (medido).
	n["CLOSEBROWSE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := getArg(args, 0).(*advplrt.ObjectValue); !ok {
			return advplrt.Nil, advplrt.NewError("argument #0 error, expected O->U,  function GetClassName on CLOSEBROWSE")
		}
		return advplrt.Nil, nil // a janela do browse fecha com o diálogo
	}
}

func (v *VM) registerLeva6TelaMenu(n map[string]nativeFn) {
	// medido em job: PtSetTheme(cTema) -> Nil (o tema é do Smart Client)
	n["PTSETTHEME"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	// FWLoadMenuDef(cFonte) -> o aRotina da MenuDef do fonte (Nil se o fonte
	// não tem MenuDef).
	n["FWLOADMENUDEF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if k := v.resolveDef(getArgString(args, 0, ""), "MENUDEF"); k != "" {
			r, err := v.callFuncSync(k)
			return r, catchable(err)
		}
		return advplrt.Nil, nil
	}
	// medido em job: FWModelActivate() sem modelo -> Nil; com modelo ativa-o.
	n["FWMODELACTIVATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if m, ok := mvcModelOf(getArg(args, 0)); ok {
			ok, err := v.mvcActivate(m)
			return advplrt.NewBool(ok), catchable(err)
		}
		return advplrt.Nil, nil
	}
}
