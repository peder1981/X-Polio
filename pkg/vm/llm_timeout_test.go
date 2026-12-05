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

import (
	"testing"
)

func TestLlmTimeoutSeconds(t *testing.T) {
	t.Setenv("ADVPP_LLM_TIMEOUT_SECS", "")
	if got := llmTimeoutSeconds(); got != 30*60 {
		t.Fatalf("default moderno deveria ser 1800s, veio %d", got)
	}
	t.Setenv("ADVPP_LLM_TIMEOUT_SECS", "3600")
	if got := llmTimeoutSeconds(); got != 3600 {
		t.Fatalf("env 3600 deveria valer 3600, veio %d", got)
	}
	t.Setenv("ADVPP_LLM_TIMEOUT_SECS", "0")
	if got := llmTimeoutSeconds(); got != 0 {
		t.Fatalf("env 0 deveria desligar o teto, veio %d", got)
	}
	t.Setenv("ADVPP_LLM_TIMEOUT_SECS", "lixo")
	if got := llmTimeoutSeconds(); got != 30*60 {
		t.Fatalf("env inválido deveria cair no default, veio %d", got)
	}
	t.Setenv("ADVPP_LLM_TIMEOUT_SECS", "-5")
	if got := llmTimeoutSeconds(); got != 30*60 {
		t.Fatalf("env negativo deveria cair no default, veio %d", got)
	}
}
