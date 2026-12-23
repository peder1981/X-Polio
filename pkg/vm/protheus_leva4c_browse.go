package vm

// Leva 4c: browses legados e de framework sobre a grade do diálogo
// (controle "grid"): MsSelect (dentro de um MSDIALOG), MarkBrow e MBrowse
// (janela com os botões do aRotina), FWMarkBrowse, FWBrowse e FWBrwColumn.

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

const gridMaxRows = 5000 // ponytail: a grade carrega até 5000 linhas; paginar se precisar de mais

type gridCol struct {
	field, title, pict, tipo string
	size, dec                int
	data                     advplrt.Value // bloco do FWBrwColumn:SetData
}

type gridCor struct {
	expr advplrt.Value // bloco ou expressão AdvPL
	cor  string
	desc string
}

// gridState é a grade de um browse: o alias (ou um array), as colunas, a
// marca e a legenda.
type gridState struct {
	alias, markField, marca, filtroSQL string
	filtro                             advplrt.Value // expressão AdvPL de filtro (SetFilterDefault)
	invert                             bool
	cols                               []gridCol
	cores                              []gridCor
	array                              *advplrt.ArrayValue  // FWBrowse:SetArray
	owner                              *advplrt.ObjectValue // objeto do browse (nAt durante os blocos)
	selRecno                           int
}

func (g *gridState) marcado(val string) bool {
	return (strings.TrimSpace(val) != "" && strings.TrimSpace(val) == strings.TrimSpace(g.marca)) != g.invert
}

// gridPhys: tabela física do alias (área aberta, tabela temporária ou dicionário).
func (v *VM) gridPhys(alias string) string {
	if p := v.physAlias(alias); !strings.EqualFold(p, alias) {
		return p
	}
	if p, err := v.mvcPhys(alias); err == nil {
		return p
	}
	return alias
}

// gridColumns completa as colunas: SX3 do alias; sem SX3, as colunas
// físicas (menos as de controle e a da marca).
func (v *VM) gridColumns(g *gridState) error {
	if len(g.cols) > 0 || g.array != nil {
		return nil
	}
	campos, err := v.sx3Campos(g.alias)
	if err != nil {
		return err
	}
	for _, f := range campos {
		if !f.virtual && !strings.EqualFold(f.campo, g.markField) {
			g.cols = append(g.cols, gridCol{field: f.campo, title: f.descr, tipo: f.tipo, size: f.tam, dec: f.dec})
		}
	}
	if len(g.cols) > 0 {
		return nil
	}
	eng, ok := v.tcSQLEngine()
	if !ok {
		return nil
	}
	for _, c := range physColumns(eng, v.gridPhys(g.alias)) {
		switch c.nome {
		case "D_E_L_E_T_", "R_E_C_N_O_", "R_E_C_D_E_L_":
			continue
		}
		if !strings.EqualFold(c.nome, g.markField) {
			g.cols = append(g.cols, gridCol{field: c.nome, title: c.nome})
		}
	}
	return nil
}

func (v *VM) evalGrid(x advplrt.Value) (advplrt.Value, error) {
	if isBlock(x) {
		return v.callBlockSync(x)
	}
	if s := strings.TrimSpace(advplrt.ToString(x)); s != "" {
		return v.evalMacroString(s)
	}
	return advplrt.True, nil
}

// gridRow monta a linha atual (registro posicionado ou nAt do array).
func (v *VM) gridRow(g *gridState, recno int) (map[string]any, error) {
	item := map[string]any{"recno": recno}
	for _, c := range g.cols {
		var x advplrt.Value
		var err error
		switch {
		case c.data != nil && !advplrt.IsNil(c.data):
			x, err = v.evalGrid(c.data)
		case g.array != nil:
			if row, ok := g.array.Elements[recno-1].(*advplrt.ArrayValue); ok {
				if i, e := strconv.Atoi(c.field); e == nil && i >= 1 && i <= len(row.Elements) {
					x = row.Elements[i-1]
				}
			}
		default:
			x, err = v.dbEngine.FieldGet(c.field)
		}
		if err != nil {
			return nil, err
		}
		if x == nil {
			x = advplrt.Nil
		}
		if c.pict != "" {
			if t, e := v.callNat("TRANSFORM", x, advplrt.NewString(c.pict)); e == nil {
				x = t
			}
		}
		item[gridProp(c)] = strings.TrimRight(advplrt.ToString(x), " ")
	}
	if g.markField != "" && g.array == nil {
		m, err := v.dbEngine.FieldGet(g.markField)
		if err != nil {
			return nil, err
		}
		item["__mark"] = g.marcado(advplrt.ToString(m))
	}
	for _, c := range g.cores {
		ok, err := v.evalGrid(c.expr)
		if err != nil {
			return nil, err
		}
		if advplrt.ToBool(ok) {
			item["__cor"] = legendaCor(c.cor)
			break
		}
	}
	return item, nil
}

func gridProp(c gridCol) string {
	if c.field != "" {
		return c.field
	}
	return "C" + strings.ToUpper(strings.ReplaceAll(c.title, " ", "_"))
}

// gridLoad lê as linhas da grade; a área do alias volta ao registro de antes.
func (v *VM) gridLoad(g *gridState) ([]browseColumn, []map[string]any, error) {
	if err := v.gridColumns(g); err != nil {
		return nil, nil, err
	}
	var cols []browseColumn
	for _, c := range g.cols {
		cols = append(cols, browseColumn{Property: gridProp(c), Label: c.title, Type: c.tipo, Size: c.size, Decimal: c.dec})
	}
	var items []map[string]any
	if g.array != nil {
		if g.owner != nil { // o desenho passa linha a linha pelo nAt; volta ao de antes
			if antes, ok := g.owner.Props["NAT"]; ok {
				defer g.owner.SetProp("NAT", antes)
			}
		}
		for i := range g.array.Elements {
			if i >= gridMaxRows {
				break
			}
			if g.owner != nil {
				g.owner.SetProp("NAT", advplrt.NewNumber(float64(i+1)))
			}
			it, err := v.gridRow(g, i+1)
			if err != nil {
				return nil, nil, err
			}
			items = append(items, it)
		}
		return cols, items, nil
	}
	permitidos, err := v.gridFiltroSQL(g)
	if err != nil {
		return nil, nil, err
	}
	err = v.inArea(g.alias, 0, func() error {
		rec := v.dbEngine.RecNo()
		defer v.callNat("DBGOTO", advplrt.NewNumber(float64(rec)))
		if err := v.dbEngine.GoTop(); err != nil {
			return err
		}
		for !v.dbEngine.EOF() && len(items) < gridMaxRows {
			r := v.dbEngine.RecNo()
			ok := true
			if permitidos != nil { // o filtro SQL devolve o R_E_C_N_O_ físico
				fr := r
				if x, err := v.dbEngine.FieldGet("R_E_C_N_O_"); err == nil && !advplrt.IsNil(x) {
					fr = int(advplrt.ToFloat(x))
				}
				ok = permitidos[fr]
			}
			if ok && g.filtro != nil && !advplrt.IsNil(g.filtro) {
				x, err := v.evalGrid(g.filtro)
				if err != nil {
					return err
				}
				ok = advplrt.ToBool(x)
			}
			if ok {
				it, err := v.gridRow(g, r)
				if err != nil {
					return err
				}
				items = append(items, it)
			}
			if err := v.dbEngine.Skip(1); err != nil {
				return err
			}
		}
		return nil
	})
	return cols, items, err
}

// gridFiltroSQL: recnos que passam no filtro SQL do MBrowse (nil sem filtro).
func (v *VM) gridFiltroSQL(g *gridState) (map[int]bool, error) {
	if strings.TrimSpace(g.filtroSQL) == "" {
		return nil, nil
	}
	rows, err := v.l4Rows("SELECT R_E_C_N_O_ FROM " + v.gridPhys(g.alias) + " WHERE " + g.filtroSQL)
	if err != nil {
		return nil, l4Err("filtro do browse: %w", err)
	}
	out := map[int]bool{}
	for _, r := range rows {
		out[int(l4Num(rowGet(r, "R_E_C_N_O_")))] = true
	}
	return out, nil
}

// gridApply grava as marcas escolhidas (campo de marca) ou posiciona o alias
// na linha escolhida (grade sem marca).
func (v *VM) gridApply(g *gridState, raw string) error {
	sel := map[int]bool{}
	first := 0
	for _, s := range strings.Split(raw, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && n > 0 {
			sel[n] = true
			if first == 0 {
				first = n
			}
		}
	}
	g.selRecno = first
	if g.array != nil {
		if g.owner != nil && first > 0 {
			g.owner.SetProp("NAT", advplrt.NewNumber(float64(first)))
		}
		return nil
	}
	if g.markField == "" {
		if first == 0 {
			return nil
		}
		return v.withArea(g.alias, func() error {
			_, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(first)))
			return err
		})
	}
	_, items, err := v.gridLoad(g)
	if err != nil {
		return err
	}
	return v.withArea(g.alias, func() error {
		rec := v.dbEngine.RecNo()
		for _, it := range items {
			r, _ := it["recno"].(int)
			if it["__mark"] == sel[r] {
				continue
			}
			val := g.marca
			if sel[r] == g.invert {
				val = strings.Repeat(" ", len(g.marca))
			}
			if _, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(r))); err != nil {
				return err
			}
			if err := v.dbEngine.RecLock(); err != nil {
				return err
			}
			if err := v.dbEngine.FieldPut(g.markField, advplrt.NewString(val)); err != nil {
				return err
			}
			if err := v.dbEngine.MsUnlock(); err != nil {
				return err
			}
		}
		_, err := v.callNat("DBGOTO", advplrt.NewNumber(float64(rec)))
		return err
	})
}

// gridMarca gera a marca da grade quando o programa não deu uma (GetMark).
func (v *VM) gridMarca(g *gridState) error {
	r, err := v.callNat("GETMARK")
	if err != nil {
		return catchable(err)
	}
	g.marca = advplrt.ToString(r)
	return nil
}

// gridControl é o controle "grid" que vai no spec do diálogo.
func (v *VM) gridControl(ctl *dlgControl) error {
	cols, items, err := v.gridLoad(ctl.grid)
	if err != nil {
		return err
	}
	ctl.Columns, ctl.Items, ctl.Mark = cols, items, ctl.grid.markField != "" && ctl.grid.array == nil
	return nil
}

// msSelectCampos lê o aCampos do MsSelect/MarkBrow: {{cCampo, , cTitulo, cPicture}}.
func msSelectCampos(a advplrt.Value, markField string) []gridCol {
	arr, ok := a.(*advplrt.ArrayValue)
	if !ok {
		return nil
	}
	var cols []gridCol
	for _, e := range arr.Elements {
		row, ok := e.(*advplrt.ArrayValue)
		if !ok || len(row.Elements) == 0 {
			continue
		}
		get := func(i int) string {
			if i < len(row.Elements) {
				return advplrt.ToString(row.Elements[i])
			}
			return ""
		}
		f := strings.ToUpper(strings.TrimSpace(get(0)))
		if f == "" || strings.EqualFold(f, markField) {
			continue
		}
		t := strings.TrimSpace(get(2))
		if t == "" {
			t = f
		}
		cols = append(cols, gridCol{field: f, title: t, pict: strings.TrimSpace(get(3))})
	}
	return cols
}

func gridCores(a advplrt.Value) []gridCor {
	arr, ok := a.(*advplrt.ArrayValue)
	if !ok {
		return nil
	}
	var out []gridCor
	for _, e := range arr.Elements {
		if row, ok := e.(*advplrt.ArrayValue); ok && len(row.Elements) >= 2 {
			c := gridCor{expr: row.Elements[0], cor: advplrt.ToString(row.Elements[1])}
			if len(row.Elements) > 2 {
				c.desc = advplrt.ToString(row.Elements[2])
			}
			out = append(out, c)
		}
	}
	return out
}

// rotinaItem é uma opção do aRotina: {cTitulo, xAcao, nPar, nOpc}.
type rotinaItem struct {
	titulo string
	acao   advplrt.Value
	opc    int
}

func lerRotina(a advplrt.Value) []rotinaItem {
	arr, ok := a.(*advplrt.ArrayValue)
	if !ok {
		return nil
	}
	var out []rotinaItem
	for _, e := range arr.Elements {
		row, ok := e.(*advplrt.ArrayValue)
		if !ok || len(row.Elements) < 2 {
			continue
		}
		it := rotinaItem{titulo: advplrt.ToString(row.Elements[0]), acao: row.Elements[1]}
		if len(row.Elements) > 3 {
			it.opc = int(advplrt.ToFloat(row.Elements[3]))
		}
		out = append(out, it)
	}
	return out
}

// runRotina executa a opção do aRotina como o MBrowse: bloco ou nome de
// função recebem (cAlias, nReg, nOpc); texto com "(" é avaliado como está.
func (v *VM) runRotina(it rotinaItem, alias string, recno int) error {
	v.dynEnv["INCLUI"] = advplrt.NewBool(it.opc == 3)
	v.dynEnv["ALTERA"] = advplrt.NewBool(it.opc == 4)
	a, r, o := advplrt.NewString(alias), advplrt.NewNumber(float64(recno)), advplrt.NewNumber(float64(it.opc))
	if isBlock(it.acao) {
		_, err := v.callBlockSync(it.acao, a, r, o)
		return err
	}
	nome := strings.TrimSpace(advplrt.ToString(it.acao))
	if nome == "" {
		return nil
	}
	if strings.Contains(nome, "(") {
		_, err := v.evalMacroString(nome)
		return err
	}
	if !identRe.MatchString(nome) || (alias != "" && !identRe.MatchString(alias)) {
		return advplrt.NewError("aRotina: ação ou alias inválido: " + nome + " " + alias)
	}
	_, err := v.evalMacroString(fmt.Sprintf("%s(%q, %d, %d)", nome, alias, recno, it.opc))
	return err
}

// runJanelaBrowse mostra a grade numa janela com os botões do aRotina até
// o usuário fechar (MBrowse, MarkBrow, FWMarkBrowse/FWBrowse sem dono).
func (v *VM) runJanelaBrowse(fn, titulo string, g *gridState, rotina []rotinaItem, legenda bool) error {
	ui, err := v.dialogUI(fn)
	if err != nil {
		return err
	}
	for {
		ctl := &dlgControl{Kind: "grid", Name: "__GRID", grid: g}
		if err := v.gridControl(ctl); err != nil {
			return catchable(err)
		}
		spec := dialogSpec{Title: titulo, Rows: [][]*dlgControl{{ctl}}}
		for i, it := range rotina {
			spec.Buttons = append(spec.Buttons, &dlgControl{Kind: "button", Text: it.titulo, Index: i})
		}
		if legenda && len(g.cores) > 0 {
			spec.Buttons = append(spec.Buttons, &dlgControl{Kind: "button", Text: "Legenda", Index: len(spec.Buttons)})
		}
		spec.Buttons = append(spec.Buttons, &dlgControl{Kind: "button", Text: "Fechar", Index: len(spec.Buttons)})
		data, _ := json.Marshal(spec)
		var act dialogAction
		if json.Unmarshal(ui.Dialog(data), &act) != nil || act.Action != "button" {
			return nil
		}
		if err := v.gridApply(g, act.Data["__GRID"]); err != nil {
			return catchable(err)
		}
		switch {
		case act.Index < len(rotina):
			reg := g.selRecno
			if reg == 0 && g.array == nil && v.dbEngine != nil { // sem linha escolhida: o registro atual
				_ = v.withArea(g.alias, func() error { reg = v.dbEngine.RecNo(); return nil })
			}
			if err := v.runRotina(rotina[act.Index], g.alias, reg); err != nil {
				return err
			}
		case legenda && len(g.cores) > 0 && act.Index == len(rotina):
			if err := v.mostraLegenda(ui, titulo, g.cores); err != nil {
				return err
			}
		default:
			return nil
		}
	}
}

func (v *VM) mostraLegenda(ui DialogUI, titulo string, cores []gridCor) error {
	spec := dialogSpec{Title: titulo}
	for _, c := range cores {
		d := c.desc
		if d == "" {
			d = strings.TrimSpace(advplrt.ToString(c.expr))
		}
		spec.Rows = append(spec.Rows, []*dlgControl{{Kind: "say", Text: d + " (" + legendaCor(c.cor) + ")"}})
	}
	spec.Buttons = []*dlgControl{{Kind: "button", Text: "Ok"}}
	data, _ := json.Marshal(spec)
	ui.Dialog(data)
	return nil
}

// --- MsSelect ---

func (v *VM) callMsSelectMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	switch method {
	case "NEW":
		// New(cAlias, cCampo, cCpo, aCampos, lInv, cMarca, aCoord, cTop, cBot, oWnd, , aCores)
		g := &gridState{
			alias:     strings.ToUpper(strings.TrimSpace(getArgString(args, 0, ""))),
			markField: strings.ToUpper(strings.TrimSpace(getArgString(args, 1, ""))),
			invert:    advplrt.ToBool(getArg(args, 4)),
			marca:     getArgString(args, 5, ""),
			cores:     gridCores(getArg(args, 11)),
		}
		g.cols = msSelectCampos(getArg(args, 3), g.markField)
		dlg := v.curDialog
		if o, ok := getArg(args, 9).(*advplrt.ObjectValue); ok {
			if d, ok := o.Native.(*webDialog); ok {
				dlg = d
			}
		}
		if dlg == nil {
			return advplrt.NewError("MsSelect: sem janela (DEFINE MSDIALOG) para a grade")
		}
		y := 0.0
		if c, ok := getArg(args, 6).(*advplrt.ArrayValue); ok && len(c.Elements) > 0 {
			y = advplrt.ToFloat(c.Elements[0])
		}
		dlg.controls = append(dlg.controls, &dlgControl{Kind: "grid", Name: fmt.Sprintf("__GRID%d", len(dlg.controls)), Y: y, grid: g})
		obj.Native = g
		b := advplrt.NewObject("MsSelectBrowse", nil)
		b.SetProp("LHASMARK", advplrt.NewBool(g.markField != ""))
		obj.SetProp("OBROWSE", b)
		v.push(obj)
	default:
		return v.semEfeito(obj, method, msSelectSemEfeito)
	}
	return nil
}

// --- FWMarkBrowse / FWBrowse ---

type fwBrowse struct {
	g        *gridState
	titulo   string
	menuDef  string
	rotina   advplrt.Value
	ownerDlg *webDialog
	mark     bool
	query    string
}

func (v *VM) fwBrowseRotina(b *fwBrowse) []rotinaItem {
	if b.rotina != nil {
		return lerRotina(b.rotina)
	}
	if b.menuDef != "" {
		if k := v.resolveDef(b.menuDef, "MENUDEF"); k != "" {
			if r, err := v.callFuncSync(k); err == nil {
				return lerRotina(r)
			}
		}
	}
	return lerRotina(v.dynEnv["AROTINA"])
}

func (v *VM) callFWBrowseMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	b, _ := obj.Native.(*fwBrowse)
	if b == nil {
		return l4Err("%s: objeto sem estado interno", obj.ClassName)
	}
	g := b.g
	arg := func(i int) string { return getArgString(args, i, "") }
	var r advplrt.Value = advplrt.Nil
	switch method {
	case "NEW":
		r = obj
	case "SETALIAS":
		g.alias = strings.ToUpper(strings.TrimSpace(arg(0)))
	case "SETFIELDMARK":
		g.markField = strings.ToUpper(strings.TrimSpace(arg(0)))
	case "SETDESCRIPTION":
		b.titulo = arg(0)
	case "SETMENUDEF":
		b.menuDef = strings.TrimSpace(arg(0))
	case "SETCOLUMNS", "ADDCOLUMN":
		lista := []advplrt.Value{getArg(args, 0)}
		if a, ok := getArg(args, 0).(*advplrt.ArrayValue); ok {
			lista = a.Elements
		}
		for _, e := range lista {
			g.cols = append(g.cols, brwColumn(e))
		}
	case "ADDLEGEND":
		g.cores = append(g.cores, gridCor{expr: getArg(args, 0), cor: arg(1), desc: arg(2)})
	case "SETFILTERDEFAULT":
		g.filtro = getArg(args, 0)
	case "SETOWNER":
		if o, ok := getArg(args, 0).(*advplrt.ObjectValue); ok {
			b.ownerDlg, _ = o.Native.(*webDialog)
		}
	case "SETARRAY":
		g.array, _ = getArg(args, 0).(*advplrt.ArrayValue)
	case "SETQUERY":
		b.query = arg(0) // aberta no Activate, com o alias do browse
	case "MARK":
		r = advplrt.NewString(g.marca)
	case "ISMARK":
		m := advplrt.Value(advplrt.NewString(""))
		if v.dbEngine != nil && g.markField != "" {
			if err := v.withArea(g.alias, func() error {
				x, err := v.dbEngine.FieldGet(g.markField)
				m = x
				return err
			}); err != nil {
				return err
			}
		}
		r = advplrt.NewBool(g.marcado(advplrt.ToString(m)))
	case "ALLMARK":
		if g.markField != "" {
			_, items, err := v.gridLoad(g)
			if err != nil {
				return err
			}
			var todos []string
			for _, it := range items {
				todos = append(todos, strconv.Itoa(it["recno"].(int)))
			}
			if err := v.gridApply(g, strings.Join(todos, ",")); err != nil {
				return err
			}
		}
	case "AT":
		r = obj.Props["NAT"]
	case "ACTIVATE":
		if err := v.activateFWBrowse(obj, b); err != nil {
			return err
		}
	case "GETCOLUMN":
		if i := int(advplrt.ToFloat(getArg(args, 0))); i >= 1 && i <= len(g.cols) {
			r = colObject(g.cols[i-1])
		}
	case "ALIAS":
		r = advplrt.NewString(g.alias)
	case "NROWCOUNT":
		n := 0
		if g.array != nil {
			n = len(g.array.Elements)
		}
		r = advplrt.NewNumber(float64(n))
	case "ISINVERT":
		r = advplrt.NewBool(g.invert)
	case "GETFILTERDEFAULT":
		r = advplrt.NewString(advplrt.ToString(g.filtro))
	default:
		// demais métodos do framework (SetTemporary, DisableReport,
		// SetWalkThru, Refresh, GoTop, SetSeek, SetUseFilter...) ajustam a
		// aparência ou recarregam a grade, o que o X-Polio faz a cada tela.
		return v.semEfeito(obj, method, fwBrowseSemEfeito)
	}
	v.push(r)
	return nil
}

func (v *VM) activateFWBrowse(obj *advplrt.ObjectValue, b *fwBrowse) error {
	g := b.g
	if b.query != "" {
		if g.alias == "" {
			r, err := v.callNat("GETNEXTALIAS")
			if err != nil {
				return catchable(err)
			}
			g.alias = advplrt.ToString(r)
		}
		q, err := v.callNat("TCGENQRY", advplrt.Nil, advplrt.Nil, advplrt.NewString(b.query))
		if err != nil {
			return catchable(err)
		}
		if _, err := v.callNat("DBUSEAREA", advplrt.True, advplrt.NewString("TOPCONN"), q,
			advplrt.NewString(g.alias), advplrt.False, advplrt.True); err != nil {
			return catchable(err)
		}
		b.query = ""
	}
	if b.mark && g.marca == "" {
		if err := v.gridMarca(g); err != nil {
			return err
		}
	}
	if b.ownerDlg != nil {
		b.ownerDlg.controls = append(b.ownerDlg.controls, &dlgControl{Kind: "grid", Name: fmt.Sprintf("__GRID%d", len(b.ownerDlg.controls)), grid: g})
		return nil
	}
	return v.runJanelaBrowse(obj.ClassName, b.titulo, g, v.fwBrowseRotina(b), true)
}

// brwColumn lê um FWBrwColumn (ou um array {titulo, bDados, tipo, picture, alinhamento, tamanho, decimal}).
func brwColumn(e advplrt.Value) gridCol {
	if o, ok := e.(*advplrt.ObjectValue); ok {
		if c, ok := o.Native.(*gridCol); ok {
			return *c
		}
	}
	c := gridCol{}
	if a, ok := e.(*advplrt.ArrayValue); ok {
		el := func(i int) advplrt.Value {
			if i < len(a.Elements) {
				return a.Elements[i]
			}
			return advplrt.Nil
		}
		c.title, c.data = advplrt.ToString(el(0)), el(1)
		c.tipo, c.pict = advplrt.ToString(el(2)), advplrt.ToString(el(3))
		c.size, c.dec = int(advplrt.ToFloat(el(5))), int(advplrt.ToFloat(el(6)))
		if !isBlock(c.data) {
			c.field, c.data = strings.ToUpper(strings.TrimSpace(advplrt.ToString(c.data))), nil
		}
	}
	return c
}

func colObject(c gridCol) *advplrt.ObjectValue {
	o := advplrt.NewObject("FWBrwColumn", nil)
	cc := c
	o.Native = &cc
	return o
}

func (v *VM) callBrwColumnMethod(obj *advplrt.ObjectValue, method string, args []advplrt.Value) error {
	c, _ := obj.Native.(*gridCol)
	if c == nil {
		return l4Err("FWBrwColumn: objeto sem estado interno")
	}
	var r advplrt.Value = advplrt.Nil
	switch method {
	case "NEW":
		r = obj
	case "SETDATA":
		c.data = getArg(args, 0)
	case "SETTITLE":
		c.title = getArgString(args, 0, "")
	case "SETSIZE":
		c.size = int(advplrt.ToFloat(getArg(args, 0)))
	case "SETDECIMAL":
		c.dec = int(advplrt.ToFloat(getArg(args, 0)))
	case "SETPICTURE":
		c.pict = getArgString(args, 0, "")
	case "SETTYPE":
		c.tipo = getArgString(args, 0, "")
	case "SETID":
		c.field = strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
	case "GETTITLE":
		r = advplrt.NewString(c.title)
	case "GETDATA":
		r = c.data
	case "GETID":
		r = advplrt.NewString(c.field)
	default:
		// SetAlign, SetEdit, SetReadVar, SetDoubleClick...: aparência e
		// edição na célula, que a grade do X-Polio não tem.
		return v.semEfeito(obj, method, brwColumnSemEfeito)
	}
	v.push(r)
	return nil
}

func (v *VM) registerLeva4cNatives(n map[string]nativeFn) {
	n["MSSELECT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewObject("MsSelect", nil), nil
	}
	newFW := func(class string, mark bool) nativeFn {
		return func(args []advplrt.Value) (advplrt.Value, error) {
			o := advplrt.NewObject(class, nil)
			b := &fwBrowse{g: &gridState{}, mark: mark}
			b.g.owner = o
			o.Native = b
			o.SetProp("NAT", advplrt.NewNumber(1))
			return o, nil
		}
	}
	n["FWMARKBROWSE"] = newFW("FWMarkBrowse", true)
	n["FWBROWSE"] = newFW("FWBrowse", false)
	n["FWBRWCOLUMN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return colObject(gridCol{}), nil
	}
	// MBrowse(nT, nL, nB, nR, cAlias, aFixe, cCpo, nPar, cCor, nOpc, aCores,
	// cTopFun, cBotFun, nFreeze, bParBloco, lNoTopFilter, lSeeAll, lChgAll,
	// cExprFilTop): janela com a grade do alias e os botões do aRotina.
	n["MBROWSE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		g := &gridState{
			alias:     strings.ToUpper(strings.TrimSpace(getArgString(args, 4, ""))),
			cores:     gridCores(getArg(args, 10)),
			filtroSQL: getArgString(args, 18, ""),
		}
		if a, ok := getArg(args, 5).(*advplrt.ArrayValue); ok { // aFixe {{cTitulo, cCampo}}
			for _, e := range a.Elements {
				if row, ok := e.(*advplrt.ArrayValue); ok && len(row.Elements) >= 2 {
					g.cols = append(g.cols, gridCol{title: advplrt.ToString(row.Elements[0]),
						field: strings.ToUpper(strings.TrimSpace(advplrt.ToString(row.Elements[1])))})
				}
			}
		}
		return advplrt.Nil, v.runJanelaBrowse("MBrowse", advplrt.ToString(v.dynEnv["CCADASTRO"]), g, lerRotina(v.dynEnv["AROTINA"]), true)
	}
	// MarkBrow(cAlias, cCampo, cCpo, aCampos, lInv, cMarca, ...): grade com
	// marca e os botões do aRotina.
	n["MARKBROW"] = func(args []advplrt.Value) (advplrt.Value, error) {
		g := &gridState{
			alias:     strings.ToUpper(strings.TrimSpace(getArgString(args, 0, ""))),
			markField: strings.ToUpper(strings.TrimSpace(getArgString(args, 1, ""))),
			invert:    advplrt.ToBool(getArg(args, 4)),
			marca:     getArgString(args, 5, ""),
			filtroSQL: getArgString(args, 12, ""),
			cores:     gridCores(getArg(args, 14)),
		}
		g.cols = msSelectCampos(getArg(args, 3), g.markField)
		if strings.TrimSpace(g.marca) == "" {
			if err := v.gridMarca(g); err != nil {
				return advplrt.Nil, err
			}
		}
		return advplrt.Nil, v.runJanelaBrowse("MarkBrow", advplrt.ToString(v.dynEnv["CCADASTRO"]), g, lerRotina(v.dynEnv["AROTINA"]), true)
	}
}
