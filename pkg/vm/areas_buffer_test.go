package vm

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
)

// Duas tabelas: AAA (A_COD, A_QTD, A_TOT) e BBB (B_COD, B_PRV).
func rodaAreas(t *testing.T, src string) (string, *db.SQLiteEngine) {
	t.Helper()
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "a.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { eng.Close() })
	for _, q := range []string{
		"CREATE TABLE AAA (A_COD VARCHAR(2), A_QTD NUMERIC, A_TOT NUMERIC, D_E_L_E_T_ VARCHAR(1) DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)",
		"CREATE TABLE BBB (B_COD VARCHAR(2), B_PRV NUMERIC, D_E_L_E_T_ VARCHAR(1) DEFAULT ' ', R_E_C_N_O_ INTEGER PRIMARY KEY)",
		"INSERT INTO AAA VALUES ('1', 0, 0, ' ', 1)",
		"INSERT INTO BBB VALUES ('1', 7, ' ', 1)",
	} {
		if err := eng.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	v := NewVM(compilarPrg(t, src), false)
	v.SetDBEngine(eng)
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out.String())
	}
	return strings.TrimSpace(out.String()), eng
}

func sqlUm(t *testing.T, eng *db.SQLiteEngine, q string) string {
	t.Helper()
	r, err := eng.QueryRows(q)
	if err != nil || len(r) != 1 {
		t.Fatalf("%s: %v %v", q, r, err)
	}
	for _, x := range r[0] {
		return x
	}
	return ""
}

// P7: ler campo de outra área entre o RecLock e o MsUnlock não pode perder a
// gravação pendente da área corrente.
func TestAreaLeituraNaoPerdeGravacaoPendente(t *testing.T) {
	_, eng := rodaAreas(t, `
User Function T()
    DbSelectArea("AAA")
    DbGoTop()
    RecLock("AAA", .F.)
    AAA->A_QTD := 3
    AAA->A_TOT := BBB->B_PRV
    MsUnlock()
Return`)
	if got := sqlUm(t, eng, "SELECT A_QTD || '/' || A_TOT AS X FROM AAA"); got != "3/7" {
		t.Fatalf("AAA gravou %q, quer 3/7", got)
	}
}

// P9 e P8: RecLock e gravação em área que não é a corrente.
func TestAreaRecLockEmOutroAlias(t *testing.T) {
	out, eng := rodaAreas(t, `
User Function T()
    DbSelectArea("AAA")
    DbGoTop()
    BBB->(DbGoTop())
    RecLock("BBB", .F.)
    BBB->B_PRV := 8
    BBB->(MsUnlock())
    ConOut(Alias() + "passou")
Return`)
	if out != "AAApassou" {
		t.Fatalf("saida %q", out)
	}
	if got := sqlUm(t, eng, "SELECT B_PRV AS X FROM BBB"); got != "8" {
		t.Fatalf("BBB gravou %q, quer 8", got)
	}
}

// RecLock(cAlias, .T.) inclui registro no alias (e não muda a área corrente).
func TestAreaRecLockInclusao(t *testing.T) {
	out, eng := rodaAreas(t, `
User Function T()
    DbSelectArea("AAA")
    RecLock("BBB", .T.)
    BBB->B_COD := "2"
    BBB->B_PRV := 9
    BBB->(MsUnlock())
    ConOut(Alias())
Return`)
	if out != "AAA" {
		t.Fatalf("área corrente %q", out)
	}
	if got := sqlUm(t, eng, "SELECT COUNT(*) || '/' || SUM(B_PRV) AS X FROM BBB"); got != "2/16" {
		t.Fatalf("BBB %q, quer 2/16", got)
	}
}
