package db

import (
	"path/filepath"
	"testing"
	"time"
)

// I7: duas transações não recebem o mesmo R_E_C_N_O_ — a segunda espera a
// primeira terminar (lock da tabela no processo até o commit/rollback).
func TestNextRecnoConcorrente(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.db")
	e1, err := NewSQLiteEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer e1.Close()
	e2, err := NewSQLiteEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	defer e2.Close()
	if err := e1.Exec("CREATE TABLE RT (X TEXT, R_E_C_N_O_ INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	if err := e1.BeginTx(); err != nil {
		t.Fatal(err)
	}
	n1, err := e1.NextRecno("RT")
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan int64, 1)
	go func() {
		if err := e2.BeginTx(); err != nil {
			t.Error(err)
		}
		n, err := e2.NextRecno("RT")
		if err != nil {
			t.Error(err)
		}
		got <- n
	}()
	select {
	case n := <-got:
		t.Fatalf("segunda transação recebeu %d sem esperar a primeira (%d)", n, n1)
	case <-time.After(150 * time.Millisecond):
	}
	if err := e1.Exec("INSERT INTO RT VALUES ('a', ?)", n1); err != nil {
		t.Fatal(err)
	}
	if err := e1.CommitTx(); err != nil {
		t.Fatal(err)
	}
	select {
	case n := <-got:
		if n != n1+1 {
			t.Fatalf("segunda transação recebeu %d, quer %d", n, n1+1)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("segunda transação não andou depois do commit")
	}
	if err := e2.RollbackTx(); err != nil {
		t.Fatal(err)
	}
}

// I9: leitura que falha dentro da tx (modo Postgres) volta ao savepoint e
// não perde o que a tx já gravou.
func TestTxGuardedLeituraQueFalha(t *testing.T) {
	e, err := NewSQLiteEngine(filepath.Join(t.TempDir(), "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err := e.Exec("CREATE TABLE GT (X TEXT)"); err != nil {
		t.Fatal(err)
	}
	if err := e.BeginTx(); err != nil {
		t.Fatal(err)
	}
	if err := e.Exec("INSERT INTO GT VALUES ('antes')"); err != nil {
		t.Fatal(err)
	}
	err = e.tx.guarded(e.db, true, func(r sqlRunner) error {
		_, err := r.Query("SELECT CHAVE FROM SIX_NAO_EXISTE")
		return err
	})
	if err == nil {
		t.Fatal("a leitura devia falhar")
	}
	if err := e.Exec("INSERT INTO GT VALUES ('depois')"); err != nil {
		t.Fatalf("tx inutilizada depois da leitura: %v", err)
	}
	if err := e.CommitTx(); err != nil {
		t.Fatal(err)
	}
	if r, _ := e.QueryRows("SELECT COUNT(*) AS N FROM GT"); r[0]["N"] != "2" {
		t.Fatalf("gravações da tx: %v", r)
	}
}
