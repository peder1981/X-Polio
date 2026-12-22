package vm

import (
	"strings"
	"testing"
)

// Operadores aritméticos com o comportamento do Protheus (medido em 294
// combinações no AppServer 20.3.2.14): com #pragma OPERADORES PROTHEUS,
// tipos misturados dão "type mismatch on <op>".
func TestLeva6OperadoresProtheus(t *testing.T) {
	src := `
#pragma OPERADORES PROTHEUS
User Function T()
    Local aV := {1, "a", Nil, .T., SToD("20261222"), {1}, {|| 1}}
    Local aT := {"N", "C", "U", "L", "D", "A", "B"}
    Local aO := {"+", "-", "*", "/", "%", "^"}
    Local nI, nJ, nO, xR, oE, cS := ""
    Local bOld := ErrorBlock({|e| Break(e)})
    For nO := 1 To Len(aO)
        For nI := 1 To Len(aV)
            For nJ := 1 To Len(aV)
                Begin Sequence
                    xR := Opera(aV[nI], aV[nJ], aO[nO])
                    cS += aT[nI] + aO[nO] + aT[nJ] + "=" + ValType(xR) + " "
                Recover Using oE
                    cS += aT[nI] + aO[nO] + aT[nJ] + "=E " 
                End Sequence
            Next
        Next
    Next
    ConOut(cS)
    Begin Sequence
        xR := 1 + "a"
    Recover Using oE
        ConOut(oE:Description)
    End Sequence
    xR := "ab  "
    ConOut("[" + (xR - "cd") + "]")
Return

Static Function Opera(a, b, c)
    Do Case
    Case c == "+"
        Return a + b
    Case c == "-"
        Return a - b
    Case c == "*"
        Return a * b
    Case c == "/"
        Return a / b
    Case c == "%"
        Return a % b
    EndCase
Return a ^ b
`
	out := rodaComBanco(t, src)
	linhas := strings.Split(out, "\n")
	if len(linhas) != 3 {
		t.Fatalf("saída: %q", out)
	}
	ok := map[string]string{
		"N+N": "N", "N+D": "D", "C+C": "C", "D+N": "D", "D+D": "D",
		"N-N": "N", "N-U": "U", "C-C": "C", "C-U": "U", "D-N": "D", "D-U": "U", "D-D": "N",
		"L-U": "U", "A-U": "U", "B-U": "U",
		"U-N": "U", "U-C": "U", "U-L": "U", "U-D": "U", "U-A": "U", "U-B": "U",
		"N*N": "N", "N/N": "N", "N%N": "N", "N^N": "N",
	}
	for _, par := range strings.Fields(linhas[0]) {
		k, got, _ := strings.Cut(par, "=")
		want := ok[k]
		if want == "" {
			want = "E"
		}
		if got != want {
			t.Errorf("%s: obtido %s, esperado %s", k, got, want)
		}
	}
	if linhas[1] != "type mismatch on +" || linhas[2] != "[abcd  ]" {
		t.Fatalf("mensagem/concatenação: %q", linhas[1:])
	}
}

// #pragma OPERADORES XPOLIO: o fonte mantém a conversão frouxa.
func TestLeva6OperadoresPragmaXPolio(t *testing.T) {
	out := rodaComBanco(t, `
#pragma OPERADORES XPOLIO
User Function T()
    Local x := 1
    ConOut("n=" + x)
    ConOut(cValToChar(x + .T.))
Return
`)
	if out != "n=1\n2" {
		t.Fatalf("obtido %q", out)
	}
}

// Sem diretiva e sem ambiente Protheus: a aritmética do X-Polio de sempre
// (TCSqlQuery devolve número como texto: "1000" - "1000" = 0). Depois do
// RpcSetEnv(cEmp, cFil), a regra do Protheus.
func TestLeva6OperadoresPadrao(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local x := 1
    Local oE
    ConOut("n=" + x + "|" + cValToChar("1000" - "1000") + "|" + ValType(x - Nil))
    RpcSetEnv("99", "01")
    ConOut("[" + ("ab  " - "cd") + "]" + DToS(CToD("") + 5) + ValType(x - Nil))
    Begin Sequence
        x := x + "a"
    Recover Using oE
        ConOut(oE:Description)
    End Sequence
Return
`)
	if out != "n=1|0|N\n[abcd  ]19000104U\ntype mismatch on +" {
		t.Fatalf("obtido %q", out)
	}
}

// Datas longe de 1899: a conta de dias não pode estourar time.Duration
// (~292 anos).
func TestLeva6OperadoresDataDistante(t *testing.T) {
	out := rodaComBanco(t, `
#pragma OPERADORES PROTHEUS
User Function T()
    ConOut(cValToChar(SToD("23000101") - SToD("22990101")) + "|" + DToS(SToD("23000101") + 1) + "|" + DToS(SToD("15000101") + 1))
Return
`)
	if out != "365|23000102|15000102" {
		t.Fatalf("obtido %q", out)
	}
}


// RpcClearEnv fecha o ambiente: a aritmética volta à do X-Polio.
func TestLeva6OperadoresRpcClearEnv(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    RpcSetEnv("99", "01")
    ConOut(ValType(1 - Nil))
    RpcClearEnv()
    ConOut(ValType(1 - Nil))
Return
`)
	if out != "U\nN" {
		t.Fatalf("obtido %q", out)
	}
}
