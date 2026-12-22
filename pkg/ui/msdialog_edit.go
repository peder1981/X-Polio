package ui

import (
	"encoding/json"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// editGridRow é o estado de uma linha da grade editável.
type editGridRow struct {
	src     int // linha de origem (1-based); 0: linha nova
	del     *widget.Check
	entries map[string]*widget.Entry
}

// editGridResp é o que a grade devolve à VM (Data[nome]): a linha corrente e,
// para cada linha, a origem, a marca de exclusão e o texto das células.
type editGridResp struct {
	N    int                `json:"n"`
	Rows []editGridRespLine `json:"rows"`
}

type editGridRespLine struct {
	Src   int               `json:"src"`
	Del   bool              `json:"del"`
	Cells map[string]string `json:"cells"`
}

// newEditGridField desenha a grade editável do MSDIALOG: uma linha de
// campos por linha do aCols, a coluna de exclusão e o botão de incluir.
func newEditGridField(ctl *dlgControl) *dlgField {
	editavel := map[string]bool{}
	for _, c := range ctl.EditCols {
		editavel[c] = true
	}
	cur, _ := strconv.Atoi(ctl.Value)
	if cur < 1 {
		cur = 1
	}
	var rows []*editGridRow
	box := container.NewVBox()

	cabec := container.NewHBox(widget.NewLabel("   "))
	for _, c := range ctl.Columns {
		cabec.Add(container.New(layout.NewGridWrapLayout(fyne.NewSize(110, 30)), widget.NewLabelWithStyle(c.Label, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})))
	}
	if ctl.CanDel {
		cabec.Add(widget.NewLabel("Excl."))
	}
	box.Add(cabec)

	novaLinha := func(src int, it map[string]any) {
		r := &editGridRow{src: src, entries: map[string]*widget.Entry{}}
		idx := len(rows) + 1
		linha := container.NewHBox(widget.NewButton(strconv.Itoa(idx), func() { cur = idx }))
		for _, c := range ctl.Columns {
			txt := ""
			if it != nil {
				if s, ok := it[c.Property].(string); ok {
					txt = s
				}
			}
			e := widget.NewEntry()
			e.SetText(txt)
			if !editavel[c.Property] {
				e.Disable()
			}
			e.OnChanged = func(string) { cur = idx }
			r.entries[c.Property] = e
			linha.Add(container.New(layout.NewGridWrapLayout(fyne.NewSize(110, e.MinSize().Height)), e))
		}
		if ctl.CanDel {
			r.del = widget.NewCheck("", nil)
			r.del.SetChecked(it != nil && it["__del"] == true)
			linha.Add(r.del)
		}
		rows = append(rows, r)
		box.Add(linha)
	}
	for i, it := range ctl.Items {
		novaLinha(i+1, it)
	}
	if ctl.CanAdd {
		box.Add(widget.NewButton("Incluir linha", func() {
			if ctl.Max > 0 && len(rows) >= ctl.Max {
				return
			}
			novaLinha(0, nil)
			box.Refresh()
		}))
	}
	scroll := container.NewScroll(box)
	scroll.SetMinSize(fyne.NewSize(520, 300))
	return &dlgField{obj: scroll, box: scroll, get: func() string {
		resp := editGridResp{N: cur}
		for _, r := range rows {
			l := editGridRespLine{Src: r.src, Del: r.del != nil && r.del.Checked, Cells: map[string]string{}}
			for p, e := range r.entries {
				l.Cells[p] = e.Text
			}
			resp.Rows = append(resp.Rows, l)
		}
		b, _ := json.Marshal(resp)
		return string(b)
	}}
}
