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

// bProcess e o bloco de SetAfterExecute rodam na thread da rotina (como no
// Protheus): enxergam as Private dela, como o oGrid do padrão do TDN.
// Antes rodavam numa VM à parte, o oGrid chegava Nil e a rotina abortava.
func TestGridProcessBlocoVePrivate(t *testing.T) {
	_, out, err := rodaPrg(t, `
User Function T()
    Private oGrid := FWGridProcess():New("T", "t", "t", {|lEnd| U_TP(lEnd)}, "", "U_TW")
    Private cDepois := ""
    oGrid:SetAfterExecute({|| cDepois := "ok"})
    oGrid:Activate()
    ConOut("depois " + cDepois + " worker " + GetGlbValue("XP_GRIDW"))
Return
User Function TP(lEnd)
    ConOut("oGrid " + ValType(oGrid) + " lEnd " + cValToChar(lEnd))
    oGrid:CallExecute("p1", 10)
Return
User Function TW(cA, nB)
    PutGlbValue("XP_GRIDW", cA + " " + cValToChar(nB))
Return .T.
`)
	if err != nil {
		t.Fatal(err)
	}
	if out != "oGrid O lEnd .F.\ndepois ok worker p1 10\n" {
		t.Fatalf("obtido %q", out)
	}
}
