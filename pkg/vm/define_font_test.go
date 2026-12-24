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

// DEFINE FONT e TFont():New com os valores medidos no Protheus (AppServer
// 20.3.2.14): o comando ITALIC passa o itálico na 9ª posição do New, que não
// liga nada; o itálico do New é a 11ª, o sublinhado a 10ª, negrito a 5ª.
// Sem SIZE: largura 0 e altura -11; sem nome: Arial.
func TestDefineFontMedido(t *testing.T) {
	_, out, err := rodaPrg(t, `
#include "totvs.ch"
User Function T()
    Local oF1, oF2, oF3, oF
    DEFINE FONT oF1 NAME "Arial" SIZE 0, -12 BOLD
    DEFINE FONT oF2 NAME "Courier New" SIZE 6, 15 ITALIC UNDERLINE
    DEFINE FONT oF3 NAME "Tahoma"
    ConOut(ValType(oF1) + " " + GetClassName(oF1))
    ConOut(oF1:Name + " " + cValToChar(oF1:nWidth) + " " + cValToChar(oF1:nHeight) + " " + cValToChar(oF1:Bold) + cValToChar(oF1:Italic) + cValToChar(oF1:Underline))
    ConOut(oF2:Name + " " + cValToChar(oF2:nWidth) + " " + cValToChar(oF2:nHeight) + " " + cValToChar(oF2:Bold) + cValToChar(oF2:Italic) + cValToChar(oF2:Underline))
    ConOut(oF3:Name + " " + cValToChar(oF3:nWidth) + " " + cValToChar(oF3:nHeight) + " " + cValToChar(oF3:Bold))
    oF := TFont():New("N", 1, 2, Nil, Nil, Nil, Nil, Nil, Nil, Nil, .T.)
    ConOut("p11 " + cValToChar(oF:Italic) + cValToChar(oF:Underline))
    oF := TFont():New("N", Nil, Nil, Nil, Nil, Nil, Nil, Nil, .T.)
    ConOut("p9 " + cValToChar(oF:Italic))
    oF := TFont():New()
    ConOut(oF:Name + " " + cValToChar(oF:nHeight))
Return
`)
	if err != nil {
		t.Fatal(err)
	}
	want := "O TFONT\nArial 0 -12 .T..F..F.\nCourier New 6 15 .F..F..T.\nTahoma 0 -11 .F.\np11 .T..F.\np9 .F.\nArial -11\n"
	if out != want {
		t.Fatalf("saída:\n%q\nesperado:\n%q", out, want)
	}
}

// Medido no Protheus: GetClassName devolve o nome em maiúsculas (classe do
// usuário e nativa); com JsonObject (tipo J) dá erro; JsonObject e TFont não
// têm o método ClassName.
func TestGetClassNameMedido(t *testing.T) {
	_, out, err := rodaPrg(t, `
#include "totvs.ch"
Class XpMinhaCls
    Data nX
    Method New() Constructor
EndClass
Method New() Class XpMinhaCls
Return Self
User Function T()
    Local oJ := JsonObject():New(), oF := TFont():New("A"), bE := ErrorBlock({|e| Break(e)})
    ConOut(GetClassName(XpMinhaCls():New()) + " " + GetClassName(oF))
    Begin Sequence
        GetClassName(oJ)
    Recover Using oE
        ConOut(oE:Description)
    End Sequence
    Begin Sequence
        oJ:ClassName()
    Recover Using oE
        ConOut(oE:Description)
    End Sequence
    Begin Sequence
        oF:ClassName()
    Recover Using oE
        ConOut(oE:Description)
    End Sequence
    ErrorBlock(bE)
Return
`)
	if err != nil {
		t.Fatal(err)
	}
	want := "XPMINHACLS TFONT\nargument #0 error, expected O->J,  function GetClassName\nCannot find method JSONOBJECT:CLASSNAME\nCannot find method TFONT:CLASSNAME\n"
	if out != want {
		t.Fatalf("saída:\n%q\nesperado:\n%q", out, want)
	}
}
