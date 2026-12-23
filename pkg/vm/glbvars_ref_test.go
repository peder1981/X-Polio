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

// Medido no Protheus (AppServer 20.3.2.14): GetGlbVars grava na @variável uma
// CÓPIA do que PutGlbVars guardou e devolve .T. (.F. se não existe);
// Put* devolvem Nil; MemGlbSize() é numérico; TimeGlbValue de inexistente = -1.
// O job (outra VM) lê e grava nas mesmas globais.
func TestGlbVarsPorReferencia(t *testing.T) {
	_, out, err := rodaPrg(t, `
User Function T()
    Local aR := {}
    Local lGet := .F.
    ConOut(ValType(PutGlbVars("XPG_B", {1, "x"})) + ValType(PutGlbValue("XPG_D", "z")))
    lGet := GetGlbVars("XPG_B", @aR)
    ConOut(cValToChar(lGet) + " " + cValToChar(Len(aR)) + " " + cValToChar(GetGlbVars("XPG_NAO", @aR)))
    aR[1] := 99
    GetGlbVars("XPG_B", @aR)
    ConOut("copia " + cValToChar(aR[1]))
    StartJob("U_TJ", GetEnvServer(), .T.)
    GetGlbVars("XPG_J", @aR)
    ConOut("job " + cValToChar(aR[1]) + " " + ValType(MemGlbSize()) + " " + cValToChar(TimeGlbValue("XPG_NAO")))
Return
User Function TJ()
    Local aV := {}
    GetGlbVars("XPG_B", @aV)
    PutGlbVars("XPG_J", {Len(aV) * 21})
Return
`)
	if err != nil {
		t.Fatal(err)
	}
	if out != "UU\n.T. 2 .F.\ncopia 1\njob 42 N -1\n" {
		t.Fatalf("obtido %q", out)
	}
}
