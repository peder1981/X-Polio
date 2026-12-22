package vm

import (
	"bytes"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/advpl/compiler/pkg/db"
)

// engContaQ conta as consultas que passam pelo motor SQL.
type engContaQ struct {
	*db.SQLiteEngine
	n *atomic.Int64
}

func (e engContaQ) QueryRows(q string, a ...any) ([]map[string]string, error) {
	e.n.Add(1)
	return e.SQLiteEngine.QueryRows(q, a...)
}

func rodaContando(t *testing.T, src string) (string, int64) {
	t.Helper()
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	var n atomic.Int64
	v := NewVM(compilarPrg(t, src), false)
	v.SetDBEngine(engContaQ{eng, &n})
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out.String())
	}
	return strings.TrimSpace(out.String()), n.Load()
}

// xFilial em laço não vai ao banco a cada chamada: os modos do SX2 e o
// leiaute do SM0 ficam em cache na VM.
func TestL6stXFilialCache(t *testing.T) {
	out, n := rodaContando(t, `
User Function T()
    Local i := 0
    Local c := ""
    Private cFilAnt := "01"
    Private cEmpAnt := "99"
`+l6stDic+`
    For i := 1 To 300
        c := xFilial("A11")
    Next
    ConOut(c)
Return
`)
	if out != "01" {
		t.Fatalf("saida %q", out)
	}
	if n > 20 {
		t.Fatalf("%d consultas para 300 xFilial (quer <= 20)", n)
	}
}

// O cache vale até mudar a empresa/filial ou o SX2/SM0 ser escrito.
func TestL6stXFilialCacheInvalida(t *testing.T) {
	out, _ := rodaContando(t, `
User Function T()
    Private cFilAnt := "01"
    Private cEmpAnt := "99"
`+l6stDic+`
    ConOut("[" + xFilial("A11") + "][" + xFilial("ZB1") + "]")
    TCSqlExec("UPDATE SX2 SET X2_MODO = 'C', X2_MODOEMP = 'C', X2_MODOUN = 'C' WHERE X2_CHAVE = 'A11'")
    ConOut("[" + xFilial("A11") + "]")
    TCSqlExec("UPDATE SX2 SET X2_MODO = 'E', X2_MODOEMP = 'E', X2_MODOUN = 'E' WHERE X2_CHAVE = 'A11'")
    cFilAnt := "02"
    ConOut("[" + xFilial("A11") + "]")
    TCSqlExec("UPDATE SM0 SET M0_LEIAUTE = 'FFFF'")
    ConOut("[" + cValToChar(FWSizeFilial()) + "]")
Return
`)
	want := "[01][01]\n[  ]\n[02]\n[2]"
	if out != want {
		t.Fatalf("saida:\n%s\nquer:\n%s", out, want)
	}
}
