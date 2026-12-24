package vm

import "testing"

// Medido no Protheus (JOB): VarSetGet faz o bloco virar getter/setter da
// memvar (leitura = 2 chamadas sem argumento; escrita = 2 sem argumento e 1
// com o valor); com lApenasUpdate a variável zera, a leitura é direta e a
// escrita grava o retorno do bloco. VarRef devolve .T. e a variável passa a
// ler Nil. Variável inexistente: .F.; bloco Nil: erro.
func TestVarSetGetVarRefMedidos(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local xR, x, nC := 0, oE
    Public oXF := TFont():New("Arial")
    Public cXA := "inicial"
    Public cXB := "b0"
    Private cXC := "c0"
    Private cXD := "d0"
    xR := VarRef("cXA", "oXF:Name")
    x := cXA
    ConOut("V1 ret=" + cValToChar(xR) + " tipo=" + ValType(x))
    cXA := "Verdana"
    ConOut("V2 nome=" + oXF:Name + " cXA=" + cXA)
    xR := VarSetGet("cXB", {|y| nC++, If(y == Nil, "volta", Nil)})
    ConOut("S1 ret=" + cValToChar(xR) + " chamadas=" + cValToChar(nC))
    nC := 0
    x := cXB
    ConOut("S2 leitura x=" + cValToChar(x) + " chamadas=" + cValToChar(nC))
    nC := 0
    cXB := "b1"
    ConOut("S3 escrita chamadas=" + cValToChar(nC))
    nC := 0
    xR := VarSetGet("cXC", {|y| nC++, "r" + cValToChar(y)}, .T.)
    x := cXC
    ConOut("S4 ret=" + cValToChar(xR) + " leitura tipo=" + ValType(x) + " chamadas=" + cValToChar(nC))
    nC := 0
    cXC := "c1"
    x := cXC
    ConOut("S5 tipo=" + ValType(x) + " [" + cValToChar(x) + "] chamadas=" + cValToChar(nC))
    xR := VarSetGet("cXD", {|y| "g"}, .F.)
    ConOut("S6 [" + cValToChar(cXD) + "] " + cValToChar(VarSetGet("cNaoExiste", {|y| y})) + cValToChar(VarRef("cNaoExiste2", "oXF:Name")))
    Begin Sequence
        VarSetGet("cXD", Nil)
    Recover Using oE
        ConOut("S7 " + oE:Description)
    End Sequence
Return
`)
	want := "V1 ret=.T. tipo=U\nV2 nome=Arial cXA=Verdana\nS1 ret=.T. chamadas=0\nS2 leitura x=volta chamadas=2\nS3 escrita chamadas=3\n" +
		"S4 ret=.T. leitura tipo=U chamadas=0\nS5 tipo=C [rc1] chamadas=1\nS6 [g] .F..F.\nS7 argument #1 error, expected B->U,  function VarSetGet"
	if out != want {
		t.Fatalf("saída\n%s\nquero\n%s", out, want)
	}
}

// Medido: oR, aND e nOt no início da instrução são variáveis (o Protheus
// imprime "R 1253"); no X-Polio davam erro de parse.
func TestOrAndNotComoVariavel(t *testing.T) {
	out := rodaComDlg(t, nil, `
User Function T()
    Local oR := JsonObject():New(), aND := {1}, nOt := 2
    oR:FromJson('{"a":1}')
    oR["b"] := 2
    aND[1] := 5
    nOt++
    ConOut("R " + cValToChar(oR["a"]) + cValToChar(oR["b"]) + cValToChar(aND[1]) + cValToChar(nOt) + cValToChar(.T. OR .F.))
Return
`)
	if out != "R 1253.T." {
		t.Fatalf("saída %q", out)
	}
}

// OR/AND por extenso continuam operadores depois de continuação de linha.
func TestOrPorExtensoComContinuacao(t *testing.T) {
	out := rodaComDlg(t, nil, "User Function T()\n    Local a := .F., b := .T.\n    If a ;\n       OR b\n        ConOut(\"ok\")\n    EndIf\n    If b ;\n       AND !a\n        ConOut(\"ok2\")\n    EndIf\nReturn\n")
	if out != "ok\nok2" {
		t.Fatalf("saída %q", out)
	}
}
