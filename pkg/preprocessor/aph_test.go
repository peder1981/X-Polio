package preprocessor

import (
	"strings"
	"testing"
)

// A transformação precisa preservar a contagem de linhas: cada linha do .aph
// vira exatamente uma linha de AdvPL (as mensagens de erro apontam a linha do
// .aph original). Só o "Return" final entra depois da última linha.
func TestAPHToAdvPLPreservaLinhas(t *testing.T) {
	src := "<%\nLocal n\n%>\n<html>\n<% For n := 1 to 3 %>\n<li><%=n%></li>\n<% Next %>\n</html>\n"
	out := APHToAdvPL(src, "Pagina")
	linhasIn := strings.Count(src, "\n")
	linhasOut := strings.Count(strings.TrimSuffix(out, "Return __cAph\n"), "\n")
	if linhasIn != linhasOut {
		t.Fatalf("linhas: entrada %d, saída %d\n%s", linhasIn, linhasOut, out)
	}
	if !strings.Contains(out, "Function H_Pagina()") {
		t.Fatalf("falta o cabeçalho H_Pagina:\n%s", out)
	}
}

func TestAPHToAdvPLAspasMistas(t *testing.T) {
	out := APHToAdvPL(`<a href="x" title='y'>`+"\n", "P")
	// nenhuma aspa pode vazar para fora de um literal: confere pelo lexer no teste do cmd;
	// aqui só garante que o texto original sobrevive nos pedaços
	for _, p := range []string{`<a href=`, `x`, ` title=`, `y`, `>`} {
		if !strings.Contains(out, p) {
			t.Errorf("pedaço %q ausente:\n%s", p, out)
		}
	}
}

func TestAPHToAdvPLDiretivaNaPrimeiraLinha(t *testing.T) {
	out := APHToAdvPL("<%\n#INCLUDE \"x.ch\"\n%>\nola\n", "P")
	linhas := strings.Split(out, "\n")
	if strings.TrimSpace(linhas[1]) != `#INCLUDE "x.ch"` {
		t.Fatalf("diretiva precisa ficar sozinha na linha 2: %q", linhas[1])
	}
	if strings.Contains(linhas[1], "Function") {
		t.Fatalf("cabeçalho colado na diretiva: %q", linhas[1])
	}
}
