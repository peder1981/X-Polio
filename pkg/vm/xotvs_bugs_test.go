// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vm

// Regressões dos bugs achados ao construir a XOTVS (blockchain de estudo).

import (
	"bytes"
	"path/filepath"
	"strings"

	"github.com/advpl/compiler/pkg/db"
	advplrt "github.com/advpl/compiler/pkg/runtime"
	"testing"
	"time"
)

func saidaOk(t *testing.T, src string) string {
	t.Helper()
	_, out, err := rodaPrg(t, src)
	if err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out)
	}
	return strings.TrimSpace(out)
}

// Local sem inicializador não pode vazar para a Local homônima do chamador.
func TestLocalSemInitNaoVazaParaChamador(t *testing.T) {
	out := saidaOk(t, `
User Function E()
    Local a2
    a2 := "pai"
    F()
    ConOut(a2)
Return
Static Function F()
    Local a2
    a2 := "filho"
Return
`)
	if out != "pai" {
		t.Fatalf("Local do chamador alterada: %q", out)
	}
}

// AClone copia em profundidade (subarrays independentes).
func TestACloneProfundo(t *testing.T) {
	out := saidaOk(t, `
User Function E()
    Local a := {{"orig"}}
    Local b := AClone(a)
    b[1][1] := "mudou"
    ConOut(a[1][1])
Return
`)
	if out != "orig" {
		t.Fatalf("AClone raso: original virou %q", out)
	}
}

// JsonObject:ToJson serializa arrays, objetos aninhados e inteiros grandes.
func TestToJsonArraysObjetosNumeros(t *testing.T) {
	out := saidaOk(t, `
User Function E()
    Local o := JsonObject():New()
    Local f := JsonObject():New()
    f["x"] := 1
    o["a"] := {"p", "q"}
    o["f"] := f
    o["n"] := 5000000000
    o["s"] := 'a<b&"c"'
    ConOut(o:ToJson())
Return
`)
	want := `{"a":["p","q"],"f":{"x":1},"n":5000000000,"s":"a<b&\"c\""}`
	if out != want {
		t.Fatalf("ToJson:\n got %s\nwant %s", out, want)
	}
}

// GlbValue é compartilhado entre o processo e os jobs do StartJob.
func TestGlbValueCompartilhadoComJob(t *testing.T) {
	out := saidaOk(t, `
User Function E()
    PutGlbValue("k", "v")
    StartJob("U_J", "", .T.)
    ConOut(GetGlbValue("r"))
Return
User Function J()
    PutGlbValue("r", GetGlbValue("k") + "!")
Return
`)
	if out != "v!" {
		t.Fatalf("GlbValue nao compartilhado: %q", out)
	}
}

// Erro na função principal não fica preso esperando job em background.
func TestErroNaMainNaoEsperaJob(t *testing.T) {
	bc := compilarPrg(t, `
User Function E()
    StartJob("U_L", "", .F.)
    UserException("falhou")
Return
User Function L()
    Local n := 0
    For n := 1 To 200
        Sleep(50)
    Next
Return
`)
	v := NewVM(bc, false)
	errc := make(chan error, 1)
	go func() { _, err := v.Run(); errc <- err }()
	select {
	case err := <-errc:
		if err == nil || !strings.Contains(err.Error(), "falhou") {
			t.Fatalf("esperava o erro da main, veio %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run ficou esperando o job depois do erro da main")
	}
}

// DbUseArea que não consegue abrir a tabela dá erro (como no xBase) em vez
// de seguir calado com a área "aberta" — laços While !Eof() não terminavam.
func TestDbUseAreaInexistenteDaErro(t *testing.T) {
	_, natives, eng := newDBGenVM(t, "inexistente.db")
	defer eng.Close()
	_, err := natives["DBUSEAREA"]([]advplrt.Value{
		advplrt.True, advplrt.NewString("TOPCONN"), advplrt.NewString("NAO_EXISTE"),
		advplrt.NewString("QRY"), advplrt.False, advplrt.True,
	})
	if err == nil {
		t.Fatal("DbUseArea de tabela inexistente deveria dar erro")
	}
}

// rodaComBanco executa o fonte com um SQLite local (como `--db-path`).
func rodaComBanco(t *testing.T, src string) string {
	t.Helper()
	eng, err := db.NewSQLiteEngine(filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	v := NewVM(compilarPrg(t, src), false)
	v.SetDBEngine(eng)
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatalf("erro: %v (saida %q)", err, out.String())
	}
	return strings.TrimSpace(out.String())
}

// TCGenQry no banco local abre área de trabalho via DbUseArea (idioma
// xBase padrão), com alias de GetNextAlias; DbCloseArea apaga a tabela de
// trabalho. O uso como array continua valendo.
func TestTCGenQryAreaDeTrabalhoNoBancoLocal(t *testing.T) {
	out := rodaComBanco(t, `
User Function Q()
    Local cA := GetNextAlias()
    Local cS := ""
    TCSqlExec("CREATE TABLE t (a TEXT, b INTEGER)")
    TCSqlExec("INSERT INTO t VALUES ('x', 1), ('y', 2), ('z', 0)")
    DbUseArea(.T., "TOPCONN", TCGenQry(, , "SELECT a, b FROM t WHERE b > 0 ORDER BY b"), cA, .F., .T.)
    While !(cA)->(Eof())
        cS += (cA)->A + cValToChar((cA)->B)
        (cA)->(DbSkip())
    EndDo
    (cA)->(DbCloseArea())
    ConOut(cS)
    ConOut(cValToChar(Len(TCSqlQuery("SELECT name FROM sqlite_master WHERE name LIKE 'XPQ%'"))))
    ConOut(cValToChar(Len(TCGenQry(, , "SELECT a FROM t"))))
    ConOut(cValToChar(GetNextAlias() != GetNextAlias()))
Return
`)
	if out != "x1y2\n0\n3\n.T." {
		t.Fatalf("saida inesperada:\n%s", out)
	}
}

// `advplc run arq.prw -- a b`: os argumentos viram parâmetros (texto) da
// função de entrada; os que faltam chegam Nil.
func TestArgumentosDaFuncaoDeEntrada(t *testing.T) {
	v := NewVM(compilarPrg(t, `
User Function M(cA, cB, cC)
    ConOut(cA + cB + ValType(cC))
Return
`), false)
	if err := v.SetEntryArgs([]string{"x", "y"}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	v.SetOutputWriter(&out)
	if _, err := v.Run(); err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out.String()); got != "xyU" {
		t.Fatalf("argumentos: %q", got)
	}
}
