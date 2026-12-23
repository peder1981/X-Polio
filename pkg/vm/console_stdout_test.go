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
	"bytes"
	"strings"
	"testing"
)

// No modo debug o stdout é o transporte DAP: SetConsoleStdout tira o ConOut
// de lá (antes ele ia para o stdout guardado no init e quebrava as mensagens).
func TestSetConsoleStdoutDesviaConOut(t *testing.T) {
	var buf bytes.Buffer
	antes := SetConsoleStdout(&buf)
	defer SetConsoleStdout(antes)
	v := NewVM(compilarPrg(t, "User Function T()\nConOut(\"====\")\nConOutRaw(\"cru\")\nReturn\n"), false)
	if _, err := v.RunFunction("U_T", nil); err != nil {
		t.Fatal(err)
	}
	if got := buf.String(); !strings.Contains(got, "====") || !strings.Contains(got, "cru") {
		t.Fatalf("saída não desviada: %q", got)
	}
}
