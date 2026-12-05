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
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// registerManipulacaodememoriaNatives registra funções de manipulação de memória remota:
// __DeleteRmt.
func (v *VM) registerManipulacaodememoriaNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	// __DeleteRmt(cIdentificador) -> Nil — exclui lista com identificador de conteúdo de variáveis
	natives["__DELETRMT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cIdentificador := getArg(args, 0)
		identifier := ""
		if str, ok := cIdentificador.(*advplrt.StringValue); ok {
			identifier = str.Val
		} else {
			// Convert to string if needed
			identifier = advplrt.ToString(cIdentificador)
		}

		// Remove from remote memory storage
		delete(v.remoteMemory, identifier)

		return advplrt.Nil, nil
	}
}
