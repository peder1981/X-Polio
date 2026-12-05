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

// registerManipulacaodematrizNatives registra funções de manipulação de matrizes/arrays:
// ACopy, AScanX, ATail.
func (v *VM) registerManipulacaodematrizNatives(natives map[string]func(args []advplrt.Value) (advplrt.Value, error)) {
	// ACopy(aOrigem, aDestino, [nInicio], [nCont], [nPosDestino]): copia elementos de um array para outro.
	// A função pressupõe que o array de destino já possui estrutura compatível; não altera o tamanho do destino.
	// Retorna referência a aDestino.
	natives["ACOPY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		source, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, nil
		}

		dest, ok := getArg(args, 1).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, nil
		}

		// Get optional parameters
		// nInicio: starting position in source (1-based, default 1)
		nInicio := 1
		if n, ok := getArg(args, 2).(*advplrt.NumberValue); ok && int(n.Val) >= 1 {
			nInicio = int(n.Val)
		}

		// nCont: number of elements to copy (default: all from nInicio to end)
		nCont := len(source.Elements) - nInicio + 1
		if nCont < 0 {
			nCont = 0
		}
		if n, ok := getArg(args, 3).(*advplrt.NumberValue); ok && int(n.Val) >= 0 {
			if int(n.Val) < nCont {
				nCont = int(n.Val)
			}
		}

		// nPosDestino: destination position (1-based, default 1)
		nPosDestino := 1
		if n, ok := getArg(args, 4).(*advplrt.NumberValue); ok && int(n.Val) >= 1 {
			nPosDestino = int(n.Val)
		}

		// Copy elements, but ONLY into positions that already exist in destination.
		// Per TDN spec: "a função não altera a estrutura do array destino para viabilizar a cópia"
		// (the function does NOT alter the destination structure to enable the copy).
		// Copies only up to the capacity of the destination array.
		destCapacity := len(dest.Elements)
		for i := 0; i < nCont; i++ {
			srcIdx := nInicio - 1 + i
			dstIdx := nPosDestino - 1 + i

			// Stop if we've reached the end of the destination array
			if dstIdx >= destCapacity {
				break
			}

			if srcIdx >= 0 && srcIdx < len(source.Elements) {
				dest.Elements[dstIdx] = source.Elements[srcIdx]
			}
		}

		return dest, nil
	}

	// AScanX(aDest, bSearch, [nStart], [nCount]): searches array using codeblock.
	// The codeblock receives (element, index) and should return .T. for a match.
	// Returns position of first match, or 0 if not found.
	natives["ASCANX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.NewNumber(0), nil
		}

		n := len(a.Elements)
		start, count := subRange(args, 2, 3, n)

		// AScanX requires a codeblock as the second parameter
		cb, ok := getArg(args, 1).(*advplrt.CodeBlockValue)
		if !ok {
			return advplrt.NewNumber(0), nil
		}

		// Scan the array using the codeblock
		// The codeblock is called with (element, index)
		for i := start; i <= start+count-1; i++ {
			r, err := v.callBlockSync(cb, a.Elements[i-1], advplrt.NewNumber(float64(i)))
			if err != nil {
				return advplrt.Nil, err
			}
			if r.IsTruthy() {
				return advplrt.NewNumber(float64(i)), nil
			}
		}

		return advplrt.NewNumber(0), nil
	}

	// ATail(aArray): returns the last element of an array.
	// Returns Nil if array is empty or argument is not an array.
	natives["ATAIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, nil
		}

		if len(a.Elements) == 0 {
			return advplrt.Nil, nil
		}

		return a.Elements[len(a.Elements)-1], nil
	}
}
