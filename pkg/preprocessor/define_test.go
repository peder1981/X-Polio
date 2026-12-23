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
	"strings"
	"testing"
)

// -D da linha de comando: Define antes de Process vale para #ifdef e para a
// troca do nome no corpo. GetDefines devolve cópia, então gravar nele não vale.
func TestDefineDaLinhaDeComando(t *testing.T) {
	src := "#ifdef DEBUG\nx := 1\n#else\nx := 2\n#endif\ny := NIVEL\n"
	p := NewPreprocessor(nil)
	p.Define("DEBUG", "1")
	p.Define("NIVEL", "7")
	out, err := p.Process(src, "t.prw")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "x := 1") || strings.Contains(out, "x := 2") {
		t.Errorf("ramo errado: %q", out)
	}
	if !strings.Contains(out, "y := 7") {
		t.Errorf("valor do define não aplicado: %q", out)
	}
}
