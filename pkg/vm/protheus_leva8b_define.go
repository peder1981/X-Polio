package vm

// Leva 8B — comandos `DEFINE <tipo>` / `CREATE PANEL` / `ACTIVATE <tipo>`.
//
// O parser entrega KIND(x1, y1, x2, y2, titulo, "CLAUSULA", valor, ...): as
// cinco primeiras posições são FROM/TO/TITLE; depois vêm os pares na ordem do
// fonte (flags viram .T.). Cada tipo chama o New() da classe com os mesmos
// argumentos do #xcommand oficial.

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l8Wizard é o estado do APWizard (assistente).
type l8Wizard struct {
	paineis []*l8WPainel
	fim     bool // SetFinish: conclui pelo FINISH do próprio assistente
}

type l8WPainel struct {
	cab, msg                 advplrt.Value
	back, next, finish, exec advplrt.Value
	painel                   bool
}

// l8Def: kinds simples, que só criam a classe e distribuem as cláusulas.
var l8Defs = map[string]*l8Verbo{
	"TIMER": {classe: "TTimer", mapa: map[string]string{"INTERVAL": "NINTERVAL", "ACTION": "BACTION", "OF": "OWND",
		"WINDOW": "OWND", "DIALOG": "OWND"}},
	"BUTTONBAR": {classe: "TBar", mapa: map[string]string{"SIZE": "NWIDTH,NHEIGHT", "OF": "OWND", "WINDOW": "OWND",
		"DIALOG": "OWND", "CURSOR": "OCURSOR"}},
	"BUTTON": {classe: "TBtnBmp", mapa: map[string]string{"NAME": "CRESNAME1", "RESNAME": "CRESNAME1",
		"RESOURCE": "CRESNAME1", "ACTION": "BACTION", "EXEC": "BACTION", "OF": "OBAR", "MESSAGE": "CMSG",
		"TOOLTIP": "CTOOLTIP", "PROMPT": "CPROMPT", "WHEN": "BWHEN", "GROUP": "LGROUP", "ADJUST": "LADJUST",
		"FONT": "OFONT", "AT": "NPOS"}},
	"MSGITEM": {classe: "TMsgItem", mapa: map[string]string{"OF": "OMSGBAR", "PROMPT": "CMSG", "SIZE": "NSIZE",
		"FONT": "OFONT", "COLOR": "NCLRTEXT,NCLRPANE", "COLORS": "NCLRTEXT,NCLRPANE", "ACTION": "BACTION"}},
	"MESSAGE": {classe: "TMsgBar", mapa: map[string]string{"OF": "OWND", "WINDOW": "OWND", "DIALOG": "OWND",
		"PROMPT": "CMSG", "FONT": "OFONT", "COLOR": "NCLRTEXT,NCLRPANE", "COLORS": "NCLRTEXT,NCLRPANE"}},
	"PAGES": {classe: "TPages", mapa: map[string]string{"ID": "NID", "OF": "OWND", "DIALOGS": "ADIALOGS"}},
	"SBUTTON": {classe: "SButton", mapa: map[string]string{"TYPE": "NTYPE", "ACTION": "BACTION", "ENABLE": "LENABLE",
		"OF": "OWND"}},
	"BITMAP": {classe: "TBitmap", mapa: map[string]string{"NAME": "CRESNAME", "RESOURCE": "CRESNAME",
		"RESNAME": "CRESNAME", "OF": "OWND", "SIZE": "NWIDTH,NHEIGHT"}},
}

// l8Titulo: o TITLE posicional (5º argumento) quando a cláusula não veio.
func (v *VM) l8Ativa(obj *advplrt.ObjectValue, args []advplrt.Value) error {
	switch c := obj.Native.(type) {
	case *l8Ctl:
		if c.cls != nil && c.cls.nome == "TTimer" {
			obj.SetProp("LACTIVE", advplrt.True)
		}
		return nil
	}
	return nil
}

func (v *VM) registerLeva8bDefine(n map[string]nativeFn) {
	for kind, vb := range l8Defs {
		kind, vb := kind, vb
		n[kind] = func(args []advplrt.Value) (advplrt.Value, error) {
			pares := v.l8Pares(args, 5)
			obj, _ := v.l8Aplica(vb, getArg(args, 0), getArg(args, 1), pares)
			if kind == "BUTTONBAR" {
				for _, modo := range []string{"TOP", "BOTTOM", "LEFT", "RIGHT", "FLOAT"} {
					if _, ok := pares[modo]; ok {
						obj.SetProp("CMODE", advplrt.NewString(modo))
					}
				}
				if _, ok := pares["3D"]; ok {
					obj.SetProp("L3D", advplrt.True)
				}
			}
			return obj, nil
		}
	}

	// DEFINE DIALOG / DEFINE WINDOW: o mesmo diálogo do MSDIALOG (ACTIVATE roda na tela web).
	for _, kind := range []string{"DIALOG", "WINDOW"} {
		n[kind] = func(args []advplrt.Value) (advplrt.Value, error) {
			return v.callNat("MSDIALOG", args[:min(5, len(args))]...)
		}
	}

	// DEFINE CURSOR oCur [RESOURCE|NAME "x" | ARROW...]: o cursor é o nome do recurso.
	n["CURSOR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := v.l8Pares(args, 5)
		for _, k := range []string{"RESOURCE", "NAME", "RESNAME"} {
			if x, ok := p[k]; ok {
				return x, nil
			}
		}
		return advplrt.NewString("ARROW"), nil
	}

	// DEFINE LISTBOX / REDEFINE LISTBOX ... FIELDS ...: lista de campos (TWBrowse).
	n["LISTBOX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.l8Browse(advplrt.Nil, advplrt.Nil, v.l8Pares(args, 5))
	}

	v.registerLeva8bWizard(n)
	v.registerFWWizard(n)
	v.registerLeva8bRelatorio(n)
}

// ---------------------------------------------------------------- assistente

func (w *l8Wizard) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "CLASSNAME":
		return advplrt.NewString(obj.ClassName), nil
	case "NEWPANEL":
		// NewPanel(chTitle, chMsg, bBack, bNext, bFinish, lPanel, bExecute)
		w.addPainel(obj, &l8WPainel{cab: getArg(args, 0), msg: getArg(args, 1),
			back: getArg(args, 2), next: getArg(args, 3), finish: getArg(args, 4),
			painel: advplrt.ToBool(getArg(args, 5)), exec: getArg(args, 6)})
		return advplrt.Nil, nil
	case "NEW":
		// New(chTitle, chMsg, cTitle, cText, bNext, bFinish, lPanel, cResHead, bExecute, lNoFirst, aCoord)
		w.inicia(obj, getArg(args, 0), getArg(args, 1), getArg(args, 2), getArg(args, 3), getArg(args, 4),
			getArg(args, 5), advplrt.ToBool(getArg(args, 6)), advplrt.ToBool(getArg(args, 9)), getArg(args, 10),
			getArg(args, 8))
		return obj, nil
	case "ACTIVATE":
		return w.ativa(v, obj, args)
	case "SETFINISH":
		w.fim = true
		return advplrt.Nil, nil
	case "GETPANEL", "SETPANEL":
		return advplrt.Nil, nil
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

// inicia guarda os dados do assistente; o primeiro painel é o do próprio
// New/DEFINE (cabeçalho, mensagem, NEXT e FINISH dele), salvo lNoFirst.
func (w *l8Wizard) inicia(o *advplrt.ObjectValue, cab, msg, titulo, texto, next, finish advplrt.Value,
	painel, semPrimeiro bool, coords, exec advplrt.Value) {
	o.SetProp("CHTITLE", cab)
	o.SetProp("CHMSG", msg)
	o.SetProp("CTITLE", titulo)
	o.SetProp("CTEXT", texto)
	o.SetProp("BNEXT", next)
	o.SetProp("BFINISH", finish)
	o.SetProp("LPANEL", advplrt.NewBool(painel))
	o.SetProp("LNOFIRST", advplrt.NewBool(semPrimeiro))
	o.SetProp("ACOORS", coords)
	o.SetProp("LFINISHED", advplrt.False)
	// o que os fontes leem do assistente: painéis, painel corrente, botões e janela
	// ponytail: a janela é um TPanel (aceita End/Refresh); MSDIALOG se algum fonte precisar dela.
	o.SetProp("OMPANEL", advplrt.NewArray(nil))
	o.SetProp("NPANEL", advplrt.NewNumber(1))
	for _, b := range []string{"OBACK", "ONEXT", "OFINISH", "OCANCEL"} {
		o.SetProp(b, l8Novo("SButton"))
	}
	o.SetProp("ODLG", l8Novo("TPanel"))
	o.SetProp("OWND", o.Props["ODLG"])
	w.paineis = nil
	o.SetProp("NPANELS", advplrt.NewNumber(0))
	if !semPrimeiro {
		w.addPainel(o, &l8WPainel{cab: cab, msg: msg, next: next, finish: finish, painel: painel, exec: exec})
	}
}

// addPainel guarda o painel e o TPanel dele em oMPanel.
func (w *l8Wizard) addPainel(o *advplrt.ObjectValue, p *l8WPainel) {
	w.paineis = append(w.paineis, p)
	pn := l8Itens(o.Props["OMPANEL"])
	pn.Elements = append(pn.Elements, l8Novo("TPanel"))
	o.SetProp("OMPANEL", pn)
	o.SetProp("NPANELS", advplrt.NewNumber(float64(len(w.paineis))))
}

// ativa: sem tela para o usuário avançar, percorre os painéis como se ele
// clicasse em Avançar em cada um e em Concluir no último (não medido no
// Protheus): roda o EXEC e o NEXT de cada painel; um NEXT que devolve .F.
// segura o assistente ali; no fim roda o FINISH. Devolve .T. se concluiu.
func (w *l8Wizard) ativa(v *VM, obj *advplrt.ObjectValue, args []advplrt.Value) (advplrt.Value, error) {
	// Activate(lCenter, bValid, bInit, bWhen)
	roda := func(b advplrt.Value, a ...advplrt.Value) (advplrt.Value, error) {
		if !isBlock(b) {
			return advplrt.True, nil
		}
		return v.callBlockSync(b, a...)
	}
	if isBlock(getArg(args, 3)) {
		if r, err := roda(getArg(args, 3)); err != nil || !advplrt.ToBool(r) {
			return advplrt.False, err
		}
	}
	if _, err := roda(getArg(args, 2)); err != nil {
		return advplrt.False, err
	}
	concluiu := true
	for i, p := range w.paineis {
		obj.SetProp("NPANEL", advplrt.NewNumber(float64(i+1)))
		if _, err := roda(p.exec, obj); err != nil {
			return advplrt.False, err
		}
		r, err := roda(p.next)
		if err != nil {
			return advplrt.False, err
		}
		if isBlock(p.next) && !advplrt.ToBool(r) {
			concluiu = false
			break
		}
	}
	var fim advplrt.Value = advplrt.Nil
	if w.fim {
		fim = orNil(obj.Props["BFINISH"])
	}
	if len(w.paineis) > 0 && isBlock(w.paineis[len(w.paineis)-1].finish) {
		fim = w.paineis[len(w.paineis)-1].finish
	}
	if concluiu {
		if r, err := roda(fim); err != nil {
			return advplrt.False, err
		} else if isBlock(fim) && !advplrt.ToBool(r) {
			concluiu = false
		}
	}
	if concluiu {
		if r, err := roda(getArg(args, 1)); err != nil {
			return advplrt.False, err
		} else if isBlock(getArg(args, 1)) && !advplrt.ToBool(r) {
			concluiu = false
		}
	}
	obj.SetProp("LFINISHED", advplrt.NewBool(concluiu))
	return advplrt.NewBool(concluiu), nil
}

func (v *VM) registerLeva8bWizard(n map[string]nativeFn) {
	novo := func() *advplrt.ObjectValue {
		o := advplrt.NewObject("APWizard", nil)
		o.Native = &l8Wizard{}
		return o
	}
	n["APWIZARD"] = func(args []advplrt.Value) (advplrt.Value, error) { return novo(), nil }
	n["TWIZARD"] = n["APWIZARD"]
	// DEFINE WIZARD oW TITLE .. HEADER .. MESSAGE .. TEXT .. NEXT {||} FINISH {||} [PANEL] [NOFIRSTPANEL]
	n["WIZARD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := v.l8Pares(args, 5)
		o := novo()
		titulo := p["TITLE"]
		if titulo == nil {
			titulo = getArg(args, 4)
		}
		_, painel := p["PANEL"]
		_, semPrimeiro := p["NOFIRSTPANEL"]
		o.Native.(*l8Wizard).inicia(o, orNil(p["HEADER"]), orNil(p["MESSAGE"]), orNil(titulo), orNil(p["TEXT"]),
			orNil(p["NEXT"]), orNil(p["FINISH"]), painel, semPrimeiro, orNil(p["SIZE"]), advplrt.Nil)
		return o, nil
	}
	// CREATE PANEL oW HEADER .. MESSAGE .. BACK .. NEXT .. FINISH .. [PANEL] [EXEC ..]
	n["PANEL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := v.l8Pares(args, 5)
		ow, ok := p["WIZARD"].(*advplrt.ObjectValue)
		if !ok {
			return advplrt.Nil, advplrt.NewError("CREATE PANEL: falta o assistente (APWizard)")
		}
		_, painel := p["PANEL"]
		_, err := ow.Native.(*l8Wizard).NativeCallMethod(v, ow, "NEWPANEL", []advplrt.Value{
			orNil(p["HEADER"]), orNil(p["MESSAGE"]), orNil(p["BACK"]), orNil(p["NEXT"]), orNil(p["FINISH"]),
			advplrt.NewBool(painel), orNil(p["EXEC"])})
		return ow, err
	}
}

func orNil(x advplrt.Value) advplrt.Value {
	if x == nil {
		return advplrt.Nil
	}
	return x
}

// ---------------------------------------------------------------- relatório

// registerLeva8bRelatorio liga DEFINE REPORT/SECTION/CELL/FUNCTION/BREAK às
// classes TReport/TRSection/TRCell/TRFunction/TRBreak, com os argumentos
// posicionais do #xcommand (report.ch).
func (v *VM) registerLeva8bRelatorio(n map[string]nativeFn) {
	cria := func(classe string, pos ...advplrt.Value) (advplrt.Value, error) {
		o, err := v.callNat(classe)
		if err != nil {
			return advplrt.Nil, err
		}
		ob := o.(*advplrt.ObjectValue)
		for i := range pos {
			pos[i] = orNil(pos[i])
		}
		if err := v.callNativeMethod(ob, "NEW", pos); err != nil {
			return advplrt.Nil, err
		}
		v.pop()
		return ob, nil
	}
	flag := func(p map[string]advplrt.Value, nome string) advplrt.Value {
		_, ok := p[nome]
		return advplrt.NewBool(ok)
	}
	n["REPORT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := v.l8Pares(args, 5)
		titulo := p["TITLE"]
		if titulo == nil {
			titulo = getArg(args, 4)
		}
		return cria("TREPORT", p["NAME"], titulo, p["PARAMETER"], p["ACTION"], p["DESCRIPTION"])
	}
	n["SECTION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := v.l8Pares(args, 5)
		titulo := p["TITLE"]
		if titulo == nil {
			titulo = getArg(args, 4)
		}
		tabelas := p["TABLES"]
		if tabelas == nil {
			tabelas = p["TABLE"]
		}
		if tabelas == nil {
			tabelas = advplrt.NewArray(nil)
		} else if _, ok := tabelas.(*advplrt.ArrayValue); !ok {
			tabelas = advplrt.NewArray([]advplrt.Value{tabelas})
		}
		return cria("TRSECTION", p["OF"], titulo, tabelas)
	}
	n["CELL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := v.l8Pares(args, 5)
		titulo := p["TITLE"]
		if titulo == nil {
			titulo = getArg(args, 4)
		}
		// New(oParent, cName, cAlias, cTitle, cPicture, nSize, lPixel, bBlock, cAlign, lLineBreak, cHeaderAlign)
		return cria("TRCELL", p["OF"], p["NAME"], p["ALIAS"], titulo, p["PICTURE"], p["SIZE"], flag(p, "PIXEL"),
			p["BLOCK"], p["ALIGN"])
	}
	n["DEFINE_BREAK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := v.l8Pares(args, 5)
		titulo := p["TITLE"]
		if titulo == nil {
			titulo = getArg(args, 4)
		}
		// New(oParent, uBreak, cTitle, lTotalInLine, cName, lPageBreak)
		return cria("TRBREAK", p["OF"], p["WHEN"], titulo, advplrt.False, p["NAME"], advplrt.False)
	}
	n["FUNCTION"] = func(args []advplrt.Value) (advplrt.Value, error) {
		p := v.l8Pares(args, 5)
		titulo := p["TITLE"]
		if titulo == nil {
			titulo = getArg(args, 4)
		}
		// New(oCell, cName, cFunction, oBreak, cTitle, cPicture, uFormula, lEndSection, lEndReport, lEndPage, oParent, bCondition)
		celula := getArg(args, 0)
		if x, ok := p["FROM"]; ok {
			celula = x
		}
		return cria("TRFUNCTION", celula, p["NAME"], p["AGGFUNCTION"], p["BREAK"], titulo, p["PICTURE"], p["FORMULA"],
			advplrt.NewBool(!hasKey(p, "NOENDSECTION")), advplrt.NewBool(!hasKey(p, "NOENDREPORT")),
			flag(p, "ENDPAGE"), p["OF"], p["WHEN"])
	}
}

func hasKey(p map[string]advplrt.Value, k string) bool {
	_, ok := p[k]
	return ok
}

// l8AtivaObj: ACTIVATE <tipo> para os objetos desta leva; devolve false se o
// objeto não é nosso (o ACTIVATE MSDIALOG segue o caminho de sempre).
func (v *VM) l8AtivaObj(x advplrt.Value, args []advplrt.Value) (bool, error) {
	o, ok := x.(*advplrt.ObjectValue)
	if !ok {
		return false, nil
	}
	switch s := o.Native.(type) {
	case *l8Wizard:
		// ACTIVATE WIZARD oW [VALID b] [ON INIT b]: Activate(lCenter, bValid, bInit, bWhen)
		_, err := s.ativa(v, o, []advplrt.Value{advplrt.False, getArg(args, 2), getArg(args, 1)})
		return true, err
	case *l8Ctl:
		return true, v.l8Ativa(o, args)
	}
	if strings.EqualFold(o.ClassName, "TReport") {
		err := v.callNativeMethod(o, "PRINTDIALOG", nil)
		if err == nil {
			v.pop()
		}
		return true, err
	}
	return false, nil
}
