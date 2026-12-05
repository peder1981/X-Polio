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

	"github.com/advpl/compiler/pkg/lexer"
)

func parseSrc(t *testing.T, src string) (*Parser, error) {
	t.Helper()
	toks, err := lexer.Tokenize(src, "t.prw")
	if err != nil {
		t.Fatal(err)
	}
	p := NewParser(toks, "t.prw", nil)
	_, err = p.Parse()
	return p, err
}

// `EndDo`/`End While`/`End Do` fecham While, nunca For. Antes o EndDo era
// engolido como statement e o For capturava o resto do corpo da função —
// miscompile silencioso (bug real observado em jogo_gorila.prw).
func TestForEndDoEhErroDeSintaxe(t *testing.T) {
	for _, fech := range []string{"EndDo", "End While", "End Do"} {
		src := "User Function A()\n\tLocal n := 0\n\tFor n := 1 To 3\n\t\tConOut(n)\n\t" + fech + "\nReturn\n"
		_, err := parseSrc(t, src)
		if err == nil {
			t.Fatalf("For fechado com %q deveria dar erro de sintaxe", fech)
		}
		if !strings.Contains(err.Error(), "While") {
			t.Fatalf("erro de %q deveria mencionar While: %v", fech, err)
		}
	}
}

// `Next`/`EndFor` fecham For, nunca While — mesmo buraco de miscompile.
func TestWhileNextEhErroDeSintaxe(t *testing.T) {
	for _, fech := range []string{"Next", "EndFor"} {
		src := "User Function A()\n\tLocal n := 0\n\tWhile n < 3\n\t\tn++\n\t" + fech + "\nReturn\n"
		_, err := parseSrc(t, src)
		if err == nil {
			t.Fatalf("While fechado com %q deveria dar erro de sintaxe", fech)
		}
		if !strings.Contains(err.Error(), "For") {
			t.Fatalf("erro de %q deveria mencionar For: %v", fech, err)
		}
	}
}

// Pares corretos continuam compilando.
func TestParesCorretosCompilam(t *testing.T) {
	casos := map[string]string{
		"For...Next":   "User Function A()\n\tFor n := 1 To 3\n\tNext\nReturn\n",
		"For...Next n": "User Function A()\n\tFor n := 1 To 3\n\tNext n\nReturn\n",
		"For...End":    "User Function A()\n\tFor n := 1 To 3\n\tEnd\nReturn\n",
		"For...EndFor": "User Function A()\n\tFor n := 1 To 3\n\tEndFor\nReturn\n",
		"For...End For": "User Function A()\n\tFor n := 1 To 3\n\tEnd For\nReturn\n",
		"While...EndDo":  "User Function A()\n\tWhile .T.\n\t\tExit\n\tEndDo\nReturn\n",
		"While...End":    "User Function A()\n\tWhile .T.\n\t\tExit\n\tEnd\nReturn\n",
		"While...End While": "User Function A()\n\tWhile .T.\n\t\tExit\n\tEnd While\nReturn\n",
		"While cond Do":    "User Function A()\n\tWhile .T. Do\n\t\tExit\n\tEndDo\nReturn\n",
	}
	for nome, src := range casos {
		if _, err := parseSrc(t, src); err != nil {
			t.Errorf("%s deveria compilar: %v", nome, err)
		}
	}
}

// `End While` dentro de While aninhado em For não pode disparar o erro de
// terminador cruzado — o End pertence ao While interno.
func TestWhileAninhadoEmForFechaComEndWhile(t *testing.T) {
	src := "User Function A()\n\tFor n := 1 To 3\n\t\tWhile .T.\n\t\t\tExit\n\t\tEnd While\n\tNext\nReturn\n"
	if _, err := parseSrc(t, src); err != nil {
		t.Fatalf("While aninhado em For deveria compilar: %v", err)
	}
}
