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

package preprocessor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func escreve(t *testing.T, path, txt string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(txt), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Include aninhado relativo resolve ao lado do arquivo que inclui, e o mesmo
// arquivo incluído por duas grafias entra uma vez só.
func TestIncludeAninhadoRelativo(t *testing.T) {
	d := t.TempDir()
	escreve(t, filepath.Join(d, "src", "base.prw"), "Static Function Base()\nReturn 1\n")
	escreve(t, filepath.Join(d, "src", "meio.prw"), "#include \"base.prw\"\nStatic Function Meio()\nReturn 2\n")
	raiz := filepath.Join(d, "tests", "t.prw")
	escreve(t, raiz, "#include \"../src/base.prw\"\n#include \"../src/meio.prw\"\nUser Function T()\nReturn\n")

	p := NewPreprocessor(nil)
	out, err := p.Process(string(mustRead(t, raiz)), raiz)
	if err != nil {
		t.Fatalf("erro: %v", err)
	}
	if !strings.Contains(out, "Function Meio") {
		t.Errorf("meio.prw nao entrou:\n%s", out)
	}
	if n := strings.Count(out, "Function Base"); n != 1 {
		t.Errorf("base.prw entrou %d vezes (esperado 1):\n%s", n, out)
	}
}

// Fonte incluído inexistente vira aviso com arquivo e linha (não erro, para
// não quebrar programa existente com include morto); .ch ausente segue sem aviso.
func TestIncludeFonteInexistente(t *testing.T) {
	d := t.TempDir()
	raiz := filepath.Join(d, "t.prw")
	escreve(t, raiz, "#include \"totvs.ch\"\n#include \"nao_existe.prw\"\nUser Function T()\nReturn\n")
	p := NewPreprocessor(nil)
	if _, err := p.Process(string(mustRead(t, raiz)), raiz); err != nil {
		t.Fatalf("nao devia falhar: %v", err)
	}
	av := p.Avisos()
	if len(av) != 1 || av[0].Linha != 2 || !strings.Contains(av[0].Mensagem, "nao_existe.prw") {
		t.Fatalf("esperava 1 aviso na linha 2 sobre nao_existe.prw, veio: %+v", av)
	}
}

func mustRead(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Header que não é dos padrões embutidos e não existe: aviso, porque o
// compilador do Protheus recusa (Error C2090 File not found).
func TestIncludeHeaderInexistente(t *testing.T) {
	d := t.TempDir()
	raiz := filepath.Join(d, "t.prw")
	escreve(t, raiz, "#include \"TOTVS.CH\"\n#include \"tlpp-core.th\"\n#include \"xpdpl.ch\"\nUser Function T()\nReturn\n")
	p := NewPreprocessor(nil)
	if _, err := p.Process(string(mustRead(t, raiz)), raiz); err != nil {
		t.Fatalf("nao devia falhar: %v", err)
	}
	av := p.Avisos()
	if len(av) != 1 || av[0].Linha != 3 || !strings.Contains(av[0].Mensagem, "xpdpl.ch") || !strings.Contains(av[0].Mensagem, "C2090") {
		t.Fatalf("esperava 1 aviso C2090 na linha 3 sobre xpdpl.ch, veio: %+v", av)
	}
}
