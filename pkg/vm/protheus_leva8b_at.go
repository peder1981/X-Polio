package vm

// Leva 8B — comandos `@ l,c <CONTROLE>`: AT_LISTBOX, AT_CHECKBOX, AT_COMBOBOX...
//
// O parser entrega AT_<VERBO>(l, c, "CLAUSULA", valor, ..., "VARGET", {||v},
// "VARSET", {|x| v := x}); cada verbo aqui diz que classe criar e em que
// posição do New() do #xcommand oficial cada cláusula entra.

import (
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l8Verbo: classe e mapa cláusula -> parâmetro(s) do New().
type l8Verbo struct {
	classe string
	mapa   map[string]string
	fixo   map[string]advplrt.Value // propriedades fixas do verbo (ex.: JPEG)
}

// cláusulas comuns a quase todos os controles.
var l8Comum = map[string]string{
	"OF": "OWND", "WINDOW": "OWND", "DIALOG": "OWND", "MESSAGE": "CMSG", "FONT": "OFONT",
	"WHEN": "BWHEN", "VALID": "BVALID", "PIXEL": "LPIXEL", "DESIGN": "LDESIGN", "UPDATE": "LUPDATE",
	"SIZE": "NWIDTH,NHEIGHT", "COLOR": "NCLRTEXT,NCLRPANE", "COLORS": "NCLRTEXT,NCLRPANE",
	"HELPID": "NHELPID", "CURSOR": "OCURSOR",
}

func l8Mapa(extra map[string]string) map[string]string {
	m := map[string]string{}
	for k, x := range l8Comum {
		m[k] = x
	}
	for k, x := range extra {
		m[k] = x
	}
	return m
}

var l8Verbos = map[string]*l8Verbo{
	"LISTBOX": {classe: "TListBox", mapa: l8Mapa(map[string]string{
		"ITEMS": "AITEMS", "PROMPTS": "AITEMS", "ON_CHANGE": "BCHANGE", "ON_DBLCLICK": "BLDBLCLICK",
		"ON_LEFT": "BLDBLCLICK", "ON_RIGHT": "BRCLICK", "BITMAPS": "ABITMAPS", "ON_DRAWITEM": "BBMPSELECT",
		"MULTI": "LMULTI", "MULTIPLE": "LMULTI", "MULTISEL": "LMULTI", "SORT": "LSORT", "SORTED": "LSORT",
	})},
	"CHECKBOX": {classe: "TCheckBox", mapa: l8Mapa(map[string]string{
		"PROMPT": "CCAPTION", "CAPTION": "CCAPTION", "ON_CLICK": "BCLICK", "ON_CHANGE": "BCLICK",
	})},
	"COMBOBOX": {classe: "TComboBox", mapa: l8Mapa(map[string]string{
		"ITEMS": "AITEMS", "PROMPTS": "AITEMS", "ON_CHANGE": "BCHANGE", "BITMAPS": "ACBITMAPS",
		"ON_DRAWITEM": "BBMPSELECT", "VARNAME": "CVARNAME",
	})},
	"RADIO": {classe: "TRadMenu", mapa: l8Mapa(map[string]string{
		"PROMPT": "AITEMS", "ITEMS": "AITEMS", "HELPID": "AHELPIDS", "ON_CLICK": "BCHANGE", "ON_CHANGE": "BCHANGE",
	})},
	"GROUP": {classe: "TGroup", mapa: l8Mapa(map[string]string{
		"TO": "NBOTTOM,NRIGHT", "LABEL": "CCAPTION", "PROMPT": "CCAPTION",
	})},
	"BMPBUTTON": {classe: "SButton", mapa: map[string]string{
		"TYPE": "NTYPE", "ACTION": "BACTION", "ENABLE": "LENABLE", "OF": "OWND",
	}},
	"BITMAP": {classe: "TBitmap", mapa: l8Mapa(map[string]string{
		"NAME": "CRESNAME", "RESOURCE": "CRESNAME", "RESNAME": "CRESNAME", "FILE": "CBMPFILE",
		"FILENAME": "CBMPFILE", "DISK": "CBMPFILE", "NOBORDER": "LNOBORDER", "ON_CLICK": "BLCLICK",
		"ON_LEFT": "BLCLICK", "ON_RIGHT": "BRCLICK", "SCROLL": "LSCROLL", "ADJUST": "LADJUST",
	})},
	"FOLDER": {classe: "TFolder", mapa: l8Mapa(map[string]string{
		"PROMPT": "APROMPTS", "PROMPTS": "APROMPTS", "ITEMS": "APROMPTS", "DIALOGS": "ADIALOGS",
		"PAGE": "ADIALOGS", "PAGES": "ADIALOGS", "OPTION": "NOPTION",
	})},
	"TABS": {classe: "TTabs", mapa: l8Mapa(map[string]string{
		"PROMPT": "APROMPTS", "PROMPTS": "APROMPTS", "ITEMS": "APROMPTS", "ACTION": "BACTION",
		"EXECUTE": "BACTION", "OPTION": "NOPTION",
	})},
	"MSPANEL": {classe: "TPanel", mapa: l8Mapa(map[string]string{
		"PROMPT": "CTEXT", "CENTERED": "LCENTER", "RIGHT": "LRIGHT", "LOWERED": "LLOWERED", "RAISED": "LRAISED",
	})},
	"SCROLLBOX": {classe: "TScrollBox", mapa: l8Mapa(map[string]string{
		"SIZE": "NHEIGHT,NWIDTH", "VERTICAL": "LVERTICAL", "HORIZONTAL": "LHORIZONTAL", "BORDER": "LBORDER",
	})},
	"BTNBMP": {classe: "TBtnBmp2", mapa: l8Mapa(map[string]string{
		"NAME": "CRESNAME1,CRESNAME2", "RESNAME": "CRESNAME1,CRESNAME2", "RESOURCE": "CRESNAME1,CRESNAME2",
		"FILE": "CBMPFILE1,CBMPFILE2", "FILENAME": "CBMPFILE1,CBMPFILE2", "DISK": "CBMPFILE1,CBMPFILE2",
		"ACTION": "BACTION", "ADJUST": "LADJUST",
	})},
	"METER": {classe: "TMeter", mapa: l8Mapa(map[string]string{
		"TOTAL": "NTOTAL", "PROMPT": "CPROMPT", "NOPERCENTAGE": "LNOPERCENTAGE",
		"COLOR": "NCLRPANE,NCLRTEXT", "COLORS": "NCLRPANE,NCLRTEXT", "BARCOLOR": "NCLRBAR,NCLRBTEXT",
	})},
	"REPOSITORY": {classe: "TBmpRep", mapa: l8Mapa(map[string]string{
		"ENTRY": "CRESNAME", "RESOURCE": "CRESNAME", "NOBORDER": "LNOBORDER", "ON_CLICK": "BLCLICK",
		"ON_LEFT": "BLCLICK", "ON_RIGHT": "BRCLICK", "SCROLL": "LSCROLL", "ADJUST": "LADJUST", "FILE": "CFILENAME",
	})},
	"MSGRAPHIC": {classe: "TMSGraphic", mapa: l8Mapa(nil)},
}

func init() {
	l8Verbos["MSCOMBOBOX"] = l8Verbos["COMBOBOX"]
	l8Verbos["COMBOZEUS"] = l8Verbos["COMBOBOX"]
	l8Verbos["JPEG"] = &l8Verbo{classe: "TBitmap", mapa: l8Verbos["BITMAP"].mapa,
		fixo: map[string]advplrt.Value{"LNOBORDER": advplrt.True, "LJPEG": advplrt.True}}
	l8Verbos["ICON"] = &l8Verbo{classe: "TBitmap", mapa: l8Verbos["BITMAP"].mapa,
		fixo: map[string]advplrt.Value{"NWIDTH": advplrt.NewNumber(32), "NHEIGHT": advplrt.NewNumber(32),
			"LNOBORDER": advplrt.True, "LICON": advplrt.True}}
}

// l8Pares lê os pares (rótulo, valor) a partir de `ini`. O valor de rótulo que
// não é retorno de chamada e vem em bloco (o parser embrulha para ser lazy) é
// avaliado aqui; erro na avaliação (constante de cor indefinida) vira Nil.
func (v *VM) l8Pares(args []advplrt.Value, ini int) map[string]advplrt.Value {
	m := map[string]advplrt.Value{}
	for i := ini; i+1 < len(args); i += 2 {
		rot := strings.ToUpper(advplrt.ToString(args[i]))
		val := args[i+1]
		if isBlock(val) && !l8Callback(rot) && rot != "VARGET" && rot != "VARSET" && rot != "FIELDS" {
			r, err := v.callBlockSync(val)
			if err != nil || r == nil {
				r = advplrt.Nil
			}
			val = advplrt.Deref(r)
		}
		m[rot] = val
	}
	return m
}

// l8Callback: cláusulas cujo valor é um bloco que fica guardado.
func l8Callback(rot string) bool {
	switch rot {
	case "VALID", "WHEN", "ACTION", "BACK", "NEXT", "FINISH", "EXEC", "DOUBLECLICK", "HEADERCLICK",
		"BLOCK", "ONSTOP", "EXECUTE":
		return true
	}
	return strings.HasPrefix(rot, "ON_")
}

// l8Aplica distribui as cláusulas pelos parâmetros do New() do verbo.
func (v *VM) l8Aplica(vb *l8Verbo, row, col advplrt.Value, pares map[string]advplrt.Value) (*advplrt.ObjectValue, *l8Ctl) {
	obj := l8Novo(vb.classe)
	c := obj.Native.(*l8Ctl)
	pos := make([]advplrt.Value, len(c.cls.params))
	poe := func(nome string, x advplrt.Value) {
		if i := c.pos(nome); i >= 0 {
			pos[i] = x
		}
	}
	poe("NTOP", row)
	poe("NLEFT", col)
	for rot, x := range pares {
		alvo, ok := vb.mapa[rot]
		if !ok {
			continue
		}
		nomes := strings.Split(alvo, ",")
		if len(nomes) == 1 {
			poe(nomes[0], x)
			continue
		}
		a := arr(x)
		for i, nm := range nomes {
			if i < len(a) {
				poe(nm, a[i])
			} else if len(a) == 0 && i == 0 && !advplrt.IsNil(x) {
				poe(nm, x)
			}
		}
	}
	for nm, x := range vb.fixo {
		poe(nm, x)
	}
	c.vget, c.vset = pares["VARGET"], pares["VARSET"]
	c.preenche(obj, pos)
	for nm, x := range vb.fixo { // propriedade que o New() não tem (LJPEG, LICON)
		if c.pos(nm) < 0 {
			obj.SetProp(nm, x)
		}
	}
	// cláusulas sem parâmetro no New() ficam como propriedade com o próprio nome
	for rot, x := range pares {
		if _, ok := vb.mapa[rot]; !ok && rot != "VARGET" && rot != "VARSET" {
			obj.SetProp(rot, x)
		}
	}
	c.inicia(v, obj)
	return obj, c
}

func (v *VM) registerLeva8bAt(n map[string]nativeFn) {
	for verbo, vb := range l8Verbos {
		verbo, vb := verbo, vb
		n["AT_"+verbo] = func(args []advplrt.Value) (advplrt.Value, error) {
			pares := v.l8Pares(args, 2)
			// LISTBOX ... FIELDS: lista sobre alias/array (TWBrowse), o bLine é o bloco dos campos.
			if _, campos := pares["FIELDS"]; verbo == "LISTBOX" && (campos || pares["ALIAS"] != nil) {
				return v.l8Browse(getArg(args, 0), getArg(args, 1), pares)
			}
			obj, _ := v.l8Aplica(vb, getArg(args, 0), getArg(args, 1), pares)
			return obj, nil
		}
	}

	// controles sem tabela própria: objeto genérico com NTOP/NLEFT e as cláusulas como propriedades.
	for _, verbo := range []string{"BROWSE", "SPLITTER", "TOOLBOX", "WORKTIME", "SPINBOX", "SLIDER", "SHORTCUT",
		"SCROLLBAR", "OVLBUTTON", "MULTIBUTTON", "HBUTTON", "EDITOR", "CALENDGRID", "BTNAUTFMT", "ANIMATION", "MSGRAPH"} {
		verbo := verbo
		n["AT_"+verbo] = func(args []advplrt.Value) (advplrt.Value, error) {
			classe := "T" + verbo[:1] + strings.ToLower(verbo[1:])
			if verbo == "BROWSE" {
				classe = "TCBrowse"
			}
			o := advplrt.NewObject(classe, nil)
			o.Native = &l8Ctl{}
			o.SetProp("NTOP", getArg(args, 0))
			o.SetProp("NLEFT", getArg(args, 1))
			for rot, x := range v.l8Pares(args, 2) {
				if rot == "VARGET" || rot == "VARSET" {
					continue
				}
				o.SetProp(rot, x)
			}
			return o, nil
		}
	}

	// @ l,c CLEAR [TO l2,c2]: limpa a tela do console; sem console aqui, não faz nada.
	n["AT_CLEAR"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }

	// VTSAY/VTGET (coletor de dados): sem terminal, o texto fica no buffer do VT e a
	// variável do VTGET não é lida do teclado.
	n["AT_VTSAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		e := v.l8Est()
		e.vt = append(e.vt, advplrt.ToString(getArg(args, 2)))
		return advplrt.Nil, nil
	}
	n["AT_VTGET"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
}

// l8Browse cria a lista de campos (`LISTBOX ... FIELDS`) como TWBrowse, com os
// mesmos argumentos que o #xcommand passa ao New(). Havendo diálogo, a lista
// entra nele (a tela web a desenha); sem diálogo guarda só o estado.
func (v *VM) l8Browse(row, col advplrt.Value, p map[string]advplrt.Value) (advplrt.Value, error) {
	tam := arr(p["SIZE"])
	lista := func(x advplrt.Value) advplrt.Value {
		if x == nil {
			return advplrt.Nil
		}
		if _, ok := x.(*advplrt.ArrayValue); ok {
			return x
		}
		return advplrt.NewArray([]advplrt.Value{x})
	}
	cab := p["HEADER"]
	if cab == nil {
		cab = p["HEADERS"]
	}
	if cab == nil {
		cab = p["HEAD"]
	}
	if cab == nil {
		cab = p["TITLE"]
	}
	sizes := p["SIZES"]
	if sizes == nil {
		sizes = p["FIELDSIZES"]
	}
	if sizes == nil {
		sizes = p["COLSIZES"]
	}
	oWnd := p["OF"]
	if oWnd == nil {
		oWnd = p["DIALOG"]
	}
	// bLine = {|| {campo1, campo2}}: o parser já entrega o bloco de FIELDS
	bline := p["FIELDS"]
	pos := []advplrt.Value{row, col, at(tam, 0), at(tam, 1), bline, lista(cab), lista(sizes), oWnd,
		p["SELECT"], p["FOR"], p["TO"], p["ON_CHANGE"], p["ON_DBLCLICK"], p["ON_RIGHT"], p["FONT"], p["CURSOR"],
		nil, nil, p["MESSAGE"], advplrt.False, p["ALIAS"]}
	for i, x := range pos {
		if x == nil {
			pos[i] = advplrt.Nil
		}
	}
	if v.dialogOf(oWnd) != nil {
		o, err := v.callNat("TWBROWSE")
		if err != nil {
			return advplrt.Nil, err
		}
		ob := o.(*advplrt.ObjectValue)
		if err := v.callNativeMethod(ob, "NEW", pos); err != nil {
			return advplrt.Nil, err
		}
		v.pop()
		if vg := p["VARGET"]; vg != nil {
			ob.SetProp("NAT", advplrt.NewNumber(1))
		}
		return ob, nil
	}
	obj := l8Novo("TWBrowse")
	c := obj.Native.(*l8Ctl)
	c.preenche(obj, pos)
	c.vget, c.vset = p["VARGET"], p["VARSET"]
	obj.SetProp("NAT", advplrt.NewNumber(1))
	return obj, nil
}
