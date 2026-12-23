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

package compiler

import (
	"os/exec"
	"strings"
	"testing"
)

// advplc build gera app Fyne (CGO): sem compilador C, falha cedo e explica.
func TestChecaCompiladorC(t *testing.T) {
	if err := checaCompiladorC([]string{"CC=/nao/existe/gcc"}); err == nil || !strings.Contains(err.Error(), "compilador C") {
		t.Fatalf("esperava erro de compilador C ausente, veio %v", err)
	}
	if err := checaCompiladorC([]string{"CGO_ENABLED=0"}); err == nil || !strings.Contains(err.Error(), "CGO_ENABLED") {
		t.Fatalf("esperava erro de CGO desligado, veio %v", err)
	}
	sh, err := exec.LookPath("go")
	if err != nil {
		t.Skip("sem go no PATH")
	}
	if err := checaCompiladorC([]string{"CC=" + sh}); err != nil {
		t.Fatalf("compilador presente não devia falhar: %v", err)
	}
}
