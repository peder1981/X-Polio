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
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// registerValidacaoNatives registra funções de validação de valores:
// AllwaysFalse, AllwaysTrue, Empty.
func (v *VM) registerValidacaoNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	// AllwaysFalse() -> lFalse
	natives["ALLWAYSFALSE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(false), nil
	}

	// AllwaysTrue() -> lTrue
	natives["ALLWAYSTRUE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(true), nil
	}

	// Empty(xVal) -> lEmpty — verdadeiro se xVal é o valor "vazio" do seu tipo
	// (string em branco, 0, .F., data em branco, array/objeto sem elementos, nil).
	natives["EMPTY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		val := getArg(args, 0)
		return advplrt.NewBool(isEmptyValue(val)), nil
	}
}

func isEmptyValue(val advplrt.Value) bool {
	if val == nil || val == advplrt.Nil {
		return true
	}
	switch t := val.(type) {
	case *advplrt.StringValue:
		// TDN Observações: "a string somente é considerada vazia caso ela tenha
		// comprimento vazio (len() = 0) ou apenas espaços em branco (ASCII 32)"
		// — usa Trim(space) NOT TrimSpace (que também remove tabs/newlines)
		return len(strings.Trim(t.Val, " ")) == 0
	case *advplrt.NumberValue:
		return t.Val == 0
	case *advplrt.BoolValue:
		return !t.Val
	case *advplrt.DateValue:
		return t.Val.IsZero()
	case *advplrt.ArrayValue:
		return len(t.Elements) == 0
	case *advplrt.CodeBlockValue:
		return false
	default:
		return false
	}
}
