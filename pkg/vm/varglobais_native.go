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

// registerManipulacaodevariaveisglobaisNatives registra funções de manipulação de variáveis globais:
// GetGlbValue, GetGlbVars, PutGlbValue, PutGlbVars.
func (v *VM) registerManipulacaodevariaveisglobaisNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	// GetGlbValue(cGlbName) -> cValue — retorna o valor string de uma variável global
	// Retorna vazio se a variável não for encontrada
	natives["GETGLBVALUE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cGlbName := advplrt.ToString(getArg(args, 0))

		v.globalVarsSingleMu.Lock()
		defer v.globalVarsSingleMu.Unlock()

		if val, exists := v.globalVarsSingle[cGlbName]; exists {
			return advplrt.NewString(val), nil
		}
		return advplrt.NewString(""), nil
	}

	// PutGlbValue(cGlbName, cValue) -> Nil — armazena um valor string em uma variável global
	natives["PUTGLBVALUE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cGlbName := advplrt.ToString(getArg(args, 0))
		cValue := advplrt.ToString(getArg(args, 1))

		v.globalVarsSingleMu.Lock()
		defer v.globalVarsSingleMu.Unlock()

		v.globalVarsSingle[cGlbName] = cValue
		return advplrt.Nil, nil
	}

	// GetGlbVars(cGlbName, @xValue1...N) -> lRet — retorna múltiplos valores de uma variável global
	// Retorna .T. se encontrado, .F. caso contrário
	natives["GETGLBVARS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cGlbName := advplrt.ToString(getArg(args, 0))

		v.globalVarsMultiMu.Lock()
		defer v.globalVarsMultiMu.Unlock()

		values, exists := v.globalVarsMulti[cGlbName]
		if !exists {
			return advplrt.NewBool(false), nil
		}

		// grava nas @variáveis uma cópia (medido: alterar o array recebido
		// não muda a global)
		for i, val := range deepCopySlice(values) {
			v.gravaRefArg(i+1, val)
		}

		return advplrt.NewBool(true), nil
	}

	// PutGlbVars(cGlbName, xValue1...N) -> Nil — armazena múltiplos valores em uma variável global
	// Valores do tipo codeblock ou objeto são convertidos para NIL
	natives["PUTGLBVARS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cGlbName := advplrt.ToString(getArg(args, 0))

		// Collect all variadic values (starting from index 1)
		values := []advplrt.Value{}
		for i := 1; i < len(args); i++ {
			val := getArg(args, i)
			// Convert unsupported types (codeblock and object) to NIL
			if isCodeBlockOrObject(val) {
				val = advplrt.Nil
			}
			values = append(values, val)
		}

		v.globalVarsMultiMu.Lock()
		defer v.globalVarsMultiMu.Unlock()

		v.globalVarsMulti[cGlbName] = deepCopySlice(values)
		return advplrt.Nil, nil
	}

	// MemGlbSize() -> nBytes: memória ocupada pelas globais (aproximada:
	// nomes e textos; demais valores contam 16 bytes).
	natives["MEMGLBSIZE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		n := 0
		v.globalVarsSingleMu.Lock()
		for k, x := range v.globalVarsSingle {
			n += len(k) + len(x)
		}
		v.globalVarsSingleMu.Unlock()
		v.globalVarsMultiMu.Lock()
		for k, xs := range v.globalVarsMulti {
			n += len(k) + tamanhoGlb(xs)
		}
		v.globalVarsMultiMu.Unlock()
		return advplrt.NewNumber(float64(n)), nil
	}

	// TimeGlbValue(cNome): -1 se a global não existe (medido).
	// ponytail: existindo, o Protheus devolve um número negativo cujo
	// significado não foi possível medir; aqui devolve 0.
	natives["TIMEGLBVALUE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome := advplrt.ToString(getArg(args, 0))
		v.globalVarsSingleMu.Lock()
		_, ok := v.globalVarsSingle[nome]
		v.globalVarsSingleMu.Unlock()
		if !ok {
			v.globalVarsMultiMu.Lock()
			_, ok = v.globalVarsMulti[nome]
			v.globalVarsMultiMu.Unlock()
		}
		if !ok {
			return advplrt.NewNumber(-1), nil
		}
		return advplrt.NewNumber(0), nil
	}
}

// tamanhoGlb estima os bytes de valores guardados por PutGlbVars.
func tamanhoGlb(xs []advplrt.Value) int {
	n := 0
	for _, x := range xs {
		switch t := x.(type) {
		case *advplrt.StringValue:
			n += len(advplrt.ToString(t))
		case *advplrt.ArrayValue:
			n += tamanhoGlb(t.Elements)
		default:
			n += 16
		}
	}
	return n
}

// isCodeBlockOrObject checks if a value is a codeblock or object
// These types are not supported in PutGlbVars and should be converted to NIL
func isCodeBlockOrObject(val advplrt.Value) bool {
	if val == nil || val == advplrt.Nil {
		return false
	}
	// Check for codeblock
	if _, ok := val.(*advplrt.CodeBlockValue); ok {
		return true
	}
	// Check for object (any other complex type not in the basic set)
	// In AdvPL, objects are stored as various types but we can check by exclusion
	switch val.(type) {
	case *advplrt.StringValue, *advplrt.NumberValue, *advplrt.BoolValue,
		*advplrt.DateValue, *advplrt.ArrayValue, *advplrt.NilValue, *advplrt.ErrorValue:
		return false
	default:
		// Unknown type might be an object - convert to NIL
		return true
	}
}
