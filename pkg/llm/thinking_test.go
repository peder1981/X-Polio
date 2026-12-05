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

package llm

import (
	"testing"
)

func TestCloseThinkingPrefill(t *testing.T) {
	if got := CloseThinkingPrefill("Responda:<think>"); got != "Responda:<think></think>" {
		t.Fatalf("deveria fechar o bloco: %q", got)
	}
	if got := CloseThinkingPrefill("Responda direto."); got != "Responda direto." {
		t.Fatalf("sem bloco aberto, no-op: %q", got)
	}
	if got := CloseThinkingPrefill(""); got != "" {
		t.Fatalf("vazio, no-op: %q", got)
	}
}

func TestStripThinking(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Paris.", "Paris."},
		{"", ""},
		{"<think>hmm, França...</think>Paris.", "Paris."},
		{"A:<think>x</think>B<think>y</think>C", "A:BC"},
		{"Resposta<think>vazou sem fechar", "Resposta"},
		{"<think>só pensamento</think>", ""},
		{"  <think>t</think>  Com espaços.  ", "Com espaços."},
	}
	for _, c := range cases {
		if got := StripThinking(c.in); got != c.want {
			t.Errorf("StripThinking(%q) = %q, queria %q", c.in, got, c.want)
		}
	}
}
