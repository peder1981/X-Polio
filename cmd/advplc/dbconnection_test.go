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
	"strings"
	"testing"
)

// TestDbConnectionFixture roda tests/dbconnection_test.prw pelo binário
// advplc real — prova que a classe DbConnection é alcançável a partir de
// fonte AdvPL compilada de verdade (achado #1 da revisão final da branch
// multidb: "DBCONNECTION" faltava em builtinClasses, então
// DbConnection():New(...) compilava como chamada de função desconhecida em
// vez de OP_NEW_INSTANCE; nenhum teste existente até então passava por essa
// via — todos chamavam callDbConnectionMethod diretamente em Go).
//
// Connect() contra 127.0.0.1:1 (porta fechada) devolve .F. rapidamente, sem
// exigir um servidor de banco real disponível no CI.
func TestDbConnectionFixture(t *testing.T) {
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

	run := exec.Command(binPath, "run", "tests/dbconnection_test.prw")
	run.Dir = repoRoot
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("advplc run tests/dbconnection_test.prw falhou: %v\n%s", err, out)
	}
	got := string(out)
	want := []string{"connect=false", "temerro=true"}
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("saída não contém %q; saída completa:\n%s", w, got)
		}
	}
}
