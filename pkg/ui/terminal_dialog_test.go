package ui

import "testing"

// Os valores do formulário do terminal voltam no formato do protocolo do
// diálogo (índice 1-based, T/F, texto); os rótulos viram nota.
func TestTerminalDialogCampos(t *testing.T) {
	spec := &dialogSpec{Rows: [][]*dlgControl{
		{{Kind: "say", Text: "Erro: x"}},
		{{Kind: "say", Text: "Codigo"}, {Kind: "get", Name: "MV_PAR01", Value: "ABC"}},
		{{Kind: "say", Text: "Tipo"}, {Kind: "combo", Name: "MV_PAR02", Value: "2", Options: []string{"A", "B"}}},
		{{Kind: "say", Text: "Marca"}, {Kind: "check", Name: "MV_PAR03", Value: "F"}},
		{{Kind: "say", Text: "Obs"}, {Kind: "memo", Name: "MV_PAR04", Value: "m"}},
	}}
	fields, vals, checks := termDialogFields(spec)
	if len(fields) != 5 { // nota + 4 campos
		t.Fatalf("%d campos", len(fields))
	}
	if *vals["MV_PAR02"] != "2" || *checks["MV_PAR03"] {
		t.Fatalf("iniciais: %q %v", *vals["MV_PAR02"], *checks["MV_PAR03"])
	}
	*vals["MV_PAR01"] = "XYZ"
	*vals["MV_PAR02"] = "1"
	*checks["MV_PAR03"] = true
	d := termDialogData(vals, checks)
	if d["MV_PAR01"] != "XYZ" || d["MV_PAR02"] != "1" || d["MV_PAR03"] != "T" || d["MV_PAR04"] != "m" {
		t.Fatalf("dados %v", d)
	}
}

// A grade do browse começa com os recnos já marcados e o texto da linha
// traz a legenda e as colunas.
func TestTerminalDialogGrade(t *testing.T) {
	g := &dlgControl{Kind: "grid", Name: "G", Mark: true, Columns: []gridColumn{{Property: "COD"}, {Property: "NOME"}},
		Items: []map[string]any{{"recno": 1, "COD": "1", "NOME": "UM", "__mark": true, "__cor": "verde"}, {"recno": 2, "COD": "2", "NOME": "DOIS"}, {"recno": 3, "__mark": true}}}
	fields, vals, _ := termDialogFields(&dialogSpec{Rows: [][]*dlgControl{{g}}})
	if len(fields) != 1 || *vals["G"] != "1,3" {
		t.Fatalf("campos %d, inicial %q", len(fields), *vals["G"])
	}
	if s := gridRowText(g, g.Items[0]); s != "(verde) | 1 | UM" {
		t.Fatalf("linha %q", s)
	}
}
