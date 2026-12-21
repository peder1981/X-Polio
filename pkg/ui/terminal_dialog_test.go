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
