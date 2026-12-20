package db

import (
	"path/filepath"
	"testing"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Voltar a uma área reposiciona no mesmo registro; DbSeek segue a chave
// do SIX da ordem corrente (prefixo, menor chave primeiro).
func TestSQLiteEngineAreasESeekIndexado(t *testing.T) {
	e, err := NewSQLiteEngine(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, q := range []string{
		"CREATE TABLE SIX (INDICE TEXT, ORDEM TEXT, CHAVE TEXT)",
		"INSERT INTO SIX VALUES ('SB1','1','B1_FILIAL+B1_COD'), ('SB1','2','B1_FILIAL+B1_DESC')",
		"CREATE TABLE SB1 (B1_FILIAL TEXT, B1_COD TEXT, B1_DESC TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)",
		"INSERT INTO SB1 (B1_FILIAL, B1_COD, B1_DESC) VALUES ('01','B2','Zeta'), ('01','A1','Beta'), ('01','A10','Alfa')",
		"CREATE TABLE AA (A_X TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)",
		"INSERT INTO AA (A_X) VALUES ('a1'), ('a2')",
	} {
		if err := e.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	get := func(f string) string {
		x, err := e.FieldGet(f)
		if err != nil {
			t.Fatal(err)
		}
		return advplrt.ToString(x)
	}
	must := func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
	must(e.SelectArea("AA"))
	must(e.Skip(1))
	must(e.SelectArea("SB1"))
	e.SetOrder("1")
	if ok, _ := e.Seek("01A1"); !ok || get("B1_DESC") != "Beta" {
		t.Fatalf("seek 01A1 = %v %q; quer Beta", ok, get("B1_DESC"))
	}
	if ok, _ := e.Seek("01A"); !ok || get("B1_COD") != "A1" {
		t.Fatalf("seek parcial 01A = %v %q; quer A1", ok, get("B1_COD"))
	}
	e.SetOrder("2")
	if ok, _ := e.Seek("01Alfa"); !ok || get("B1_COD") != "A10" {
		t.Fatalf("seek ordem 2 = %v %q; quer A10", ok, get("B1_COD"))
	}
	if ok, _ := e.Seek("01Gama"); ok || !e.EOF() {
		t.Fatalf("seek inexistente deveria falhar e ir para EOF")
	}
	must(e.SelectArea("AA"))
	if get("A_X") != "a2" || e.RecNo() != 2 {
		t.Fatalf("voltar para AA: %q recno %d; quer a2/2", get("A_X"), e.RecNo())
	}
	must(e.SelectArea("SB1"))
	if !e.EOF() {
		t.Fatal("SB1 deveria continuar em EOF")
	}
}
