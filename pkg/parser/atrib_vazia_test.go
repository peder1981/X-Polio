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
	"strings"
	"testing"
)

// := sem expressão até o fim da linha: o Protheus recusa (C2003 Syntax Error).
func TestAtribuicaoSemExpressao(t *testing.T) {
	for _, src := range []string{
		"User Function T()\nLocal nX :=\nReturn\n",
		"User Function T()\nLocal nX\nnX :=\nReturn\n",
		"User Function T()\nLocal nX :=",
	} {
		if _, err := parseSrc(t, src); err == nil || !strings.Contains(err.Error(), "C2003") {
			t.Errorf("esperava erro C2003 para %q, veio %v", src, err)
		}
	}
	// valor na linha de baixo sem `;`: o Protheus recusa, mas há programa
	// X-Polio rodando assim; fica aceito, com aviso C2003
	p, err := parseSrc(t, "User Function T()\nLocal aX :=\n{1, 2}\nReturn aX\n")
	if err != nil {
		t.Fatalf("valor na linha seguinte não pode falhar: %v", err)
	}
	if av := p.Avisos(); len(av) != 1 || !strings.Contains(av[0].Message, "C2003") || av[0].Line != 3 {
		t.Fatalf("esperava 1 aviso C2003 na linha 3, veio %+v", av)
	}
	if _, err := parseSrc(t, "User Function T()\nLocal nX := ;\n  5\nReturn\n"); err != nil {
		t.Errorf("continuação com ; não pode falhar: %v", err)
	}
}
