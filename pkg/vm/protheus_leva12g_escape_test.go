package vm

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/db"
)

// engineBarra é um SQLite que se declara como servidor onde a barra
// invertida escapa (MySQL sem NO_BACKSLASH_ESCAPES).
type engineBarra struct {
	*db.SQLiteEngine
	barra bool
}

func (e engineBarra) BackslashEscapes() bool { return e.barra }

func rodaComEngineBarra(t *testing.T, barra bool, src string) string {
	t.Helper()
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	v := NewVM(compilarPrg(t, src), false)
	v.SetDBEngine(engineBarra{eng, barra})
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out.String())
	}
	return strings.TrimSpace(out.String())
}

// Servidor em que "\" escapa: o valor "x\' OR 1=1 --" virava
// 'x\” OR 1=1 --' e a barra anulava a aspa dobrada (injeção). Com a barra
// também dobrada o literal fica 'x\\” OR 1=1 --' e o MySQL lê tudo como texto.
const progEscapeBarra = `
User Function T()
    Local oS := FWExecStatement():New("SELECT A FROM T WHERE X = ? AND Y IN (?)")
    oS:SetString(1, "x\' OR 1=1 --")
    oS:SetIn(2, {"a\", "b'c"})
    ConOut(oS:GetFixQuery())
    ConOut(ValToSQL("p\q'r"))
    ConOut(FormatIn("a\b/c", "/"))
    ConOut(__SqlExp("m\'n"))
Return
`

func TestEscapeBarraInvertidaServidorMySQL(t *testing.T) {
	got := rodaComEngineBarra(t, true, progEscapeBarra)
	want := []string{
		`SELECT A FROM T WHERE X = 'x\\'' OR 1=1 --' AND Y IN ('a\\','b''c')`,
		`'p\\q''r'`,
		`('a\\b','c')`,
		`'m\\''n'`,
	}
	if got != strings.Join(want, "\n") {
		t.Fatalf("com barra escapando:\n%s\nquer:\n%s", got, strings.Join(want, "\n"))
	}
}

// Sem escape por barra (SQLite, Postgres, MSSQL, Oracle, MySQL com
// NO_BACKSLASH_ESCAPES) a barra é caractere comum e não pode ser dobrada.
func TestEscapeBarraInvertidaServidorSemEscape(t *testing.T) {
	got := rodaComEngineBarra(t, false, progEscapeBarra)
	want := []string{
		`SELECT A FROM T WHERE X = 'x\'' OR 1=1 --' AND Y IN ('a\','b''c')`,
		`'p\q''r'`,
		`('a\b','c')`,
		`'m\''n'`,
	}
	if got != strings.Join(want, "\n") {
		t.Fatalf("sem escape por barra:\n%s\nquer:\n%s", got, strings.Join(want, "\n"))
	}
}
