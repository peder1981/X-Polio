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

package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// TestParserGapsFixture builda o advplc e roda `check` sobre
// tests/parser_gaps_v1201.prw, que isola os padrões de linguagem achados
// numa varredura de corpus real (811R4 + Protheus 12.1.2510) depois do
// v1.20.0: NamedParam usado fora de lista de argumentos (ex.: ramo de
// IIF), ACTIVATE ... AT, RELEASE OBJECTS (plural), LISTBOX FIELDS ALIAS,
// DEFINE SECTION ... TABLE (singular), METER ... BARCOLOR e
// Default alias->campo. Ver CHANGELOG.md seção [Não lançado] para a causa
// raiz de cada um.
func TestParserGapsFixture(t *testing.T) {
	if testing.Short() {
		t.Skip("builda o binário; pulado com -short")
	}

	repoRoot, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("filepath.Abs: %v", err)
	}
	binName := "advplc"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	binPath := filepath.Join(t.TempDir(), binName)
	build := exec.Command("go", "build", "-o", binPath, "./cmd/advplc")
	build.Dir = repoRoot
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	cmd := exec.Command(binPath, "check", "tests/parser_gaps_v1201.prw")
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("advplc check tests/parser_gaps_v1201.prw falhou: %v\n%s", err, out)
	}
}
