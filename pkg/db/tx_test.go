package db

import (
	"path/filepath"
	"testing"
)

// Transação no SQLiteEngine: rollback descarta, commit persiste, e dentro
// da tx as leituras (QueryRows e área de trabalho) enxergam o que foi escrito.
func TestSQLiteEngineTransacao(t *testing.T) {
	e, err := NewSQLiteEngine(filepath.Join(t.TempDir(), "tx.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err := e.Exec("CREATE TABLE T (A TEXT, R_E_C_N_O_ INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	conta := func() string {
		r, err := e.QueryRows("SELECT COUNT(*) AS N FROM T")
		if err != nil {
			t.Fatal(err)
		}
		return r[0]["N"]
	}
	if err := e.BeginTx(); err != nil {
		t.Fatal(err)
	}
	if err := e.BeginTx(); err == nil {
		t.Fatal("BeginTx aninhado deveria falhar")
	}
	if err := e.Exec("INSERT INTO T (A) VALUES (?)", "x"); err != nil {
		t.Fatal(err)
	}
	if got := conta(); got != "1" {
		t.Fatalf("dentro da tx: %s", got)
	}
	if err := e.SelectArea("T"); err != nil {
		t.Fatalf("SelectArea dentro da tx: %v", err)
	}
	if err := e.RollbackTx(); err != nil {
		t.Fatal(err)
	}
	if got := conta(); got != "0" {
		t.Fatalf("após rollback: %s", got)
	}
	if err := e.BeginTx(); err != nil {
		t.Fatal(err)
	}
	if err := e.Exec("INSERT INTO T (A) VALUES (?)", "y"); err != nil {
		t.Fatal(err)
	}
	if err := e.CommitTx(); err != nil {
		t.Fatal(err)
	}
	if got := conta(); got != "1" {
		t.Fatalf("após commit: %s", got)
	}
	if err := e.CommitTx(); err == nil {
		t.Fatal("CommitTx sem tx deveria falhar")
	}
	if err := e.Exec("INSERT INTO T (A, R_E_C_N_O_) VALUES ('z', 41)"); err != nil {
		t.Fatal(err)
	}
	if n, err := e.NextRecno("T"); err != nil || n != 42 {
		t.Fatalf("NextRecno = %d, %v; quer 42", n, err)
	}
}
