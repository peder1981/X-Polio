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

package parser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/lexer"
)

// Terminador de bloco órfão (EndIf/Next/End/EndDo sem bloco aberto)
// continua compilando, como no Protheus, mas vira aviso com a posição.
func TestTerminadorOrfaoViraAviso(t *testing.T) {
	src := "User Function A()\n\tConOut(\"a\")\n\tEndIf\n\tNext\nReturn\n"
	toks, err := lexer.Tokenize(src, "t.prw")
	if err != nil {
		t.Fatal(err)
	}
	p := NewParser(toks, "t.prw", nil)
	if _, err := p.Parse(); err != nil {
		t.Fatalf("órfão deveria compilar (compatível com o Protheus): %v", err)
	}
	av := p.Avisos()
	if len(av) != 2 {
		t.Fatalf("esperava 2 avisos, veio %d: %+v", len(av), av)
	}
	if av[0].Line != 3 || av[0].Col != 2 || av[0].Message != "EndIf sem bloco aberto (ignorado)" {
		t.Errorf("aviso 1 errado: %+v", av[0])
	}
	if av[1].Line != 4 || av[1].Message != "Next sem bloco aberto (ignorado)" {
		t.Errorf("aviso 2 errado: %+v", av[1])
	}
}

func TestBlocoFechadoNaoGeraAviso(t *testing.T) {
	src := "User Function A()\n\tLocal n := 1\n\tIf n == 1\n\t\tConOut(\"a\")\n\tEndIf\n\tFor n := 1 To 2\n\tNext\nReturn\n"
	toks, _ := lexer.Tokenize(src, "t.prw")
	p := NewParser(toks, "t.prw", nil)
	if _, err := p.Parse(); err != nil {
		t.Fatal(err)
	}
	if len(p.Avisos()) != 0 {
		t.Errorf("sem órfãos, sem avisos: %+v", p.Avisos())
	}
}

// ^ no mesmo nível de * e /, da esquerda para a direita (medido no Protheus):
// onde isso muda o valor em relação à conta da matemática (e ao X-Polio até a
// 6.5.0), o check avisa. Com parênteses, ou com ^ antes do * /, não avisa.
func TestAvisoPotenciaSemParenteses(t *testing.T) {
	src := "User Function A()\n" +
		"\tLocal n := 0\n" +
		"\tn := 5000 / 2 ^ n\n" + // 3: avisa
		"\tn := 2 * 3 ** 2\n" + // 4: avisa
		"\tn := 2 ^ 3 ^ 2\n" + // 5: avisa
		"\tn := -2 ^ 2\n" + // 6: avisa
		"\tn := 16 / (2 ^ n)\n" + // 7: não avisa
		"\tn := 2 ^ 3 * 2 + 10 % 3\n" + // 8: não avisa
		"\tn := 2 * -3 ^ 2\n" + // 9: avisa
		"Return n\n"
	toks, _ := lexer.Tokenize(src, "t.prw")
	p := NewParser(toks, "t.prw", nil)
	if _, err := p.Parse(); err != nil {
		t.Fatal(err)
	}
	var linhas []int
	for _, a := range p.Avisos() {
		if !strings.Contains(a.Message, "parênteses") {
			t.Errorf("mensagem sem a sugestão de parênteses: %q", a.Message)
		}
		linhas = append(linhas, a.Line)
	}
	if fmt.Sprint(linhas) != "[3 4 5 6 9]" {
		t.Errorf("avisos nas linhas %v, esperava [3 4 5 6 9]: %+v", linhas, p.Avisos())
	}
}
