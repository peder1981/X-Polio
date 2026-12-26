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

import "testing"

// TestDefaultSoSeNil repete a medição feita no AppServer: Default só grava, e só
// avalia o valor, quando o alvo é Nil.
func TestDefaultSoSeNil(t *testing.T) {
	src := `
class P
	data x
	data y
	public method new()
	public method pr()
endclass
method new() class P
return self
method pr() class P
	::y := 5
	Default ::x := 1
	Default ::y := 2
return cValToChar(::x) + "," + cValToChar(::y)

User Function Tudo()
	Local nV := 0
	Local aA := { Nil, 7 }
	Local oP := P():new()
	Local nAval := 0
	Local bLado := {|| nAval++, 3 }
	Private nP := Nil
	Private nQ := 5
	Default nV := 42
	Default nP := 11
	Default nQ := 12
	Default aA[1] := 6
	Default aA[2] := 8
	Default oP:y := 4
	Default nV := Eval(bLado)
Return cValToChar(nV) + "|" + cValToChar(S(7)) + "|" + cValToChar(S()) + "|" + cValToChar(S(Nil)) + "|" + cValToChar(S(.F.)) + "|[" + S("") + "]|" + ;
	cValToChar(nP) + "," + cValToChar(nQ) + "|" + cValToChar(aA[1]) + "," + cValToChar(aA[2]) + "|" + cValToChar(oP:y) + "|" + oP:pr() + "|" + ;
	cValToChar(nAval) + "|" + D(1)

Static Function S(n)
	Default n := 99
Return n
Static Function D(a, b)
	Default a := 8, b := 9
Return cValToChar(a) + "," + cValToChar(b)
`
	v := NewVM(compProjStat(t, src), false)
	ret, err := v.RunFunction("Tudo", nil)
	if err != nil {
		t.Fatal(err)
	}
	if want, got := "0|7|99|99|.F.|[]|11,5|6,7|4|1,5|0|1,9", ret.String(); got != want {
		t.Fatalf("esperava %s\nobtive   %s", want, got)
	}
}
