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

// Troca implícita reaproveita o buffer da área (sem reler a tabela); SQL
// direto invalida; gravação pendente sobrevive até a um DbSelectArea.
func TestAreaBufferPorAlias(t *testing.T) {
	e, err := NewSQLiteEngine(filepath.Join(t.TempDir(), "b.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, q := range []string{
		"CREATE TABLE AA (A_X TEXT, R_E_C_N_O_ INTEGER PRIMARY KEY)",
		"CREATE TABLE BB (B_X TEXT, R_E_C_N_O_ INTEGER PRIMARY KEY)",
		"INSERT INTO AA VALUES ('a', 1)", "INSERT INTO BB VALUES ('b', 1)",
	} {
		if err := e.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(e.SelectArea("BB"))
	must(e.SelectArea("AA"))
	// outra conexão muda BB: o buffer (troca implícita) não relê
	if _, err := e.db.Exec("UPDATE BB SET B_X = 'x'"); err != nil {
		t.Fatal(err)
	}
	must(e.SelectAreaCached("BB"))
	if v, _ := e.FieldGet("B_X"); advplrt.ToString(v) != "b" {
		t.Fatalf("troca implícita releu a tabela: %v", v)
	}
	must(e.SelectAreaCached("AA"))
	must(e.Exec("UPDATE AA SET A_X = 'a'")) // SQL direto nesta conexão
	must(e.SelectAreaCached("BB"))
	if v, _ := e.FieldGet("B_X"); advplrt.ToString(v) != "x" {
		t.Fatalf("buffer não invalidado pelo Exec: %v", v)
	}
	// pendente: RecLock + FieldPut sobrevive a DbSelectArea explícito
	must(e.RecLock())
	must(e.FieldPut("B_X", advplrt.NewString("p")))
	must(e.SelectArea("AA"))
	must(e.Exec("UPDATE AA SET A_X = 'a'"))
	must(e.SelectArea("BB"))
	if v, _ := e.FieldGet("B_X"); advplrt.ToString(v) != "p" {
		t.Fatalf("gravação pendente perdida: %v", v)
	}
	must(e.MsUnlock())
	if r, _ := e.QueryRows("SELECT B_X FROM BB"); len(r) != 1 || r[0]["B_X"] != "p" {
		t.Fatalf("MsUnlock não gravou: %v", r)
	}
}
