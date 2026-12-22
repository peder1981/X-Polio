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
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// TestDialogSpecUnmarshal exercises the exact JSON shape pkg/vm/dialog.go's
// buildDialogSpec produces — the two packages don't share Go types (the
// wire format is the only contract between them), so a tag drift on either
// side would otherwise fail silently at runtime instead of at compile time.
func TestDialogSpecUnmarshal(t *testing.T) {
	raw := `{
		"title": "Cadastro rapido",
		"rows": [
			[{"kind":"say","text":"Nome:","x":10,"y":10,"index":0},
			 {"kind":"get","name":"cNome","value":"MARIA","picture":"","x":60,"y":10,"index":0}]
		],
		"buttons": [
			{"kind":"button","text":"Confirmar","index":0,"x":10,"y":80}
		]
	}`

	var spec dialogSpec
	if err := json.Unmarshal([]byte(raw), &spec); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if spec.Title != "Cadastro rapido" {
		t.Errorf("Title = %q", spec.Title)
	}
	if len(spec.Rows) != 1 || len(spec.Rows[0]) != 2 {
		t.Fatalf("unexpected Rows shape: %+v", spec.Rows)
	}
	if spec.Rows[0][0].Kind != "say" || spec.Rows[0][0].Text != "Nome:" {
		t.Errorf("say control = %+v", spec.Rows[0][0])
	}
	if spec.Rows[0][1].Kind != "get" || spec.Rows[0][1].Name != "cNome" || spec.Rows[0][1].Value != "MARIA" {
		t.Errorf("get control = %+v", spec.Rows[0][1])
	}
	if len(spec.Buttons) != 1 || spec.Buttons[0].Text != "Confirmar" {
		t.Errorf("Buttons = %+v", spec.Buttons)
	}
}

// TestDialogActionMarshal checks the response shape pkg/vm/dialog.go's
// runDialog expects back: Action, Index, and a flat Data map keyed by GET
// variable name (used for writeback into the AdvPL locals).
func TestDialogActionMarshal(t *testing.T) {
	act := dialogAction{
		Action: "button",
		Index:  0,
		Data:   map[string]string{"cNome": "JOAO PEREIRA", "cCid": "SAO PAULO"},
	}
	data, err := json.Marshal(act)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("round-trip unmarshal: %v", err)
	}
	if got["action"] != "button" {
		t.Errorf("action = %v", got["action"])
	}
	values, ok := got["data"].(map[string]any)
	if !ok || values["cNome"] != "JOAO PEREIRA" {
		t.Errorf("data = %v", got["data"])
	}
}

func TestMinFloat(t *testing.T) {
	if got := minFloat(3, 5); got != 3 {
		t.Errorf("minFloat(3,5) = %v, want 3", got)
	}
	if got := minFloat(5, 3); got != 3 {
		t.Errorf("minFloat(5,3) = %v, want 3", got)
	}
}

// Combo, radio, check e memo (ParamBox/Pergunte): o valor inicial aparece no
// widget e a alteração volta no formato que a VM lê (índice 1-based, T/F).
func TestDialogCamposNovosTipos(t *testing.T) {
	test.NewApp()
	combo := newDlgField(&dlgControl{Kind: "combo", Options: []string{"A", "B"}, Value: "2"})
	if s := combo.obj.(*widget.Select); s.Selected != "B" {
		t.Fatalf("combo inicial %q", s.Selected)
	}
	combo.obj.(*widget.Select).SetSelectedIndex(0)
	radio := newDlgField(&dlgControl{Kind: "radio", Options: []string{"X", "Y"}, Value: "1"})
	radio.obj.(*widget.RadioGroup).SetSelected("Y")
	check := newDlgField(&dlgControl{Kind: "check", Value: "F"})
	check.obj.(*widget.Check).SetChecked(true)
	memo := newDlgField(&dlgControl{Kind: "memo", Value: "a"})
	memo.entry.SetText("linha 1\nlinha 2")
	get := newDlgField(&dlgControl{Kind: "get", Value: "ABC"})
	got := []string{combo.get(), radio.get(), check.get(), memo.get(), get.get()}
	want := []string{"1", "2", "T", "linha 1\nlinha 2", "ABC"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("campo %d: %q, quer %q", i, got[i], want[i])
		}
	}
}

func TestDialogGradeEditavel(t *testing.T) {
	test.NewApp()
	ctl := &dlgControl{Kind: "grid", Edit: true, CanAdd: true, CanDel: true, Value: "1", EditCols: []string{"2"},
		Columns: []gridColumn{{Property: "1", Label: "Cod"}, {Property: "2", Label: "Qtd"}},
		Items:   []map[string]any{{"recno": 1, "1": "A", "2": "5", "__del": false}}}
	f := newDlgField(ctl)
	g := f.obj.(*container.Scroll).Content.(*fyne.Container)
	// cabeçalho, 1 linha, botão de incluir
	if len(g.Objects) != 3 {
		t.Fatalf("objetos: %d", len(g.Objects))
	}
	linha := g.Objects[1].(*fyne.Container)
	linha.Objects[2].(*fyne.Container).Objects[0].(*widget.Entry).SetText("9")
	g.Objects[2].(*widget.Button).OnTapped()
	var r struct {
		N    int
		Rows []struct {
			Src   int
			Del   bool
			Cells map[string]string
		}
	}
	if err := json.Unmarshal([]byte(f.get()), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Rows) != 2 || r.Rows[0].Src != 1 || r.Rows[0].Cells["2"] != "9" || r.Rows[0].Cells["1"] != "A" || r.Rows[1].Src != 0 {
		t.Fatalf("resposta: %+v", r)
	}
}
