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

package ui

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// mvcSpec/mvcAct espelham o formato do FWExecView (pkg/vm/mvc_execview.go):
// os pacotes não compartilham tipos, o JSON é o contrato.
type mvcField struct {
	ID        string   `json:"id"`
	Type      string   `json:"type"`
	Size      int      `json:"size"`
	Dec       int      `json:"dec"`
	Title     string   `json:"title"`
	CanChange *bool    `json:"canChange"`
	Combo     []string `json:"combo"`
}

type mvcSheet struct {
	ID       string     `json:"id"`
	Title    string     `json:"title"`
	Children []*mvcNode `json:"children"`
}

type mvcNode struct {
	Type     string          `json:"type"`
	ID       string          `json:"id"`
	Vertical bool            `json:"vertical"`
	Kind     string          `json:"kind"`
	Sub      string          `json:"sub"`
	Title    string          `json:"title"`
	Flags    map[string]bool `json:"flags"`
	Fields   []*mvcField     `json:"fields"`
	Sheets   []*mvcSheet     `json:"sheets"`
	Active   int             `json:"active"`
	Children []*mvcNode      `json:"children"`
}

type mvcLine struct {
	Values   map[string]any `json:"values"`
	Deleted  bool           `json:"deleted"`
	Inserted bool           `json:"inserted"`
}

type mvcSubData struct {
	Grid  bool       `json:"grid"`
	Line  int        `json:"line"`
	Lines []*mvcLine `json:"lines"`
}

type mvcButton struct {
	Title   string `json:"title"`
	Tooltip string `json:"tooltip"`
	Ops     []int  `json:"ops"`
}

type mvcSpec struct {
	Title      string `json:"title"`
	Operation  int    `json:"operation"`
	ReadOnly   bool   `json:"readOnly"`
	Error      string `json:"error"`
	ErrorField string `json:"errorField"`
	OkLabel    string `json:"okLabel"`
	CancelLbl  string `json:"cancelLabel"`
	NoOk       bool   `json:"noOk"`
	Layout     struct {
		Desc    string       `json:"desc"`
		Root    []*mvcNode   `json:"root"`
		Buttons []*mvcButton `json:"buttons"`
	} `json:"layout"`
	Data map[string]*mvcSubData `json:"data"`
}

type mvcAct struct {
	Action string   `json:"action"`
	Sub    string   `json:"sub,omitempty"`
	Line   int      `json:"line,omitempty"`
	Field  string   `json:"field,omitempty"`
	Value  string   `json:"value,omitempty"`
	Index  int      `json:"index"`
	Sets   []mvcAct `json:"sets,omitempty"`
}

// mvcInput é um campo editável da tela: o widget e o texto original (para
// mandar à VM só o que mudou).
type mvcInput struct {
	sub, field string
	line       int
	w          fyne.CanvasObject
	orig       string
	combo      []string
}

func (in *mvcInput) text() string {
	switch w := in.w.(type) {
	case *widget.Entry:
		return w.Text
	case *widget.Select:
		return comboValue(w.Selected)
	case *widget.Check:
		if w.Checked {
			return "T"
		}
		return "F"
	}
	return ""
}

func (in *mvcInput) disabled() bool {
	if d, ok := in.w.(fyne.Disableable); ok {
		return d.Disabled()
	}
	return true
}

func comboValue(opt string) string {
	if i := strings.Index(opt, "="); i >= 0 {
		return strings.TrimSpace(opt[:i])
	}
	return strings.TrimSpace(opt)
}

// mvcForm monta a tela de um spec; as edições ficam nos widgets até um
// botão gerar a ação (com as alterações pendentes em Sets).
type mvcForm struct {
	spec        *mvcSpec
	inputs      map[string]*mvcInput // "SUB|linha|CAMPO"
	order       []string
	content     fyne.CanvasObject
	userButtons []*widget.Button
	okButton    *widget.Button
	errLabel    *widget.Label
	onAction    func([]byte)
}

func newMvcForm(spec *mvcSpec) *mvcForm {
	f := &mvcForm{spec: spec, inputs: map[string]*mvcInput{}}
	f.content = f.nodes(spec.Layout.Root)
	for i, b := range spec.Layout.Buttons {
		if len(b.Ops) > 0 && !containsInt(b.Ops, spec.Operation) {
			continue
		}
		idx := i
		btn := widget.NewButton(b.Title, func() { f.emit(mvcAct{Action: "button", Index: idx}) })
		f.userButtons = append(f.userButtons, btn)
	}
	if spec.Error != "" {
		f.errLabel = widget.NewLabel(spec.Error)
		f.errLabel.Importance = widget.DangerImportance
		f.errLabel.Wrapping = fyne.TextWrapWord
	}
	if !spec.ReadOnly && !spec.NoOk {
		lbl := spec.OkLabel
		if lbl == "" {
			lbl = "Confirmar"
		}
		f.okButton = widget.NewButton(lbl, func() { f.emit(mvcAct{Action: "ok"}) })
		f.okButton.Importance = widget.HighImportance
	}
	return f
}

func containsInt(a []int, x int) bool {
	for _, v := range a {
		if v == x {
			return true
		}
	}
	return false
}

// action serializa a ação com as alterações pendentes.
func (f *mvcForm) action(a mvcAct) []byte {
	for _, k := range f.order {
		in := f.inputs[k]
		if t := in.text(); t != in.orig {
			a.Sets = append(a.Sets, mvcAct{Action: "set", Sub: in.sub, Line: in.line, Field: in.field, Value: t})
		}
	}
	b, _ := json.Marshal(a)
	return b
}

func (f *mvcForm) emit(a mvcAct) {
	if f.onAction != nil {
		f.onAction(f.action(a))
	}
}

func (f *mvcForm) nodes(list []*mvcNode) fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(list))
	cols := len(list) > 0
	for _, n := range list {
		objs = append(objs, f.node(n))
		cols = cols && n.Type == "box" && n.Vertical
	}
	if cols {
		// ponytail: colunas iguais; o percentual dos boxes verticais não é
		// aplicado no Fyne (sem layout proporcional pronto).
		return container.NewGridWithColumns(len(objs), objs...)
	}
	return container.NewVBox(objs...)
}

func (f *mvcForm) node(n *mvcNode) fyne.CanvasObject {
	switch n.Type {
	case "box":
		return f.nodes(n.Children)
	case "folder":
		tabs := container.NewAppTabs()
		for _, s := range n.Sheets {
			tabs.Append(container.NewTabItem(s.Title, f.nodes(s.Children)))
		}
		if n.Active >= 0 && n.Active < len(tabs.Items) {
			tabs.SelectIndex(n.Active)
		}
		return tabs
	}
	var body fyne.CanvasObject = widget.NewLabel("")
	d := f.spec.Data[n.Sub]
	switch {
	case n.Kind == "FIELD" && d != nil && len(d.Lines) > 0:
		form := container.New(layout.NewFormLayout())
		for _, fld := range n.Fields {
			title := fld.Title
			if title == "" {
				title = fld.ID
			}
			lbl := widget.NewLabel(title)
			if fld.ID == f.spec.ErrorField {
				lbl.Importance = widget.DangerImportance
			}
			form.Add(lbl)
			form.Add(f.input(n, fld, d.Lines[0], 1))
		}
		body = form
	case n.Kind == "GRID" && d != nil:
		body = f.grid(n, d)
	}
	if n.Title != "" {
		return container.NewVBox(widget.NewLabelWithStyle(n.Title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), body)
	}
	return body
}

func (f *mvcForm) grid(n *mvcNode, d *mvcSubData) fyne.CanvasObject {
	cols := len(n.Fields) + 1
	g := container.NewGridWithColumns(cols)
	g.Add(widget.NewLabel(""))
	for _, fld := range n.Fields {
		t := fld.Title
		if t == "" {
			t = fld.ID
		}
		g.Add(widget.NewLabelWithStyle(t, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	}
	for i, l := range d.Lines {
		line := i + 1
		if !f.spec.ReadOnly && !n.Flags["noDelete"] {
			act, lbl := "deleteline", "✕"
			if l.Deleted {
				act, lbl = "undeleteline", "↺"
			}
			g.Add(widget.NewButton(lbl, func() { f.emit(mvcAct{Action: act, Sub: n.Sub, Line: line}) }))
		} else {
			g.Add(widget.NewLabel(""))
		}
		for _, fld := range n.Fields {
			g.Add(f.input(n, fld, l, line))
		}
	}
	if f.spec.ReadOnly || n.Flags["noInsert"] {
		return g
	}
	add := widget.NewButton("Incluir linha", func() { f.emit(mvcAct{Action: "addline", Sub: n.Sub}) })
	return container.NewVBox(g, container.NewHBox(add))
}

func mvcText(fld *mvcField, v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case float64:
		if fld.Dec > 0 {
			return strings.Replace(strconv.FormatFloat(x, 'f', fld.Dec, 64), ".", ",", 1)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		if x {
			return "T"
		}
		return "F"
	case string:
		return x
	}
	return fmt.Sprint(v)
}

func (f *mvcForm) input(n *mvcNode, fld *mvcField, l *mvcLine, line int) fyne.CanvasObject {
	val := mvcText(fld, l.Values[fld.ID])
	in := &mvcInput{sub: n.Sub, field: fld.ID, line: line, orig: val, combo: fld.Combo}
	edit := !f.spec.ReadOnly && (fld.CanChange == nil || *fld.CanChange) && !l.Deleted &&
		!n.Flags["onlyView"] && !(n.Kind == "GRID" && n.Flags["noUpdate"] && !l.Inserted)
	switch {
	case len(fld.Combo) > 0:
		s := widget.NewSelect(fld.Combo, nil)
		for _, o := range fld.Combo {
			if comboValue(o) == val {
				s.Selected = o
			}
		}
		in.w = s
	case fld.Type == "L":
		c := widget.NewCheck("", nil)
		c.Checked = val == "T"
		in.w = c
	default:
		e := widget.NewEntry()
		e.SetText(val)
		if fld.Type == "D" {
			e.SetPlaceHolder("AAAA-MM-DD")
		}
		in.w = e
	}
	if !edit {
		in.w.(fyne.Disableable).Disable()
	}
	k := fmt.Sprintf("%s|%d|%s", n.Sub, line, fld.ID)
	f.inputs[k] = in
	f.order = append(f.order, k)
	return in.w
}

// MVCView implementa vm.MVCViewUI: mostra a tela do FWExecView como diálogo
// Fyne e bloqueia até um botão (ou fechar) gerar a ação. A VM aplica a ação
// e chama de novo com a tela atualizada. Como Dialog, roda na goroutine da
// VM, nunca na do Fyne.
func (p *FyneUIProvider) MVCView(specJSON []byte) []byte {
	var spec mvcSpec
	if err := json.Unmarshal(specJSON, &spec); err != nil {
		return nil
	}
	f := newMvcForm(&spec)
	result := make(chan []byte, 1)
	var dlg *dialog.CustomDialog
	sent := false
	f.onAction = func(b []byte) {
		if sent {
			return
		}
		sent = true
		result <- b
		dlg.Hide()
	}
	cancel := spec.CancelLbl
	if cancel == "" {
		cancel = "Cancelar"
		if spec.ReadOnly {
			cancel = "Fechar"
		}
	}
	foot := container.NewHBox(layout.NewSpacer())
	if f.okButton != nil {
		foot.Add(f.okButton)
	}
	foot.Add(widget.NewButton(cancel, func() { f.emit(mvcAct{Action: "cancel"}) }))
	top := container.NewVBox()
	if len(f.userButtons) > 0 {
		bar := container.NewHBox()
		for _, b := range f.userButtons {
			bar.Add(b)
		}
		top.Add(bar)
	}
	if f.errLabel != nil {
		top.Add(f.errLabel)
	}
	scroll := container.NewScroll(f.content)
	scroll.SetMinSize(fyne.NewSize(760, 420))
	title := spec.Title
	if title == "" {
		title = spec.Layout.Desc
	}
	dlg = dialog.NewCustomWithoutButtons(title, container.NewBorder(top, foot, nil, nil, scroll), p.window)
	dlg.SetOnClosed(func() { f.emit(mvcAct{Action: "close"}) })
	dlg.Show()
	return <-result
}
