package vm

import (
	"strings"
	"testing"
)

// Valores medidos no Protheus (AppServer 7.00.210324P, base P12 do Docker,
// 23/12/2026) com o mesmo formatador das sondas: cada linha ">>nome = valor"
// ou ">>nome ERRO descrição/GenCode". Casos próprios e genéricos.

const l10e3H = `
Static Function V(x)
Local c := "", n := 0, cT := ValType(x)
If cT == "A"
  c := "{"
  For n := 1 To Len(x)
    c += IIf(n>1,",","") + V(x[n])
  Next
  c += "}"
ElseIf cT == "C"
  If HX(x)
    c := "X'" + HB(x) + "'"
  Else
    c := "C'" + StrTran(StrTran(x, Chr(13), "\r"), Chr(10), "\n") + "'"
  EndIf
ElseIf cT == "N"
  c := "N" + cValToChar(x)
ElseIf cT == "D"
  c := "D" + DToS(x)
ElseIf cT == "L"
  c := IIf(x, ".T.", ".F.")
ElseIf cT == "O"
  c := "O"
ElseIf cT == "B"
  c := "B"
ElseIf cT == "J"
  c := "J" + x:ToJson()
Else
  c := cT
EndIf
Return c
Static Function P(cN, bB)
Local xR, cE := ""
Local bOld := ErrorBlock({|e| cE := e:Description + "/" + cValToChar(e:GenCode), Break(e)})
Begin Sequence
  xR := Eval(bB)
  ConOut(">>" + cN + " = " + V(xR))
Recover
  ConOut(">>" + cN + " ERRO " + cE)
End Sequence
ErrorBlock(bOld)
Return

Static Function HX(x)
Local n := 0, l := .F.
For n := 1 To Len(x)
  If Asc(SubStr(x,n,1)) < 32 .Or. Asc(SubStr(x,n,1)) > 126
    l := .T.
  EndIf
Next
Return l
Static Function HB(x)
Local n := 0, c := ""
For n := 1 To Len(x)
  c += SubStr("0123456789abcdef", Int(Asc(SubStr(x,n,1))/16)+1, 1) + SubStr("0123456789abcdef", (Asc(SubStr(x,n,1))%16)+1, 1)
Next
Return c
`

// l10e3P roda as linhas P(...) do corpo e devolve as linhas ">>".
func l10e3P(t *testing.T, corpo string, extra ...string) []string {
	t.Helper()
	t.Chdir(t.TempDir()) // as sondas gravam "\\x*.txt" relativos à pasta corrente
	out := rodaComBanco(t, "User Function T()\n"+corpo+"\nReturn\n"+l10e3H+strings.Join(extra, "\n"))
	var r []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, ">>") {
			r = append(r, strings.TrimRight(l, " \r"))
		}
	}
	return r
}

func l10e3Confere(t *testing.T, corpo, medido string, extra ...string) {
	t.Helper()
	var want []string
	for _, l := range strings.Split(strings.TrimSpace(medido), "\n") {
		want = append(want, strings.TrimSpace(l))
	}
	l10eConfere(t, l10e3P(t, corpo, extra...), want...)
}
