package db

import (
	"path/filepath"
	"testing"
)

// SimpleLock não espera: com a tabela travada por outra área, TryRecLock
// devolve false na hora (o RecLock bloquearia).
func TestTryRecLockNaoEspera(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.db")
	a, err := NewSQLiteEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Exec("CREATE TABLE ZTL (COD TEXT, D_E_L_E_T_ TEXT DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)"); err != nil {
		t.Fatal(err)
	}
	if err := a.Exec("INSERT INTO ZTL (COD) VALUES ('1')"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Close() }) // Windows não apaga arquivo aberto
	b, err := NewSQLiteEngine(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { b.Close() })
	for _, e := range []*SQLiteEngine{a, b} {
		if err := e.SelectArea("ZTL"); err != nil {
			t.Fatal(err)
		}
		if err := e.GoTop(); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.RecLock(); err != nil {
		t.Fatal(err)
	}
	defer a.MsUnlock()
	if ok, err := b.TryRecLock(); ok || err != nil {
		t.Fatalf("TryRecLock = %v, %v (esperado false)", ok, err)
	}
	if ok, _ := a.TryRecLock(); !ok {
		t.Fatal("a área que tem a trava deveria seguir com ela")
	}
}
