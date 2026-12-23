package vm

// Leva 5 — grupo tela: MsGetDados, FWDialogModal, FWLayer, TWBrowse/TCBrowse,
// GetWndDefault, SysRefresh, MsProcTxt, FilBrowse/EndFilBrw.
//
// Todos reusam os controles que o diálogo já sabe desenhar (grid, button):
// nenhum tipo de controle novo. Os objetos guardam o estado em obj.Native
// (telaObj, via nativeBaseMethodHandler), sem caso novo no switch de
// callNativeMethodOn.

import (
	"fmt"
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// telaObj é o estado Go dos objetos de tela desta leva; kind: getdados |
// browse | modal | layer.
type telaObj struct {
	kind string
	id   int
	dlg  *webDialog
	g    *gridState

	// MsGetDados
	linhaOk, tudoOk advplrt.Value

	// TWBrowse/TCBrowse
	obj     *advplrt.ObjectValue
	bLine   advplrt.Value
	headers []string
	sizes   []float64
}

// dlgObj embrulha o diálogo num objeto MsDialog: é o "painel" devolvido por
// GetPanelMain/GetColPanel..., e os controles criados nele caem no diálogo.
func dlgObj(d *webDialog) advplrt.Value {
	if d == nil {
		return advplrt.Nil
	}
	o := advplrt.NewObject("MsDialog", nil)
	o.Native = d
	return o
}

// addGridControl põe a grade no diálogo (a posição vertical ordena os controles).
func addGridControl(d *webDialog, g *gridState, y float64) *dlgControl {
	ctl := &dlgControl{Kind: "grid", Name: fmt.Sprintf("__GRID%d", len(d.controls)), Y: y, grid: g}
	d.controls = append(d.controls, ctl)
	return ctl
}

// dynVal lê uma variável Private/Public pelo nome (Nil se não existe).
func (v *VM) dynVal(name string) advplrt.Value {
	if x, ok := v.dynEnv[name]; ok && x != nil {
		return advplrt.Deref(x)
	}
	return advplrt.Nil
}

// emptyGridArray: a grade de array nunca pode ficar com array nil (cairia
// na leitura do SX3 de um alias vazio).
func emptyGridArray(x advplrt.Value) *advplrt.ArrayValue {
	if a, ok := x.(*advplrt.ArrayValue); ok {
		return a
	}
	return advplrt.NewArray(nil)
}

// headerCols monta as colunas de um aHeader do Protheus:
// {cTitulo, cCampo, cPicture, nTamanho, nDecimais, cValid, cUsado, cTipo}.
// O dado de cada coluna é o elemento i do aCols (campo = índice 1-based).
func headerCols(h advplrt.Value) []gridCol {
	var cols []gridCol
	for i, e := range arr(h) {
		c := arr(e)
		cols = append(cols, gridCol{
			field: strconv.Itoa(i + 1),
			title: strings.TrimSpace(advplrt.ToString(at(c, 0))),
			pict:  strings.TrimSpace(advplrt.ToString(at(c, 2))),
			size:  int(advplrt.ToFloat(at(c, 3))),
			dec:   int(advplrt.ToFloat(at(c, 4))),
			tipo:  strings.TrimSpace(advplrt.ToString(at(c, 7))),
		})
	}
	return cols
}

// loadGetDados (re)lê as Private aHeader/aCols para dentro da grade.
func (v *VM) loadGetDados(st *telaObj, obj *advplrt.ObjectValue) {
	h, c := v.dynVal("AHEADER"), v.dynVal("ACOLS")
	st.g.cols = headerCols(h)
	st.g.array = emptyGridArray(c)
	obj.SetProp("AHEADER", h)
	obj.SetProp("ACOLS", c)
}

// numCols: quantas colunas a grade de array precisa (cabeçalhos; senão a
// largura da primeira linha).
func numCols(st *telaObj, a *advplrt.ArrayValue) int {
	if len(st.headers) > 0 {
		return len(st.headers)
	}
	if a != nil && len(a.Elements) > 0 {
		return len(arr(a.Elements[0]))
	}
	return 0
}

// browseCols: colunas do TWBrowse sobre array. O dado vem do bLine (avaliado
// na linha corrente) ou, sem ele, do elemento i da linha do array.
func (v *VM) browseCols(st *telaObj, a *advplrt.ArrayValue) []gridCol {
	n := numCols(st, a)
	cols := make([]gridCol, n)
	for i := range cols {
		// o dado sempre passa por L5TELACELULA: o bLine pode ser atribuído
		// depois do SetArray (oBrw:bLine := ...) e é lido na hora de desenhar
		cols[i] = gridCol{field: strconv.Itoa(i + 1), data: advplrt.NewString(fmt.Sprintf("L5TELACELULA(%d,%d)", st.id, i+1))}
		if i < len(st.headers) {
			cols[i].title = st.headers[i]
		}
	}
	return cols
}

// evalOk roda uma validação (bloco, expressão em texto ou vazio = .T.).
func (v *VM) evalOk(x advplrt.Value) (bool, error) {
	if x == nil || advplrt.IsNil(x) || (!isBlock(x) && strings.TrimSpace(advplrt.ToString(x)) == "") {
		return true, nil
	}
	r, err := v.evalGrid(x)
	if err != nil {
		return false, err
	}
	return advplrt.ToBool(r), nil
}

// NativeCallMethod despacha os métodos dos objetos de tela.
func (st *telaObj) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch st.kind {
	case "getdados":
		return st.getDadosMethod(v, obj, method, args)
	case "browse":
		return st.browseMethod(v, obj, method, args)
	case "modal":
		return st.modalMethod(v, obj, method, args)
	default:
		return st.layerMethod(v, obj, method, args)
	}
}

func (st *telaObj) nAt(obj *advplrt.ObjectValue) float64 {
	if n, ok := obj.Props["NAT"]; ok {
		return advplrt.ToFloat(n)
	}
	return 1
}

// ponytail: a grade não tem edição de célula (controle grid só mostra e
// escolhe a linha) e o runDialog não tem gancho de "OK": cLinhaOk/cTudoOk
// NÃO rodam sozinhos ao fechar nem impedem o fechamento. Rodam em
// oGet:LinhaOk()/oGet:TudoOk(), que o bOk do programa costuma chamar. aHeader/
// aCols são lidos no New e em Refresh/ForceRefresh; trocar a Private aCols
// por outro array sem Refresh não aparece na grade. Linhas deletadas
// (aCols[n][Len(aHeader)+1]) aparecem como as demais.
func (st *telaObj) getDadosMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		// New(nTop, nLeft, nBottom, nRight, nOpc, cLinhaOk, cTudoOk, cIniCpos,
		// lApagar, aAlter, nFreeze, lEmpty, nMax, cFieldOk, cSuperDel, uPar,
		// cDelOk, oWnd)
		st.linhaOk, st.tudoOk = getArg(args, 5), getArg(args, 6)
		d := v.dialogOf(getArg(args, 17))
		if d == nil {
			return advplrt.Nil, advplrt.NewError("MsGetDados: sem janela (DEFINE MSDIALOG) para a grade")
		}
		st.dlg = d
		st.g = &gridState{owner: obj}
		v.loadGetDados(st, obj)
		ctl := addGridControl(d, st.g, advplrt.ToFloat(getArg(args, 0)))
		// grade editável: aAlter (9), lApagar (8), nMax (12), cFieldOk (13 ou, no
		// MsGetDB, 14); o MsGetDB também aceita aHeader/aCols nos argumentos
		fieldOk := getArg(args, 13)
		if obj.ClassName == "MsGetDB" {
			fieldOk = getArg(args, 14)
		}
		v.l6EditNovo(ctl, obj, int(advplrt.ToFloat(getArg(args, 4))), st.linhaOk, st.tudoOk, fieldOk, getArg(args, 9),
			advplrt.ToBool(getArg(args, 8)), int(advplrt.ToFloat(getArg(args, 12))), func() (advplrt.Value, advplrt.Value) {
				return v.dynVal("AHEADER"), v.dynVal("ACOLS")
			})
		obj.SetProp("NAT", advplrt.NewNumber(1))
		obj.SetProp("OBROWSE", obj)
		return obj, nil
	case "FORCEREFRESH", "REFRESH":
		v.loadGetDados(st, obj)
		return advplrt.Nil, nil
	case "GOTOP":
		obj.SetProp("NAT", advplrt.NewNumber(1))
		return advplrt.Nil, nil
	case "GOBOTTOM":
		n := 1
		if st.g != nil && st.g.array != nil && len(st.g.array.Elements) > 0 {
			n = len(st.g.array.Elements)
		}
		obj.SetProp("NAT", advplrt.NewNumber(float64(n)))
		return advplrt.Nil, nil
	case "LINHAOK", "TUDOOK":
		// a linha escolhida vira a Private n antes de validar
		if _, ok := v.dynEnv["N"]; ok {
			v.dynEnv["N"] = advplrt.NewNumber(st.nAt(obj))
		}
		x := st.linhaOk
		if method == "TUDOOK" {
			x = st.tudoOk
		}
		ok, err := v.evalOk(x)
		return advplrt.NewBool(ok), err
	}
	return semEfeitoVal(obj, method, getDadosSemEfeito)
}

func (st *telaObj) browseMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		// New(nRow, nCol, nWidth, nHeight, bLine, aHeaders, aColSizes, oWnd,
		// cField, uValue1, uValue2, bChange, bLDblClick, bRClick, oFont,
		// oCursor, nClrFore, nClrBack, cMsg, uParam20, cAlias, ...)
		if isBlock(getArg(args, 4)) {
			st.bLine = getArg(args, 4)
		}
		for _, h := range arr(getArg(args, 5)) {
			st.headers = append(st.headers, strings.TrimSpace(advplrt.ToString(h)))
		}
		d := v.dialogOf(getArg(args, 7))
		if d == nil {
			return advplrt.Nil, advplrt.NewError(obj.ClassName + ": sem janela (DEFINE MSDIALOG) para a lista")
		}
		st.dlg = d
		st.g = &gridState{owner: obj}
		st.obj = obj
		if alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 20, ""))); alias != "" {
			st.g.alias = alias
		} else {
			st.g.array = emptyGridArray(nil)
			st.g.cols = v.browseCols(st, st.g.array)
		}
		addGridControl(d, st.g, advplrt.ToFloat(getArg(args, 0)))
		obj.SetProp("NAT", advplrt.NewNumber(1))
		return obj, nil
	case "SETARRAY":
		if st.g == nil {
			return advplrt.Nil, nil
		}
		st.g.alias = ""
		st.g.array = emptyGridArray(getArg(args, 0))
		st.g.cols = v.browseCols(st, st.g.array)
		obj.SetProp("AARRAY", st.g.array)
		return advplrt.Nil, nil
	case "GOTOP":
		obj.SetProp("NAT", advplrt.NewNumber(1))
	case "GOBOTTOM":
		if st.g != nil && st.g.array != nil && len(st.g.array.Elements) > 0 {
			obj.SetProp("NAT", advplrt.NewNumber(float64(len(st.g.array.Elements))))
		}
	case "NROWCOUNT":
		if st.g != nil && st.g.array != nil {
			return advplrt.NewNumber(float64(len(st.g.array.Elements))), nil
		}
		return advplrt.NewNumber(0), nil
	case "GOPOSITION": // GoPosition(nLinha)
		obj.SetProp("NAT", advplrt.NewNumber(advplrt.ToFloat(getArg(args, 0))))
	default: // Refresh, SetFocus, Disable...: a grade recarrega a cada tela
		return semEfeitoVal(obj, method, twBrowseSemEfeito)
	}
	return advplrt.Nil, nil
}

func (st *telaObj) modalMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	if st.dlg == nil {
		st.dlg = &webDialog{}
	}
	botao := func(titulo string, acao advplrt.Value) { addDlgButton(st.dlg, titulo, acao) }
	switch method {
	case "NEW":
		return obj, nil
	case "SETTITLE":
		st.dlg.title = getArgString(args, 0, "")
	case "SETINITBLOCK":
		st.dlg.onInit = getArg(args, 0)
	case "CREATEDIALOG", "GETPANELMAIN":
		v.curDialog = st.dlg
		if method == "GETPANELMAIN" {
			return dlgObj(st.dlg), nil
		}
	case "ADDBUTTON":
		botao(getArgString(args, 0, ""), getArg(args, 1))
	case "ADDBUTTONS":
		for _, b := range arr(getArg(args, 0)) {
			a := arr(b)
			botao(advplrt.ToString(at(a, 0)), at(a, 1))
		}
	case "ADDOKBUTTON":
		// ponytail: não medido no Protheus — rótulo padrão "Confirmar" (AddOkButton)
		botao(getArgString(args, 1, "Confirmar"), getArg(args, 0))
	case "ADDCLOSEBUTTON":
		// ponytail: não medido no Protheus — rótulo padrão "Fechar" (AddCloseButton)
		botao(getArgString(args, 1, "Fechar"), getArg(args, 0))
	case "ACTIVATE":
		v.curDialog = st.dlg
		err := v.runDialog(st.dlg)
		v.curDialog = nil
		return advplrt.Nil, catchable(err) // sem interface: o mesmo erro do MSDIALOG, capturável
	default: // SetSize, EnableAllClient, DeActivate, SetEscClose...: sem efeito na tela web
		return semEfeitoVal(obj, method, modalSemEfeito)
	}
	return advplrt.Nil, nil
}

func (st *telaObj) layerMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		return obj, nil
	case "INIT":
		st.dlg = v.dialogOf(getArg(args, 0))
	case "GETCOLPANEL", "GETWINPANEL", "GETLINEPANEL":
		if st.dlg == nil {
			st.dlg = v.curDialog
		}
		return dlgObj(st.dlg), nil
	default: // AddLine, AddCollumn, AddWindow...: só organizam painéis
		return semEfeitoVal(obj, method, layerSemEfeito)
	}
	return advplrt.Nil, nil
}

func (v *VM) registerLeva5Tela(n map[string]nativeFn) {
	cells := map[int]*telaObj{}
	seq := 0
	novo := func(classe, kind string) *advplrt.ObjectValue {
		seq++
		st := &telaObj{kind: kind, id: seq}
		cells[st.id] = st
		o := advplrt.NewObject(classe, nil)
		o.Native = st
		return o
	}
	// MsGetDados() cria o objeto; chamada com argumentos (forma de função) já
	// monta a grade.
	n["MSGETDADOS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := novo("MsGetDados", "getdados")
		if len(args) == 0 {
			return o, nil
		}
		return o.Native.(*telaObj).getDadosMethod(v, o, "NEW", args)
	}
	n["MSGETDB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := novo("MsGetDB", "getdados")
		if len(args) == 0 {
			return o, nil
		}
		return o.Native.(*telaObj).getDadosMethod(v, o, "NEW", args)
	}
	n["FWDIALOGMODAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return novo("FWDialogModal", "modal"), nil
	}
	n["FWLAYER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return novo("FWLayer", "layer"), nil
	}
	n["TWBROWSE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return novo("TWBrowse", "browse"), nil
	}
	n["TCBROWSE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return novo("TCBrowse", "browse"), nil
	}
	// célula do bLine do browse: o bloco devolve a linha e a coluna sai dela
	// (nAt do browse já aponta a linha que a grade está lendo).
	n["L5TELACELULA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		st := cells[int(advplrt.ToFloat(getArg(args, 0)))]
		if st == nil || st.obj == nil {
			return advplrt.Nil, nil
		}
		col := int(advplrt.ToFloat(getArg(args, 1))) - 1
		bl := st.bLine
		if b, ok := st.obj.Props["BLINE"]; ok && isBlock(b) {
			bl = b
		}
		if bl != nil {
			r, err := v.callBlockSync(bl)
			if err != nil {
				return advplrt.Nil, err
			}
			return at(arr(r), col), nil
		}
		if st.g != nil && st.g.array != nil {
			if i := int(st.nAt(st.obj)) - 1; i >= 0 && i < len(st.g.array.Elements) {
				return at(arr(st.g.array.Elements[i]), col), nil
			}
		}
		return advplrt.Nil, nil
	}

	n["GETDREFRESH"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["SYSREFRESH"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	// ponytail: não medido aqui — no Protheus em job MsProcTxt dá erro "variable
	// does not exist OTEXT"; este runtime devolve Nil sem erro.
	n["MSPROCTXT"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["GETWNDDEFAULT"] = func(args []advplrt.Value) (advplrt.Value, error) { return dlgObj(v.curDialog), nil }

	// FilBrowse(cAlias, @aIndex, cFiltro): filtro na área (DbSetFilter).
	// ponytail: não medido no Protheus — sem índice temporário; aIndex recebe
	// {cFiltro} só para o EndFilBrw saber que há filtro. A área vai ao topo.
	n["FILBROWSE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias, filtro := getArgString(args, 0, ""), getArgString(args, 2, "")
		if strings.TrimSpace(filtro) == "" {
			return advplrt.Nil, nil
		}
		err := v.withArea(alias, func() error {
			if _, err := v.callNat("DBSETFILTER", advplrt.Nil, advplrt.NewString(filtro)); err != nil {
				return err
			}
			_, err := v.callNat("DBGOTOP")
			return err
		})
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		v.gravaRefArg(1, advplrt.NewArray([]advplrt.Value{advplrt.NewString(filtro)}))
		return advplrt.Nil, nil
	}
	n["ENDFILBRW"] = func(args []advplrt.Value) (advplrt.Value, error) {
		err := v.withArea(getArgString(args, 0, ""), func() error {
			_, err := v.callNat("DBCLEARFILTER")
			return err
		})
		return advplrt.Nil, catchable(err)
	}
}
