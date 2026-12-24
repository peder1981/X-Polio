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

// registerVerificacaodostiposdevariaveisNatives registers type-checking functions:
// TYPE, VALTYPE, and others for variable/value type inspection.
func (v *VM) registerVerificacaodostiposdevariaveisNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	// VALTYPE(xValue) -> cTypeCode
	// Returns the type code of a value passed directly.
	// Type codes: A=Array, B=CodeBlock, C=Character, D=Date, L=Logical,
	// N=Numeric, F=Fixed Decimal, O=Object, U=Undefined (nil)
	natives["VALTYPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v := advplrt.Deref(getArg(args, 0))
		// JsonObject é o tipo `json` do TLPP — ValType devolve "J", não "O"
		// (o corpus testa ValType(jResposta:GetJsonText(...)) e variantes).
		if ov, ok := v.(*advplrt.ObjectValue); ok &&
			(strings.EqualFold(ov.ClassName, "JsonObject") || strings.EqualFold(ov.ClassName, "json")) {
			return advplrt.NewString("J"), nil
		}
		return advplrt.NewString(advplrt.ValType(v)), nil
	}

	// TYPE(cExpr) -> cTypeCode
	// Returns the type code of an expression/variable by name.
	// Evaluates the string expression to get the actual variable/value.
	// Works with: PRIVATE/PUBLIC variables, field access from current alias.
	// Returns "U" for: Local variables, Static variables, invalid expressions, function calls.
	//
	// LIMITATION: Not implemented per TDN spec:
	//   - Arbitrary AdvPL expression evaluation (e.g., Type("1+2") → "N") — requires macro expansion
	//   - Function-call detection (should return "UI" per spec, currently returns "U") — no access to parser
	// These require a macro/expression evaluator not available in this native context.
	natives["TYPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		expr := advplrt.ToString(getArg(args, 0))
		expr = strings.Trim(expr, " ")

		// Empty expression -> undefined
		if expr == "" {
			return advplrt.NewString("U"), nil
		}

		// Lookup precedence: field SHADOWS memvar (matches real AdvPL/Clipper semantics).
		// Check field from current alias FIRST (e.g., "A1_COD").
		// In real AdvPL, fields take priority over same-named PRIVATE/PUBLIC variables
		// unless prefixed with M->. This implementation maintains that priority.
		// Use FieldPos() to detect if field actually exists (returns >0 if found, 0 if not).
		if v.currentAlias != "" && v.dbEngine != nil && v.dbEngine.FieldPos(expr) > 0 {
			fieldVal, _ := v.dbEngine.FieldGet(expr)
			return advplrt.NewString(advplrt.ValType(fieldVal)), nil
		}

		// Fall back to lookup in dynEnv (PRIVATE/PUBLIC variables)
		name := strings.ToUpper(expr)
		if i := strings.Index(name, "->"); i > 0 {
			al := strings.TrimSpace(name[:i])
			if al != "M" && al != "MEMVAR" {
				// ALIAS->CAMPO: tipo do campo na área indicada; área ou campo inexistente = U
				campo, tipo := strings.TrimSpace(name[i+2:]), "U"
				if n, _ := v.callNat("SELECT", advplrt.NewString(al)); v.dbEngine != nil && advplrt.ToFloat(n) > 0 {
					_ = v.withArea(al, func() error {
						if v.dbEngine.FieldPos(campo) > 0 {
							x, _ := v.dbEngine.FieldGet(campo)
							tipo = advplrt.ValType(v.brancoNoEof(campo, x))
						}
						return nil
					})
				}
				return advplrt.NewString(tipo), nil
			}
			name = strings.TrimSpace(name[i+2:])
		}
		if val, ok := v.dynEnv[name]; ok {
			return advplrt.NewString(advplrt.ValType(val)), nil
		}

		// Variable/field not found -> undefined
		return advplrt.NewString("U"), nil
	}
}
