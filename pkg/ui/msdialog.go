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

// dlgControl/dialogSpec/dialogAction mirror the JSON wire format vm.DialogUI
// speaks (pkg/vm/dialog.go) — a control declared via `@ x,y SAY/GET/BUTTON`,
// already grouped into rows by the VM's y/x grid heuristic before it
// reaches here. Only the JSON-tagged fields exist on the wire; the VM keeps
// type/codeblock/frame info server-side and only needs the raw text back.
type dlgControl struct {
	Kind    string   `json:"kind"` // say | get | button | combo | radio | check | memo
	Name    string   `json:"name,omitempty"`
	Options []string `json:"options,omitempty"` // combo/radio: Value é o índice 1-based
	Text    string   `json:"text,omitempty"`
	Value   string   `json:"value,omitempty"`
	Picture string   `json:"picture,omitempty"`
	Width   float64  `json:"width,omitempty"`
	Index   int      `json:"index"`
	X       float64  `json:"x"`
	Y       float64  `json:"y"`
	// grid: colunas, linhas ("recno", "__mark", "__cor") e se tem marca;
	// a resposta leva os recnos marcados (ou o escolhido), por vírgula.
	Columns []gridColumn     `json:"columns,omitempty"`
	Items   []map[string]any `json:"items,omitempty"`
	Mark    bool             `json:"mark,omitempty"`
	// grade editável (aHeader/aCols): colunas editáveis, incluir/excluir
	// linha e a linha corrente em Value; a resposta é o JSON de editGridResp.
	Edit     bool     `json:"edit,omitempty"`
	EditCols []string `json:"editCols,omitempty"`
	CanAdd   bool     `json:"canAdd,omitempty"`
	CanDel   bool     `json:"canDel,omitempty"`
	Max      int      `json:"max,omitempty"`
}

type gridColumn struct {
	Property string `json:"property"`
	Label    string `json:"label"`
}

// gridRowText é o texto de uma linha da grade: legenda e colunas.
func gridRowText(ctl *dlgControl, it map[string]any) string {
	var partes []string
	if c, ok := it["__cor"].(string); ok && c != "" {
		partes = append(partes, "("+c+")")
	}
	for _, c := range ctl.Columns {
		partes = append(partes, fmt.Sprint(it[c.Property]))
	}
	return strings.Join(partes, " | ")
}

func gridRecno(it map[string]any) string {
	return fmt.Sprint(it["recno"])
}

type dialogSpec struct {
	Title   string          `json:"title"`
	Rows    [][]*dlgControl `json:"rows"`
	Buttons []*dlgControl   `json:"buttons"`
}

type dialogAction struct {
	Action string            `json:"action"` // button | close
	Index  int               `json:"index"`
	Data   map[string]string `json:"data"`
}

// Dialog implements vm.DialogUI: renders a legacy MSDIALOG (`DEFINE
// MSDIALOG` / `@ x,y SAY|GET|BUTTON` / `ACTIVATE MSDIALOG`) as a real Fyne
// dialog and blocks until the user clicks a button or dismisses it.
//
// This method is called from the VM's own goroutine, which must NOT be the
// Fyne main/event goroutine — the VM run loop needs to be started via
// `go v.Run()` (see cmd/advpp-ide, cmd/adveditor) rather than called
// directly from a menu handler, exactly so that blocking here waiting on
// the result channel doesn't freeze the event loop that has to process the
// button clicks resolving that same channel.
func (p *FyneUIProvider) Dialog(specJSON []byte) []byte {
	var spec dialogSpec
	if err := json.Unmarshal(specJSON, &spec); err != nil {
		return nil
	}

	fields := make(map[string]*dlgField)
	rows := container.NewVBox()
	for _, row := range spec.Rows {
		line := container.NewHBox()
		for _, ctl := range row {
			if ctl.Kind == "say" {
				line.Add(widget.NewLabel(ctl.Text))
				continue
			}
			f := newDlgField(ctl)
			fields[ctl.Name] = f
			line.Add(f.box)
		}
		rows.Add(line)
	}
	scroll := container.NewVScroll(rows)
	scroll.SetMinSize(fyne.NewSize(420, minFloat(float32(len(spec.Rows))*44, 360)))

	result := make(chan dialogAction, 1)
	var dlg *dialog.CustomDialog
	sent := false
	send := func(act dialogAction) {
		if sent {
			return
		}
		sent = true
		result <- act
		dlg.Hide()
	}

	buttons := container.NewHBox()
	for i, btn := range spec.Buttons {
		index := i
		buttons.Add(widget.NewButton(btn.Text, func() {
			data := make(map[string]string, len(fields))
			for name, f := range fields {
				data[name] = f.get()
			}
			send(dialogAction{Action: "button", Index: index, Data: data})
		}))
	}

	content := container.NewBorder(nil, buttons, nil, nil, scroll)
	dlg = dialog.NewCustomWithoutButtons(spec.Title, content, p.window)
	dlg.SetOnClosed(func() {
		// Escape / programmatic dismiss without a button click.
		send(dialogAction{Action: "close"})
	})
	dlg.Show()

	act := <-result
	data, _ := json.Marshal(act)
	return data
}

// dlgField é um campo editável do diálogo: o widget, o que vai no layout e
// a leitura do valor no formato do protocolo (índice 1-based, T/F, texto).
type dlgField struct {
	obj   fyne.CanvasObject
	box   fyne.CanvasObject
	entry *widget.Entry
	get   func() string
}

func newDlgField(ctl *dlgControl) *dlgField {
	idx := func(opt string) string {
		for i, o := range ctl.Options {
			if o == opt {
				return strconv.Itoa(i + 1)
			}
		}
		return "0"
	}
	inicial := ""
	if i, err := strconv.Atoi(ctl.Value); err == nil && i >= 1 && i <= len(ctl.Options) {
		inicial = ctl.Options[i-1]
	}
	switch ctl.Kind {
	case "combo":
		s := widget.NewSelect(ctl.Options, nil)
		if inicial != "" {
			s.SetSelected(inicial)
		}
		return &dlgField{obj: s, box: s, get: func() string { return idx(s.Selected) }}
	case "radio":
		r := widget.NewRadioGroup(ctl.Options, nil)
		r.SetSelected(inicial)
		return &dlgField{obj: r, box: r, get: func() string { return idx(r.Selected) }}
	case "check":
		c := widget.NewCheck("", nil)
		c.SetChecked(ctl.Value == "T")
		return &dlgField{obj: c, box: c, get: func() string {
			if c.Checked {
				return "T"
			}
			return "F"
		}}
	case "grid":
		if ctl.Edit {
			return newEditGridField(ctl)
		}
		var labels, recnos []string
		for i, it := range ctl.Items {
			// o número da linha deixa o rótulo único (linhas iguais)
			labels = append(labels, fmt.Sprintf("%d. %s", i+1, gridRowText(ctl, it)))
			recnos = append(recnos, gridRecno(it))
		}
		size := fyne.NewSize(520, 300)
		if ctl.Mark {
			marcado := make([]bool, len(labels))
			for i := range marcado {
				marcado[i] = ctl.Items[i]["__mark"] == true
			}
			// widget.List recicla as linhas: aguenta as 5000 da grade
			list := widget.NewList(func() int { return len(labels) },
				func() fyne.CanvasObject { return widget.NewCheck("", nil) },
				func(id widget.ListItemID, o fyne.CanvasObject) {
					c := o.(*widget.Check)
					c.OnChanged = nil
					c.SetText(labels[id])
					c.SetChecked(marcado[id])
					c.OnChanged = func(b bool) { marcado[id] = b }
				})
			box := container.NewGridWrap(size, list)
			return &dlgField{obj: list, box: box, get: func() string {
				var sel []string
				for i, m := range marcado {
					if m {
						sel = append(sel, recnos[i])
					}
				}
				return strings.Join(sel, ",")
			}}
		}
		escolhido := -1
		list := widget.NewList(func() int { return len(labels) },
			func() fyne.CanvasObject { return widget.NewLabel("") },
			func(id widget.ListItemID, o fyne.CanvasObject) { o.(*widget.Label).SetText(labels[id]) })
		list.OnSelected = func(id widget.ListItemID) { escolhido = id }
		box := container.NewGridWrap(size, list)
		return &dlgField{obj: list, box: box, get: func() string {
			if escolhido >= 0 && escolhido < len(recnos) {
				return recnos[escolhido]
			}
			return ""
		}}
	case "memo":
		e := widget.NewMultiLineEntry()
		e.SetText(ctl.Value)
		box := container.New(layout.NewGridWrapLayout(fyne.NewSize(360, 90)), e)
		return &dlgField{obj: e, box: box, entry: e, get: func() string { return e.Text }}
	}
	e := widget.NewEntry()
	e.SetText(ctl.Value)
	return &dlgField{obj: e, box: newSizedEntry(e, ctl), entry: e, get: func() string { return e.Text }}
}

// entryWidth decide a largura de um campo de entrada. A ordem reflete quem
// sabe mais sobre o dado: o SIZE declarado no fonte vence; sem ele, a
// PICTURE indica o formato; sem nenhum dos dois, sobra o valor atual. O piso
// existe porque o MinSize padrão do widget.Entry, dentro de um HBox, rende
// uma caixa estreita demais para qualquer conteúdo real -- campos que
// aparentavam caber 2 ou 3 caracteres enquanto se esperava uma data ou um
// histórico inteiro.
func entryWidth(ctl *dlgControl) float32 {
	const (
		porCaractere = 8.5 // largura média de um caractere na fonte padrão
		folga        = 16.0
		minimo       = 90.0
		maximo       = 460.0
	)

	if ctl.Width > 0 {
		// SIZE vem em unidades PIXEL do AdvPL, a mesma escala das
		// coordenadas do diálogo: usada direto, com a folga da borda.
		return clampFloat(float32(ctl.Width)+folga, minimo, maximo)
	}

	chars := len([]rune(ctl.Picture))
	if v := len([]rune(ctl.Value)); v > chars {
		chars = v
	}

	return clampFloat(float32(chars)*porCaractere+folga, minimo, maximo)
}

// newSizedEntry embrulha o campo num container que impõe a largura
// calculada. widget.Entry não expõe MinSize gravável, então o tamanho tem
// de vir do layout que o contém.
func newSizedEntry(e *widget.Entry, ctl *dlgControl) fyne.CanvasObject {
	tamanho := fyne.NewSize(entryWidth(ctl), e.MinSize().Height)
	caixa := container.New(layout.NewGridWrapLayout(tamanho), e)
	return caixa
}

func clampFloat(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func minFloat(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}
