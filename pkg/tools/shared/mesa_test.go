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

package shared

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Em Linux e macOS a função tem que ser inofensiva: só o Windows tem o
// problema do d3d12, e relançar processo em outra plataforma seria dano puro.
func TestForcaMesaNaoFazNadaForaDoWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("este teste cobre o caminho não-Windows")
	}
	// Se relançasse, o teste entraria em recursão e nunca retornaria.
	ForcaMesaPorSoftware()
}

// Marca de relançamento presente: não pode relançar de novo, sob pena de
// laço infinito de processos.
func TestForcaMesaNaoRelancaDuasVezes(t *testing.T) {
	t.Setenv(varReexec, "1")
	ForcaMesaPorSoftware()
}

// Sem o Mesa ao lado do executável não há o que forçar, e o programa não
// deve pagar um processo extra.
func TestForcaMesaExigeMesaAoLado(t *testing.T) {
	t.Setenv(varReexec, "")
	t.Setenv("GALLIUM_DRIVER", "")
	exe, err := os.Executable()
	if err != nil {
		t.Skip("sem os.Executable")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(exe), "libgallium_wgl.dll")); err == nil {
		t.Skip("há um Mesa ao lado do binário de teste")
	}
	ForcaMesaPorSoftware() // retorna sem relançar
}
