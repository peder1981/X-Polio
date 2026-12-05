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
	"testing"
	"github.com/advpl/compiler/pkg/lexer"
)

func FuzzLexer(f *testing.F) {
	f.Add([]byte("Local x := 1"))
	f.Add([]byte("Function Test() ... EndFunction"))
	f.Add([]byte("If .T. ... EndIf"))
	f.Add([]byte(""))
	f.Add([]byte("Class Test ... EndClass"))
	f.Add([]byte("For i := 1 To 10 ... Next"))

	f.Fuzz(func(t *testing.T, data []byte) {
		source := string(data)
		tokens, err := lexer.Tokenize(source, "fuzz.prw")
		_ = tokens
		_ = err
	})
}
