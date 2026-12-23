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
	"os"
	"sort"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// registerControleimpressaoNatives registra as funções de Controle de
// impressão. Das 19 funções da categoria, 18 são stubs genuínos do TDN
// (páginas com corpo vazio — ver docs/_archive/tdn-gap-stubs.md): __Eject, _PCol,
// _PRow, DevOut, DevOutPict, DevPos, FechaRel, GetConnStatus, GetImpInf,
// InitPrint, PreparePrint, PrintOut, PrnFlush, QOut, QQOut, RmvToken,
// SetPrc, SndToPrnWin. A única com spec real é GetPortActive.
func (v *VM) registerControleimpressaoNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	// GetPortActive( < lDirect > ) -> aPort — array com os nomes das portas
	// disponíveis. Sem infraestrutura de impressora no runtime embutido, o
	// retorno honesto é a enumeração real das portas seriais/paralelas
	// presentes no SO (lDirect distingue AppServer do Smart Client no
	// Protheus; aqui não há distinção — ambas retornam a mesma enumeração).
	// Nenhuma porta encontrada => {} (comportamento das builds >7.00.111010P).
	natives["GETPORTACTIVE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ports := enumerateSerialPorts()
		elems := make([]advplrt.Value, 0, len(ports))
		for _, p := range ports {
			elems = append(elems, advplrt.NewString(p))
		}
		return advplrt.NewArray(elems), nil
	}
}

// enumerateSerialPorts devolve os nomes das portas seriais/paralelas
// presentes no sistema via /dev (Linux): ttyS*, ttyUSB*, ttyACM*, ttyAMA*,
// lp*. Ordenado para saída determinística.
func enumerateSerialPorts() []string {
	var ports []string
	for _, dev := range []string{"/dev"} {
		entries, err := os.ReadDir(dev)
		if err != nil {
			return ports
		}
		for _, e := range entries {
			name := e.Name()
			for _, prefix := range []string{"ttyS", "ttyUSB", "ttyACM", "ttyAMA", "ttyXRUSB", "lp"} {
				if strings.HasPrefix(name, prefix) {
					ports = append(ports, name)
					break
				}
			}
		}
	}
	sort.Strings(ports)
	return ports
}
