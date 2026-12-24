package vm

// Leva 8B — comandos de interface (`@ l,c LISTBOX/CHECKBOX/COMBOBOX/RADIO/...`,
// `DEFINE WIZARD/TIMER/BUTTONBAR/...`, `SET KEY`, `MENU ITEM`) ligados às
// classes de tela. A semântica é a dos #xcommand oficiais: cada comando cria
// o objeto com os mesmos argumentos que o #xcommand passa ao New(), atribui à
// variável indicada (feito pelo parser) e liga a variável de VAR por um par
// getter/setter (o bSETGET do Protheus).
//
// Sem interface (headless) o objeto existe e guarda estado, sem desenhar. No
// modo web só os botões (BMPBUTTON, BTNBMP, DEFINE BUTTON) e as grades
// (LISTBOX ... FIELDS, por TWBrowse) aparecem no diálogo, como as classes de
// tela já existentes; o resto só guarda estado.

import (
	"fmt"
	"slices"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l8Estado é o estado da VM destes comandos.
type l8Estado struct {
	teclas map[float64]advplrt.Value // SetKey: tecla -> bloco
	itens  []*advplrt.ObjectValue    // MENU ITEM em construção
	vt     []string                  // saída do VTSAY/VTGET (coletor de dados)
}

func (v *VM) l8Est() *l8Estado {
	if v.l8 == nil {
		v.l8 = &l8Estado{teclas: map[float64]advplrt.Value{}}
	}
	return v.l8
}

// l8Classe descreve uma classe de controle: os nomes (maiúsculos) das posições
// do New() do Protheus. "BSETGET" marca o bloco que liga a variável.
type l8Classe struct {
	nome   string
	params []string
}

var l8Classes = map[string]*l8Classe{}

func init() {
	def := func(nome string, params ...string) {
		l8Classes[strings.ToUpper(nome)] = &l8Classe{nome, params}
	}
	def("TListBox", "NTOP", "NLEFT", "BSETGET", "AITEMS", "NWIDTH", "NHEIGHT", "BCHANGE", "OWND", "BVALID",
		"NCLRTEXT", "NCLRPANE", "LPIXEL", "LDESIGN", "BLDBLCLICK", "OFONT", "CMSG", "LUPDATE", "BWHEN",
		"ABITMAPS", "BBMPSELECT", "LMULTI", "LSORT", "BRCLICK")
	def("TCheckBox", "NTOP", "NLEFT", "CCAPTION", "BSETGET", "OWND", "NWIDTH", "NHEIGHT", "NHELPID", "BCLICK",
		"OFONT", "BVALID", "NCLRTEXT", "NCLRPANE", "LDESIGN", "LPIXEL", "CMSG", "LUPDATE", "BWHEN")
	def("TComboBox", "NTOP", "NLEFT", "BSETGET", "AITEMS", "NWIDTH", "NHEIGHT", "OWND", "NHELPID", "BCHANGE",
		"BVALID", "NCLRTEXT", "NCLRPANE", "LPIXEL", "OFONT", "CMSG", "LUPDATE", "BWHEN", "LDESIGN",
		"ACBITMAPS", "BBMPSELECT", "UPARAM21", "CVARNAME")
	def("TRadMenu", "NTOP", "NLEFT", "AITEMS", "BSETGET", "OWND", "AHELPIDS", "BCHANGE", "NCLRTEXT", "NCLRPANE",
		"CMSG", "LUPDATE", "BWHEN", "NWIDTH", "NHEIGHT", "BVALID", "LDESIGN", "LLOOK3D", "LPIXEL")
	def("TGroup", "NTOP", "NLEFT", "NBOTTOM", "NRIGHT", "CCAPTION", "OWND", "NCLRTEXT", "NCLRPANE", "LPIXEL", "LDESIGN")
	def("TBitmap", "NTOP", "NLEFT", "NWIDTH", "NHEIGHT", "CRESNAME", "CBMPFILE", "LNOBORDER", "OWND", "BLCLICK",
		"BRCLICK", "LSCROLL", "LADJUST", "OCURSOR", "CMSG", "LUPDATE", "BWHEN", "LPIXEL", "BVALID", "LDESIGN")
	def("TBmpRep", "NTOP", "NLEFT", "NWIDTH", "NHEIGHT", "CRESNAME", "LNOBORDER", "OWND", "BLCLICK", "BRCLICK",
		"LSCROLL", "LADJUST", "OCURSOR", "CMSG", "LUPDATE", "BWHEN", "LPIXEL", "BVALID", "LDESIGN", "CFILENAME")
	def("TFolder", "NTOP", "NLEFT", "APROMPTS", "ADIALOGS", "OWND", "NOPTION", "NCLRTEXT", "NCLRPANE", "LPIXEL",
		"LDESIGN", "NWIDTH", "NHEIGHT", "CMSG")
	def("TTabs", "NTOP", "NLEFT", "APROMPTS", "BACTION", "OWND", "NOPTION", "NCLRTEXT", "NCLRPANE", "LPIXEL",
		"LDESIGN", "NWIDTH", "NHEIGHT", "CMSG")
	def("TPanel", "NTOP", "NLEFT", "CTEXT", "OWND", "OFONT", "LCENTER", "LRIGHT", "NCLRTEXT", "NCLRPANE",
		"NWIDTH", "NHEIGHT", "LLOWERED", "LRAISED")
	def("TScrollBox", "OWND", "NTOP", "NLEFT", "NHEIGHT", "NWIDTH", "LVERTICAL", "LHORIZONTAL", "LBORDER")
	def("TMeter", "NTOP", "NLEFT", "BSETGET", "NTOTAL", "OWND", "NWIDTH", "NHEIGHT", "LUPDATE", "LPIXEL", "OFONT",
		"CPROMPT", "LNOPERCENTAGE", "NCLRPANE", "NCLRTEXT", "NCLRBAR", "NCLRBTEXT", "LDESIGN")
	def("TBtnBmp2", "NTOP", "NLEFT", "NWIDTH", "NHEIGHT", "CRESNAME1", "CRESNAME2", "CBMPFILE1", "CBMPFILE2",
		"BACTION", "OWND", "CMSG", "BWHEN", "LADJUST", "LUPDATE")
	def("SButton", "NTOP", "NLEFT", "NTYPE", "BACTION", "UPARAM5", "LENABLE")
	def("TMSGraphic", "NTOP", "NLEFT", "OWND", "OFONT", "NCLRTEXT", "NCLRPANE", "NWIDTH", "NHEIGHT")
	def("TTimer", "NINTERVAL", "BACTION", "OWND")
	def("TBar", "OWND", "NWIDTH", "NHEIGHT", "L3D", "CMODE", "OCURSOR", "UPARAM7", "LNOAUTOADJUST")
	def("TMsgItem", "OMSGBAR", "CMSG", "NSIZE", "OFONT", "NCLRTEXT", "NCLRPANE", "LUPDATE", "BACTION")
	def("TMsgBar", "OWND", "CMSG", "LCENTER", "LCLOCK", "LDATE", "LKBD", "NCLRTEXT", "NCLRPANE", "OFONT", "LINSET")
	def("TBtnBmp", "CRESNAME1", "CRESNAME2", "CBMPFILE1", "CBMPFILE2", "CMSG", "BACTION", "LGROUP", "OBAR",
		"LADJUST", "BWHEN", "CTOOLTIP", "LPRESSED", "BDROP", "CACTION", "NPOS", "CPROMPT", "OFONT",
		"CRESNAME3", "CBMPFILE3", "LBORDER")
	def("TPages", "NID", "OWND", "ADIALOGS")
	def("TWBrowse", "NTOP", "NLEFT", "NWIDTH", "NHEIGHT", "BLINE", "AHEADERS", "ACOLSIZES", "OWND", "CFIELD",
		"UVALUE1", "UVALUE2", "BCHANGE", "BLDBLCLICK", "BRCLICK", "OFONT", "OCURSOR", "NCLRTEXT", "NCLRPANE",
		"CMSG", "LUPDATE", "CALIAS", "LPIXEL", "BWHEN", "LDESIGN", "BVALID", "BLCLICK", "BACTION")
}

// l8Ctl é o estado Go de um controle de tela; o resto fica nas Props do objeto.
type l8Ctl struct {
	cls        *l8Classe
	vget, vset advplrt.Value // getter e setter da variável (VARGET/VARSET)
	bset       advplrt.Value // bSetGet de New() chamado direto
	numVar     bool          // a variável guarda o índice (número) e não o texto
}

// l8Novo cria o objeto de uma classe de controle.
func l8Novo(classe string) *advplrt.ObjectValue {
	cls := l8Classes[strings.ToUpper(classe)]
	nome := classe
	if cls != nil {
		nome = cls.nome
	}
	o := advplrt.NewObject(nome, nil)
	o.Native = &l8Ctl{cls: cls}
	return o
}

// l8Pos devolve o índice do parâmetro (-1 se a classe não o tem).
func (c *l8Ctl) pos(nome string) int {
	if c.cls == nil {
		return -1
	}
	for i, p := range c.cls.params {
		if p == nome {
			return i
		}
	}
	return -1
}

func (c *l8Ctl) temVar() bool {
	return (c.vget != nil && isBlock(c.vget)) || isBlock(c.bset)
}

// varGet lê a variável ligada.
func (c *l8Ctl) varGet(v *VM) advplrt.Value {
	var b advplrt.Value
	switch {
	case c.vget != nil && isBlock(c.vget):
		b = c.vget
	case isBlock(c.bset):
		b = c.bset
	default:
		return advplrt.Nil
	}
	r, err := v.callBlockSync(b)
	if err != nil || r == nil {
		return advplrt.Nil
	}
	return advplrt.Deref(r)
}

// varSet grava na variável ligada (sem setter, não faz nada).
func (c *l8Ctl) varSet(v *VM, x advplrt.Value) error {
	switch {
	case c.vset != nil && isBlock(c.vset):
		_, err := v.callBlockSync(c.vset, x)
		return err
	case isBlock(c.bset):
		_, err := v.callBlockSync(c.bset, x)
		return err
	}
	return nil
}

// l8Padrao é o valor das propriedades que o New() não recebeu: lógicos .F.
func l8Padrao(nome string) advplrt.Value {
	if strings.HasPrefix(nome, "L") {
		return advplrt.False
	}
	return advplrt.Nil
}

// l8Preenche grava os argumentos posicionais do New() nas propriedades.
func (c *l8Ctl) preenche(obj *advplrt.ObjectValue, args []advplrt.Value) {
	if c.cls == nil {
		return
	}
	for i, p := range c.cls.params {
		if p == "BSETGET" {
			if i < len(args) {
				c.bset = args[i]
			}
			continue
		}
		if i < len(args) && args[i] != nil && !advplrt.IsNil(args[i]) {
			obj.SetProp(p, args[i])
		} else {
			obj.SetProp(p, l8Padrao(p))
		}
	}
}

// l8Itens normaliza a lista de itens: array, ou texto único vira array de 1.
func l8Itens(x advplrt.Value) *advplrt.ArrayValue {
	switch t := x.(type) {
	case *advplrt.ArrayValue:
		return t
	case *advplrt.StringValue:
		return advplrt.NewArray([]advplrt.Value{t})
	}
	return advplrt.NewArray(nil)
}

// l8ChaveItem: item "1=Sim" tem chave "1" e texto "Sim"; sem "=", a chave é o texto.
func l8ChaveItem(it string) string {
	if i := strings.Index(it, "="); i > 0 {
		return it[:i]
	}
	return it
}

// inicia dá o estado inicial depois do New: itens normalizados e seleção
// lida da variável.
func (c *l8Ctl) inicia(v *VM, obj *advplrt.ObjectValue) {
	if c.cls == nil {
		return
	}
	switch c.cls.nome {
	case "TListBox", "TComboBox":
		itens := l8Itens(obj.Props["AITEMS"])
		obj.SetProp("AITEMS", itens)
		cur := c.varGet(v)
		_, c.numVar = cur.(*advplrt.NumberValue)
		n := 0
		if c.numVar {
			n = int(advplrt.ToFloat(cur))
		} else if s := strings.TrimSpace(advplrt.ToString(cur)); s != "" {
			for i, it := range itens.Elements {
				t := advplrt.ToString(it)
				if strings.TrimSpace(t) == s || strings.TrimSpace(l8ChaveItem(t)) == s {
					n = i + 1
					break
				}
			}
		}
		if n < 1 && len(itens.Elements) > 0 {
			n = 1
		}
		if n > len(itens.Elements) {
			n = len(itens.Elements)
		}
		obj.SetProp("NAT", advplrt.NewNumber(float64(n)))
	case "TRadMenu":
		obj.SetProp("AITEMS", l8Itens(obj.Props["AITEMS"]))
		n := 1.0
		if x, ok := c.varGet(v).(*advplrt.NumberValue); ok {
			n = x.Val
		}
		obj.SetProp("NOPTION", advplrt.NewNumber(n))
	case "TCheckBox":
		obj.SetProp("LCHECKED", advplrt.NewBool(advplrt.ToBool(c.varGet(v))))
	case "TMeter":
		if x, ok := c.varGet(v).(*advplrt.NumberValue); ok {
			obj.SetProp("NPOS", x)
		} else {
			obj.SetProp("NPOS", advplrt.NewNumber(0))
		}
	case "TFolder", "TPages":
		prompts := l8Itens(obj.Props["APROMPTS"])
		n := len(prompts.Elements)
		if d := l8Itens(obj.Props["ADIALOGS"]); len(d.Elements) > n {
			n = len(d.Elements)
		}
		dlg := v.dialogOf(obj.Props["OWND"])
		pags := make([]advplrt.Value, n)
		for i := range pags {
			pags[i] = dlgObj(dlg) // cada aba é uma janela-mãe onde os controles caem
			if dlg == nil {
				pags[i] = advplrt.NewObject("TPanel", nil)
			}
		}
		obj.SetProp("ADIALOGS", advplrt.NewArray(pags))
		obj.SetProp("APROMPTS", prompts)
		if _, ok := obj.Props["NOPTION"].(*advplrt.NumberValue); !ok {
			obj.SetProp("NOPTION", advplrt.NewNumber(1))
		}
	case "TTimer":
		obj.SetProp("LACTIVE", advplrt.False)
	case "TTabs":
		obj.SetProp("APROMPTS", l8Itens(obj.Props["APROMPTS"]))
		if _, ok := obj.Props["NOPTION"].(*advplrt.NumberValue); !ok {
			obj.SetProp("NOPTION", advplrt.NewNumber(1))
		}
	case "SButton", "TBtnBmp2", "TBtnBmp":
		c.botao(v, obj)
	}
}

// rótulos dos botões bitmap do rwmake (SButton): tipo -> texto.
var l8TipoBotao = map[int]string{1: "OK", 2: "Cancelar", 3: "Ajuda", 4: "Salvar", 5: "Parâmetros", 6: "Imprimir"}

// botao põe o botão no diálogo (tela web); o resto só guarda estado.
func (c *l8Ctl) botao(v *VM, obj *advplrt.ObjectValue) {
	act := obj.Props["BACTION"]
	if !isBlock(act) {
		return
	}
	var d *webDialog
	switch c.cls.nome {
	case "TBtnBmp":
		if bar, ok := obj.Props["OBAR"].(*advplrt.ObjectValue); ok {
			d = v.dialogOf(bar.Props["OWND"])
		} else {
			d = v.curDialog
		}
	default:
		d = v.dialogOf(obj.Props["OWND"])
	}
	if d == nil {
		return
	}
	txt := ""
	switch c.cls.nome {
	case "SButton":
		n := int(advplrt.ToFloat(obj.Props["NTYPE"]))
		if t, ok := l8TipoBotao[n]; ok {
			txt = t
		} else {
			txt = fmt.Sprintf("Botão %d", n)
		}
	default:
		for _, k := range []string{"CPROMPT", "CMSG", "CTOOLTIP", "CRESNAME1"} {
			if s := strings.TrimSpace(advplrt.ToString(obj.Props[k])); s != "" {
				txt = s
				break
			}
		}
		if txt == "" {
			txt = "Botão"
		}
	}
	addDlgButton(d, txt, act)
}

// NativeCallMethod: New() posicional e os métodos dos controles. Método sem
// efeito na tela (Refresh, SetFocus, Show, Hide...) devolve Nil, como as
// demais classes de tela do X-Polio.
func (c *l8Ctl) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	if method == "NEW" {
		c.preenche(obj, args)
		c.inicia(v, obj)
		return obj, nil
	}
	nome := ""
	if c.cls != nil {
		nome = c.cls.nome
	}
	switch method {
	case "ISENABLED", "LACTIVE":
		return advplrt.True, nil
	case "CLASSNAME":
		return advplrt.NewString(obj.ClassName), nil
	}
	if nome != "TWBrowse" && !l8SemEfeito[method] && !l8Tratados[nome][method] {
		return advplrt.Nil, errSemMetodo(obj, method)
	}
	switch nome {
	case "TListBox", "TComboBox":
		return c.metodoLista(v, obj, method, args)
	case "TRadMenu":
		if method == "SETOPTION" || method == "SELECT" {
			n := advplrt.ToFloat(getArg(args, 0))
			obj.SetProp("NOPTION", advplrt.NewNumber(n))
			return advplrt.Nil, c.varSet(v, advplrt.NewNumber(n))
		}
	case "TCheckBox":
		switch method {
		case "SETCHECK", "CHECK":
			l := optBool(args, 0, true)
			obj.SetProp("LCHECKED", advplrt.NewBool(l))
			return advplrt.Nil, c.varSet(v, advplrt.NewBool(l))
		case "SETTEXT":
			obj.SetProp("CCAPTION", getArg(args, 0))
		}
	case "TMeter":
		switch method {
		case "SET":
			obj.SetProp("NPOS", getArg(args, 0))
			return advplrt.Nil, c.varSet(v, getArg(args, 0))
		case "SETTOTAL":
			obj.SetProp("NTOTAL", getArg(args, 0))
		}
	case "TFolder", "TPages", "TTabs":
		switch method {
		case "SETOPTION":
			n := advplrt.ToFloat(getArg(args, 0))
			obj.SetProp("NOPTION", advplrt.NewNumber(n))
			if nome == "TTabs" && isBlock(obj.Props["BACTION"]) {
				_, err := v.callBlockSync(obj.Props["BACTION"], advplrt.NewNumber(n))
				return advplrt.Nil, err
			}
		case "ADDITEM":
			p := l8Itens(obj.Props["APROMPTS"])
			p.Elements = append(p.Elements, getArg(args, 0))
			obj.SetProp("APROMPTS", p)
			if d, ok := obj.Props["ADIALOGS"].(*advplrt.ArrayValue); ok && nome == "TFolder" {
				d.Elements = append(d.Elements, dlgObj(v.dialogOf(obj.Props["OWND"])))
			}
		}
	case "TTimer":
		switch method {
		case "ACTIVATE":
			obj.SetProp("LACTIVE", advplrt.True)
			if d := v.dialogOf(obj.Props["OWND"]); d != nil && !slices.Contains(d.timers, obj) {
				d.timers = append(d.timers, obj)
			}
		case "DEACTIVATE":
			obj.SetProp("LACTIVE", advplrt.False)
		case "SETINTERVAL":
			obj.SetProp("NINTERVAL", getArg(args, 0))
		}
	case "TBar":
		if method == "NEWBAR" {
			return obj, nil
		}
	case "TBtnBmp":
		if method == "NEWBAR" {
			c.preenche(obj, args)
			c.inicia(v, obj)
			return obj, nil
		}
	case "TBitmap", "TBmpRep":
		switch method {
		case "LOAD", "SETBMP":
			obj.SetProp("CRESNAME", getArg(args, 0))
			if len(args) > 1 {
				obj.SetProp("CBMPFILE", getArg(args, 1))
			}
		}
	case "TWBrowse":
		return advplrt.Nil, nil
	}
	return advplrt.Nil, nil
}

// metodoLista: TListBox/TComboBox (itens + seleção).
func (c *l8Ctl) metodoLista(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	itens := l8Itens(obj.Props["AITEMS"])
	sel := func(n int) error {
		if n < 1 || n > len(itens.Elements) {
			return nil
		}
		obj.SetProp("NAT", advplrt.NewNumber(float64(n)))
		if c.numVar {
			return c.varSet(v, advplrt.NewNumber(float64(n)))
		}
		t := advplrt.ToString(itens.Elements[n-1])
		if c.cls.nome == "TComboBox" {
			t = l8ChaveItem(t)
		}
		return c.varSet(v, advplrt.NewString(t))
	}
	switch method {
	case "ADD":
		itens.Elements = append(itens.Elements, getArg(args, 0))
		obj.SetProp("AITEMS", itens)
	case "DEL":
		n := int(advplrt.ToFloat(getArg(args, 0)))
		if n >= 1 && n <= len(itens.Elements) {
			itens.Elements = append(itens.Elements[:n-1], itens.Elements[n:]...)
		}
	case "MODIFY":
		n := int(advplrt.ToFloat(getArg(args, 1)))
		if n >= 1 && n <= len(itens.Elements) {
			itens.Elements[n-1] = getArg(args, 0)
		}
	case "RESET":
		itens.Elements = nil
		obj.SetProp("NAT", advplrt.NewNumber(0))
	case "SETITEMS":
		obj.SetProp("AITEMS", l8Itens(getArg(args, 0)))
	case "LEN":
		return advplrt.NewNumber(float64(len(itens.Elements))), nil
	case "SELECT", "SETOPTION":
		return advplrt.Nil, sel(int(advplrt.ToFloat(getArg(args, 0))))
	case "GETSELTEXT":
		n := int(advplrt.ToFloat(obj.Props["NAT"]))
		if n >= 1 && n <= len(itens.Elements) {
			return itens.Elements[n-1], nil
		}
		return advplrt.NewString(""), nil
	}
	return advplrt.Nil, nil
}

// l8Registra põe as funções de classe (TListBox() etc.) e os comandos.
func (v *VM) registerLeva8bTela(n map[string]nativeFn) {
	for key, cls := range l8Classes {
		key, cls := key, cls
		if _, existe := n[key]; existe {
			continue // classes que as levas anteriores já implementam (TMeter, TBtnBmp2) seguem as delas
		}
		n[key] = func(args []advplrt.Value) (advplrt.Value, error) { return l8Novo(cls.nome), nil }
	}
	v.registerLeva8bAt(n)
	v.registerLeva8bDefine(n)
	v.registerLeva8bDiversos(n)
}

// Métodos dos controles da leva 8b: o que não está aqui nem em l8Tratados dá
// o erro medido (Cannot find method CLASSE:METODO, GenCode 13). A lista saiu
// dos métodos chamados nos fontes reais sobre esses controles.
// ponytail: lista fechada; método legítimo que faltar vira erro — some aqui.
var l8SemEfeito = metodos(append([]string{"CTRLREFRESH", "SETFONT", "SET3DLOOK", "UPDATEBUFFER",
	"SETHEIGHT", "SETWIDTH", "SETTEXTALIGN", "SETCOLOR", "FREECHILDREN", "READCLIENTCOORS", "MOVE",
	"DRAWSELECT", "FORCEREFRESH", "SETEMPTY", "LOADBITMAP", "LOADBMP", "EXTRACT", "SHOWPAGE",
	"ENABLEITEM", "DISABLEITEM", "SETMSG", "SETTEXT", "ASSIGN", "GOTOP", "GOBOTTOM", "GODOWN", "GOUP",
	"SETPOPUP", "COORSUPDATE", "ALIGN"}, telaComum...)...)

// l8Tratados: métodos com case próprio em NativeCallMethod/metodoLista.
var l8Tratados = map[string]map[string]bool{
	"TListBox":  metodos("ADD", "DEL", "MODIFY", "RESET", "SETITEMS", "SETARRAY", "LEN", "SELECT", "SETOPTION", "GETSELTEXT"),
	"TComboBox": metodos("ADD", "DEL", "MODIFY", "RESET", "SETITEMS", "LEN", "SELECT", "SETOPTION", "GETSELTEXT", "SET"),
	"TRadMenu":  metodos("SETOPTION", "SELECT"),
	"TCheckBox": metodos("SETCHECK", "CHECK"),
	"TMeter":    metodos("SET", "SETTOTAL"),
	"TFolder":   metodos("SETOPTION", "ADDITEM"),
	"TPages":    metodos("SETOPTION", "ADDITEM"),
	"TTabs":     metodos("SETOPTION", "ADDITEM"),
	"TTimer":    metodos("ACTIVATE", "DEACTIVATE", "SETINTERVAL"),
	"TBar":      metodos("NEWBAR"),
	"TBtnBmp":   metodos("NEWBAR"),
	"TBitmap":   metodos("LOAD", "SETBMP"),
	"TBmpRep":   metodos("LOAD", "SETBMP"),
}
