// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vm

import (
	"encoding/json"
	"fmt"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// mvcBox é um box de layout (CreateHorizontalBox/CreateVerticalBox).
type mvcBox struct {
	ID, Owner, Folder, Sheet string
	Vertical, Pixel          bool
	Size                     float64
}

// mvcFolder é uma pasta (CreateFolder) com abas (AddSheet).
type mvcFolder struct {
	ID, Owner string
	Sheets    [][2]string // {id, título}
	Active    int         // índice 0-based da aba selecionada
}

// mvcViewItem é um componente da view: formulário, grid ou painel livre.
type mvcViewItem struct {
	ID, Kind, Sub, Box, Title string // Kind: FIELD, GRID, OTHER
	St                        *mvcStruct
	TitleOn                   bool
	Incr                      string
	Props                     map[string]advplrt.Value
	bActivate, bDeActivate    advplrt.Value
	bRefresh, bFocus          advplrt.Value
	NoInsert, NoUpdate        bool
	NoDelete, OnlyView        bool
}

type mvcButton struct {
	Title, Res, Tip string
	Action          advplrt.Value
	Key             int
	Ops             []int
	Bar             bool
}

// mvcView é o estado nativo de um FWFormView.
type mvcView struct {
	obj                        *advplrt.ObjectValue
	Model                      *mvcModel
	Desc                       string
	Boxes                      []*mvcBox
	Folders                    []*mvcFolder
	Items                      []*mvcViewItem
	Buttons                    []*mvcButton
	FieldActions               map[string]advplrt.Value
	ViewActions                map[string]advplrt.Value
	Props                      map[string]advplrt.Value
	bCloseOnOk, bAfterActivate advplrt.Value
	bBeforeActivate, bOkAction advplrt.Value
	Active, Closed             bool
	Result                     int // FWExecView: 0 confirmado, 1 cancelado
}

func newMvcViewObject() *advplrt.ObjectValue {
	vw := &mvcView{FieldActions: map[string]advplrt.Value{}, ViewActions: map[string]advplrt.Value{},
		Props: map[string]advplrt.Value{}, Result: 1}
	obj := advplrt.NewObject("FWFormView", nil)
	obj.Native = vw
	vw.obj = obj
	return obj
}

func mvcViewOf(x advplrt.Value) (*mvcView, bool) {
	o, ok := x.(*advplrt.ObjectValue)
	if !ok {
		return nil, false
	}
	vw, ok := o.Native.(*mvcView)
	return vw, ok
}

func (vw *mvcView) item(id string) *mvcViewItem {
	id = strings.TrimSpace(id)
	for _, it := range vw.Items {
		if strings.EqualFold(it.ID, id) {
			return it
		}
	}
	return nil
}

func (vw *mvcView) folder(id string) *mvcFolder {
	id = strings.TrimSpace(id)
	for _, f := range vw.Folders {
		if strings.EqualFold(f.ID, id) {
			return f
		}
	}
	return nil
}

// sheetIndex: aba por número (1-based) ou por ID; -1 se não existe.
func (f *mvcFolder) sheetIndex(x advplrt.Value) int {
	if n, ok := x.(*advplrt.NumberValue); ok {
		if i := int(n.Val) - 1; i >= 0 && i < len(f.Sheets) {
			return i
		}
		return -1
	}
	id := strings.TrimSpace(advplrt.ToString(x))
	for i, s := range f.Sheets {
		if strings.EqualFold(s[0], id) {
			return i
		}
	}
	return -1
}

// mvcViewCosmetic: propriedades só de apresentação; ficam gravadas em Props
// para os renderizadores e não mudam o comportamento do modelo.
var mvcViewCosmetic = map[string]bool{"SETPROGRESSBAR": true, "ENABLECONTROLBAR": true, "SETUSECURSOR": true,
	"SETPROPERTY": true, "SETUPDATEMESSAGE": true, "SHOWUPDATEMSG": true, "SHOWINSERTMSG": true,
	"SETCONTINUOUSFORM": true, "SETTIMER": true, "SETVIEWCANACTIVATE": true, "SETCLOSEONCANCEL": true}

func (v *VM) callMvcViewMethod(vw *mvcView, method string, args []advplrt.Value) error {
	ok := func() error { return v.push(advplrt.True) }
	str := func(i int) string { return strings.TrimSpace(getArgString(args, i, "")) }
	needItem := func(i int) (*mvcViewItem, error) {
		if it := vw.item(str(i)); it != nil {
			return it, nil
		}
		return nil, advplrt.NewError(fmt.Sprintf("FWFormView:%s: componente %s não existe na view", method, str(i)))
	}
	needModel := func() error {
		if vw.Model == nil {
			return advplrt.NewError("FWFormView:" + method + ": view sem modelo (SetModel)")
		}
		return nil
	}
	switch method {
	case "NEW":
		return v.push(vw.obj)
	case "SETMODEL":
		m, isModel := mvcModelOf(getArg(args, 0))
		if !isModel {
			return advplrt.NewError("FWFormView:SetModel: parâmetro não é um modelo MVC")
		}
		vw.Model = m
		return ok()
	case "GETMODEL":
		if err := needModel(); err != nil {
			return err
		}
		if id := str(0); id != "" {
			if s := vw.Model.sub(id); s != nil {
				return v.push(s.obj)
			}
			return advplrt.NewError("FWFormView:GetModel: submodelo " + id + " não existe")
		}
		return v.push(vw.Model.obj)
	case "GETOPERATION":
		if err := needModel(); err != nil {
			return err
		}
		return v.push(advplrt.NewNumber(float64(vw.Model.Op)))
	case "SETDESCRIPTION":
		vw.Desc = str(0)
		return ok()
	case "GETDESCRIPTION":
		return v.push(advplrt.NewString(vw.Desc))
	case "ADDFIELD", "ADDGRID":
		st, isSt := structOf(getArg(args, 1))
		if !isSt {
			return advplrt.NewError(fmt.Sprintf("FWFormView:%s: estrutura inválida para %s", method, str(0)))
		}
		if vw.item(str(0)) != nil {
			return advplrt.NewError(fmt.Sprintf("FWFormView:%s: componente %s já existe", method, str(0)))
		}
		kind := "FIELD"
		if method == "ADDGRID" {
			kind = "GRID"
		}
		it := &mvcViewItem{ID: str(0), Kind: kind, St: st, Sub: str(2), Props: map[string]advplrt.Value{}}
		if kind == "GRID" {
			it.bFocus = getArg(args, 4)
		}
		vw.Items = append(vw.Items, it)
		return ok()
	case "ADDOTHEROBJECT":
		if vw.item(str(0)) != nil {
			return advplrt.NewError("FWFormView:AddOtherObject: componente " + str(0) + " já existe")
		}
		vw.Items = append(vw.Items, &mvcViewItem{ID: str(0), Kind: "OTHER", Props: map[string]advplrt.Value{},
			bActivate: getArg(args, 1), bDeActivate: getArg(args, 2), bRefresh: getArg(args, 3)})
		return ok()
	case "ADDINCREMENTFIELD":
		it, err := needItem(0)
		if err != nil {
			return err
		}
		it.Incr = strings.ToUpper(str(1))
		return ok()
	case "CREATEHORIZONTALBOX", "CREATEVERTICALBOX":
		// (cID, nTamanho, cIDOwner, lPixel, cIDFolder, cIDSheet)
		vw.Boxes = append(vw.Boxes, &mvcBox{ID: str(0), Size: advplrt.ToFloat(getArg(args, 1)), Owner: str(2),
			Pixel: advplrt.ToBool(getArg(args, 3)), Folder: str(4), Sheet: str(5), Vertical: method == "CREATEVERTICALBOX"})
		return ok()
	case "CREATEFOLDER":
		vw.Folders = append(vw.Folders, &mvcFolder{ID: str(0), Owner: str(1)})
		return ok()
	case "ADDSHEET":
		f := vw.folder(str(0))
		if f == nil {
			return advplrt.NewError("FWFormView:AddSheet: pasta " + str(0) + " não existe")
		}
		f.Sheets = append(f.Sheets, [2]string{str(1), getArgString(args, 2, "")})
		return ok()
	case "SETOWNERVIEW":
		it, err := needItem(0)
		if err != nil {
			return err
		}
		it.Box = str(1)
		return ok()
	case "ENABLETITLEVIEW":
		it, err := needItem(0)
		if err != nil {
			return err
		}
		it.TitleOn, it.Title = true, getArgString(args, 1, it.Title)
		return ok()
	case "SETVIEWPROPERTY":
		it, err := needItem(0)
		if err != nil {
			return err
		}
		it.Props[strings.ToUpper(str(1))] = getArg(args, 2)
		return ok()
	case "SETNOINSERTLINE", "SETNOUPDATELINE", "SETNODELETELINE", "SETONLYVIEW":
		it, err := needItem(0)
		if err != nil {
			return err
		}
		on := advplrt.IsNil(getArg(args, 1)) || advplrt.ToBool(getArg(args, 1))
		switch method {
		case "SETNOINSERTLINE":
			it.NoInsert = on
		case "SETNOUPDATELINE":
			it.NoUpdate = on
		case "SETNODELETELINE":
			it.NoDelete = on
		default:
			it.OnlyView = on
		}
		return ok()
	case "ADDUSERBUTTON":
		// (cTitulo, cRecurso, bAcao, cToolTip, nTecla, aOperacoes, lBarra)
		b := &mvcButton{Title: getArgString(args, 0, ""), Res: str(1), Action: getArg(args, 2),
			Tip: getArgString(args, 3, ""), Key: int(advplrt.ToFloat(getArg(args, 4))), Bar: advplrt.ToBool(getArg(args, 6))}
		if a, isArr := getArg(args, 5).(*advplrt.ArrayValue); isArr {
			for _, e := range a.Elements {
				b.Ops = append(b.Ops, int(advplrt.ToFloat(e)))
			}
		}
		vw.Buttons = append(vw.Buttons, b)
		return ok()
	case "SETCLOSEONOK":
		vw.bCloseOnOk = getArg(args, 0)
		return ok()
	case "SETAFTERVIEWACTIVATE":
		vw.bAfterActivate = getArg(args, 0)
		return ok()
	case "SETVIEWCANACTIVATE", "SETBEFOREVIEWACTIVATE":
		vw.bBeforeActivate = getArg(args, 0)
		return ok()
	case "SETFIELDACTION":
		vw.FieldActions[strings.ToUpper(str(0))] = getArg(args, 1)
		return ok()
	case "SETVIEWACTION":
		vw.ViewActions[strings.ToUpper(str(0))] = getArg(args, 1)
		return ok()
	case "BUTTONOKACTION":
		r, err := v.mvcViewOk(vw)
		if err != nil {
			return err
		}
		return v.push(advplrt.NewBool(r))
	case "BUTTONCANCELACTION":
		return v.push(advplrt.NewBool(v.mvcViewCancel(vw)))
	case "ISACTIVE":
		return v.push(advplrt.NewBool(vw.Active))
	case "REFRESH", "UPDATEVIEW", "APPLYMODIFYTOVIEWBYMODEL":
		// sem tela não há o que redesenhar: a próxima leitura já vê o modelo.
		return ok()
	case "GETVALUE":
		if err := needModel(); err != nil {
			return err
		}
		s := vw.Model.sub(str(0))
		if s == nil {
			return advplrt.NewError("FWFormView:GetValue: submodelo " + str(0) + " não existe")
		}
		return v.push(s.getValue(str(1)))
	case "SETVALUE":
		if err := needModel(); err != nil {
			return err
		}
		s := vw.Model.sub(str(0))
		if s == nil {
			return advplrt.NewError("FWFormView:SetValue: submodelo " + str(0) + " não existe")
		}
		r, err := v.mvcViewSetValue(vw, s, str(1), getArg(args, 2))
		if err != nil {
			return err
		}
		return v.push(advplrt.NewBool(r))
	case "GOLINE", "GETLINE":
		it := vw.item(str(0))
		var s *mvcSub
		if it != nil && vw.Model != nil {
			s = vw.Model.sub(it.Sub)
		} else if vw.Model != nil {
			s = vw.Model.sub(str(0))
		}
		if s == nil || !s.Grid {
			return advplrt.NewError("FWFormView:" + method + ": grid " + str(0) + " não existe")
		}
		if method == "GOLINE" {
			if n := int(advplrt.ToFloat(getArg(args, 1))) - 1; n >= 0 && n < len(s.Lines) {
				if err := v.mvcSetCur(s, n); err != nil {
					return err
				}
			}
		}
		return v.push(advplrt.NewNumber(float64(s.Cur + 1)))
	case "SELECTFOLDER":
		// (cIdPasta, xAba, nTipo): a pasta da view ou, com nTipo de
		// dicionário, a pasta de campos (X3_FOLDER) do componente.
		if f := vw.folder(str(0)); f != nil {
			if i := f.sheetIndex(getArg(args, 1)); i >= 0 {
				f.Active = i
				return ok()
			}
			return v.push(advplrt.False)
		}
		if it := vw.item(str(0)); it != nil {
			it.Props["__FOLDER"] = getArg(args, 1)
			return ok()
		}
		return advplrt.NewError("FWFormView:SelectFolder: pasta " + str(0) + " não existe")
	case "GETFOLDERACTIVE":
		f := vw.folder(str(0))
		if f == nil || len(f.Sheets) == 0 {
			return v.push(advplrt.NewArray([]advplrt.Value{advplrt.NewNumber(0), advplrt.NewString("")}))
		}
		return v.push(advplrt.NewArray([]advplrt.Value{advplrt.NewNumber(float64(f.Active + 1)), advplrt.NewString(f.Sheets[f.Active][1])}))
	case "GETVIEWSTRUCT":
		it, err := needItem(0)
		if err != nil {
			return err
		}
		if it.St == nil {
			return v.push(advplrt.Nil)
		}
		return v.push(newMvcStructObject(it.St))
	case "GETCURRENTSELECT":
		id := ""
		if len(vw.Items) > 0 {
			id = vw.Items[0].ID
		}
		return v.push(advplrt.NewArray([]advplrt.Value{advplrt.NewString(id), advplrt.NewString("")}))
	case "GETVIEWOBJ", "GETVIEWOBJECT":
		it, err := needItem(0)
		if err != nil {
			return err
		}
		return v.push(advplrt.NewArray([]advplrt.Value{advplrt.NewString(it.ID), advplrt.NewString(it.Kind), vw.obj}))
	case "DEACTIVATE":
		vw.Active = false
		return ok()
	case "CLASSNAME":
		return v.push(advplrt.NewString(vw.obj.ClassName))
	}
	if mvcViewCosmetic[method] {
		vw.Props[method] = advplrt.NewArray(append([]advplrt.Value(nil), args...))
		return ok()
	}
	return fmt.Errorf("unknown method %s on object FWFormView", method)
}

// mvcViewSetValue altera um campo pela view: modelo (validações e
// gatilhos) e, se aceito, a ação de campo SetFieldAction.
func (v *VM) mvcViewSetValue(vw *mvcView, s *mvcSub, field string, x advplrt.Value) (bool, error) {
	ok, err := v.mvcSetValue(s, field, x, false)
	if err != nil || !ok {
		return ok, err
	}
	if b := vw.FieldActions[strings.ToUpper(strings.TrimSpace(field))]; isBlock(b) {
		idView := s.ID
		for _, it := range vw.Items {
			if strings.EqualFold(it.Sub, s.ID) {
				idView = it.ID
			}
		}
		if _, err := v.callBlockSync(b, vw.obj, advplrt.NewString(idView), advplrt.NewString(strings.ToUpper(strings.TrimSpace(field))), s.getValue(field)); err != nil {
			return false, err
		}
	}
	return true, nil
}

// mvcViewOk: confirmar (VldData + CommitData); fecha a view se o bloco de
// SetCloseOnOk não disser o contrário.
func (v *VM) mvcViewOk(vw *mvcView) (bool, error) {
	if vw.Model == nil {
		return false, advplrt.NewError("FWFormView:ButtonOkAction: view sem modelo (SetModel)")
	}
	m := vw.Model
	if m.Op != mvcOpView {
		if ok, err := v.mvcVld(m); err != nil || !ok {
			return false, err
		}
		if ok, err := v.mvcCommit(m); err != nil || !ok {
			return false, err
		}
	}
	closeIt := true
	if isBlock(vw.bCloseOnOk) {
		r, err := v.callBlockSync(vw.bCloseOnOk, vw.obj)
		if err != nil {
			return false, err
		}
		closeIt = advplrt.ToBool(r)
	}
	vw.Result = 0
	if closeIt {
		vw.Closed = true
	}
	return true, nil
}

// mvcViewCancel: cancelar (CancelData) e fechar.
func (v *VM) mvcViewCancel(vw *mvcView) bool {
	if vw.Model != nil && vw.Model.Active {
		if ok, err := v.mvcPE(vw.Model, vw.Model.obj, "MODELCANCEL"); err != nil || !ok {
			return false
		}
		if ok, err := v.runVld(vw.Model.bCancel, vw.Model.obj); err != nil || !ok {
			return false
		}
	}
	vw.Result, vw.Closed = 1, true
	return true
}

// layout JSON (contrato dos renderizadores de FWExecView).
type mvcLayNode struct {
	Type      string           `json:"type"` // box, folder, view
	ID        string           `json:"id"`
	Vertical  bool             `json:"vertical,omitempty"`
	Pixel     bool             `json:"pixel,omitempty"`
	Size      float64          `json:"size,omitempty"`
	Kind      string           `json:"kind,omitempty"`
	Sub       string           `json:"sub,omitempty"`
	Title     string           `json:"title,omitempty"`
	Incr      string           `json:"increment,omitempty"`
	Props     map[string]any   `json:"props,omitempty"`
	Flags     map[string]bool  `json:"flags,omitempty"`
	Fields    []map[string]any `json:"fields,omitempty"`
	Sheets    []mvcLaySheet    `json:"sheets,omitempty"`
	Active    int              `json:"active,omitempty"`
	Children  []*mvcLayNode    `json:"children,omitempty"`
	Groups    []map[string]any `json:"groups,omitempty"`
	FieldTabs []map[string]any `json:"fieldFolders,omitempty"`
}

type mvcLaySheet struct {
	ID       string        `json:"id"`
	Title    string        `json:"title"`
	Children []*mvcLayNode `json:"children,omitempty"`
}

// jsonOf converte um valor AdvPL para JSON (blocos e objetos viram true:
// o renderizador só precisa saber que existem).
func jsonOf(x advplrt.Value) any {
	switch t := x.(type) {
	case nil:
		return nil
	case *advplrt.StringValue:
		return t.Val
	case *advplrt.NumberValue:
		return t.Val
	case *advplrt.BoolValue:
		return t.Val
	case *advplrt.ArrayValue:
		out := make([]any, len(t.Elements))
		for i, e := range t.Elements {
			out[i] = jsonOf(e)
		}
		return out
	}
	if advplrt.IsNil(x) {
		return nil
	}
	if x.Type() == "D" {
		return advplrt.ToString(x)
	}
	return true
}

func mvcViewFields(st *mvcStruct) []map[string]any {
	var out []map[string]any
	for _, f := range st.Fields {
		m := map[string]any{"id": f.ID, "type": f.Tipo, "size": f.Tam, "dec": f.Dec}
		names := map[int]string{mvOrdem: "order", mvTitulo: "title", mvDescr: "descr", mvHelp: "help", mvPict: "picture",
			mvLookup: "lookup", mvCanChange: "canChange", mvFolder: "folder", mvGroup: "group", mvCombo: "combo",
			mvMaxCmb: "comboWidth", mvIniBrow: "browseInit", mvVirtual: "virtual", mvInsertLine: "insertLine", mvWidth: "width"}
		for pos, name := range names {
			if x := f.V[pos]; x != nil && !advplrt.IsNil(x) {
				m[name] = jsonOf(x)
			}
		}
		if f.Titulo != "" && m["title"] == nil {
			m["title"] = f.Titulo
		}
		out = append(out, m)
	}
	return out
}

func (vw *mvcView) layoutJSON() ([]byte, error) {
	itemNode := func(it *mvcViewItem) *mvcLayNode {
		n := &mvcLayNode{Type: "view", ID: it.ID, Kind: it.Kind, Sub: it.Sub, Incr: it.Incr,
			Flags: map[string]bool{"noInsert": it.NoInsert, "noUpdate": it.NoUpdate, "noDelete": it.NoDelete, "onlyView": it.OnlyView, "titleOn": it.TitleOn}}
		if it.TitleOn {
			n.Title = it.Title
		}
		if len(it.Props) > 0 {
			n.Props = map[string]any{}
			for k, p := range it.Props {
				if v := jsonOf(p); v != nil {
					n.Props[k] = v
				} else {
					n.Props[k] = true
				}
			}
		}
		if it.St != nil {
			n.Fields = mvcViewFields(it.St)
			for _, g := range it.St.Groups {
				n.Groups = append(n.Groups, map[string]any{"id": jsonOf(get(g, 0)), "title": jsonOf(get(g, 1)), "folder": jsonOf(get(g, 2))})
			}
			for _, f := range it.St.Folders {
				n.FieldTabs = append(n.FieldTabs, map[string]any{"id": jsonOf(get(f, 0)), "title": jsonOf(get(f, 1))})
			}
		}
		return n
	}
	used := map[*mvcViewItem]bool{}
	var build func(owner, folder, sheet string, depth int) ([]*mvcLayNode, error)
	build = func(owner, folder, sheet string, depth int) ([]*mvcLayNode, error) {
		if depth > 64 {
			return nil, fmt.Errorf("layout da view com ciclo de boxes em %s", owner)
		}
		var out []*mvcLayNode
		for _, b := range vw.Boxes {
			if !strings.EqualFold(b.Owner, owner) || !strings.EqualFold(b.Folder, folder) || !strings.EqualFold(b.Sheet, sheet) {
				continue
			}
			n := &mvcLayNode{Type: "box", ID: b.ID, Vertical: b.Vertical, Pixel: b.Pixel, Size: b.Size}
			for _, it := range vw.Items {
				if strings.EqualFold(it.Box, b.ID) {
					n.Children = append(n.Children, itemNode(it))
					used[it] = true
				}
			}
			kids, err := build(b.ID, "", "", depth+1)
			if err != nil {
				return nil, err
			}
			n.Children = append(n.Children, kids...)
			for _, f := range vw.Folders {
				if !strings.EqualFold(f.Owner, b.ID) {
					continue
				}
				fn := &mvcLayNode{Type: "folder", ID: f.ID, Active: f.Active}
				for _, s := range f.Sheets {
					ks, err := build("", f.ID, s[0], depth+1)
					if err != nil {
						return nil, err
					}
					fn.Sheets = append(fn.Sheets, mvcLaySheet{ID: s[0], Title: s[1], Children: ks})
				}
				n.Children = append(n.Children, fn)
			}
			out = append(out, n)
		}
		return out, nil
	}
	root, err := build("", "", "", 0)
	if err != nil {
		return nil, err
	}
	for _, it := range vw.Items {
		if !used[it] {
			if it.Box == "" {
				return nil, fmt.Errorf("componente %s da view sem box (SetOwnerView)", it.ID)
			}
			return nil, fmt.Errorf("componente %s da view num box inexistente: %s", it.ID, it.Box)
		}
	}
	type btn struct {
		Title string `json:"title"`
		Res   string `json:"resource,omitempty"`
		Tip   string `json:"tooltip,omitempty"`
		Key   int    `json:"key,omitempty"`
		Ops   []int  `json:"ops,omitempty"`
		Bar   bool   `json:"bar,omitempty"`
	}
	lay := struct {
		Desc    string        `json:"desc"`
		Op      int           `json:"operation"`
		Root    []*mvcLayNode `json:"root"`
		Buttons []btn         `json:"buttons,omitempty"`
		Fields  []string      `json:"fieldActions,omitempty"`
	}{Desc: vw.Desc, Root: root}
	if vw.Model != nil {
		lay.Op = vw.Model.Op
		if lay.Desc == "" {
			lay.Desc = vw.Model.Desc
		}
	}
	for _, b := range vw.Buttons {
		lay.Buttons = append(lay.Buttons, btn{b.Title, b.Res, b.Tip, b.Key, b.Ops, b.Bar})
	}
	for k := range vw.FieldActions {
		lay.Fields = append(lay.Fields, k)
	}
	return json.Marshal(lay)
}

func get(a []advplrt.Value, i int) advplrt.Value {
	if i < len(a) {
		return a[i]
	}
	return advplrt.Nil
}

func (v *VM) registerMvcViewNatives(n map[string]nativeFn) {
	n["FWFORMVIEW"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return newMvcViewObject(), nil
	}
	// FWLoadView(cFonte): o ViewDef do fonte.
	n["FWLOADVIEW"] = func(args []advplrt.Value) (advplrt.Value, error) {
		src := getArgString(args, 0, "")
		key := v.resolveDef(src, "VIEWDEF")
		if key == "" {
			return advplrt.Nil, advplrt.NewError("FWLoadView: ViewDef de " + strings.TrimSpace(src) + " não encontrado")
		}
		r, err := v.callFuncSync(key)
		if err != nil {
			return advplrt.Nil, err
		}
		if _, ok := mvcViewOf(r); !ok {
			return advplrt.Nil, advplrt.NewError("FWLoadView: ViewDef de " + strings.TrimSpace(src) + " não devolveu um FWFormView")
		}
		return r, nil
	}
	n["FWEXECVIEW"] = v.fwExecView
	// FWViewActive([oView]): view ativa; com parâmetro, define.
	n["FWVIEWACTIVE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		prev := advplrt.Value(advplrt.Nil)
		if v.viewActive != nil {
			prev = v.viewActive.obj
		}
		if vw, ok := mvcViewOf(getArg(args, 0)); ok {
			v.viewActive = vw
		}
		return prev, nil
	}
}
