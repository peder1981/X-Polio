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

	"github.com/advpl/compiler/pkg/compiler"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// TestGetPortActive verifica a única função com spec real da categoria
// Controle-de-impressao: GetPortActive(lDirect) retorna array de portas
// disponíveis; sem portas, array vazio (comportamento das builds >7.00.111010P).
func TestGetPortActive(t *testing.T) {
	v := NewVM(&compiler.Bytecode{}, false)

	// Retorna sempre um array (portas reais do SO ou vazio).
	got, err := v.natives["GETPORTACTIVE"].Fn([]advplrt.Value{advplrt.True})
	if err != nil {
		t.Fatalf("GetPortActive(.T.) retornou erro: %v", err)
	}
	arr, ok := got.(*advplrt.ArrayValue)
	if !ok {
		t.Fatalf("GetPortActive(.T.) retornou %v, esperado *ArrayValue", got.Type())
	}
	// Cada elemento (se houver) deve ser string.
	for _, el := range arr.Elements {
		if el.Type() != "C" {
			t.Errorf("GetPortActive() elemento = %v, esperado string", el.Type())
		}
	}

	// lDirect=.F. (portas do Smart Client) — mesma semântica no runtime
	// embutido (sem AppServer/SmartClient distintos): array, possivelmente vazio.
	got2, err := v.natives["GETPORTACTIVE"].Fn([]advplrt.Value{advplrt.False})
	if err != nil {
		t.Fatalf("GetPortActive(.F.) retornou erro: %v", err)
	}
	if _, ok := got2.(*advplrt.ArrayValue); !ok {
		t.Fatalf("GetPortActive(.F.) retornou %v, esperado *ArrayValue", got2.Type())
	}

	// Sem argumento: default .T. (servidor) — deve retornar array também.
	got3, err := v.natives["GETPORTACTIVE"].Fn(nil)
	if err != nil {
		t.Fatalf("GetPortActive() sem args retornou erro: %v", err)
	}
	if _, ok := got3.(*advplrt.ArrayValue); !ok {
		t.Fatalf("GetPortActive() sem args retornou %v, esperado *ArrayValue", got3.Type())
	}
}
