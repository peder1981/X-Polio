package vm

import "testing"

// Medido no Protheus (AppServer 7.00.210324P): o operador & enxerga as
// Local de quem o executa (lê, atribui, e o bloco criado na macro também
// as vê), mas Type() não.
func TestLeva7MacroEnxergaLocal(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local nLoc := 1
    Local oLoc := JsonObject():New()
    Local bB
    Private nPriv := 2
    ConOut("M1|" + cValToChar(&("nLoc")))
    &("nLoc := 5")
    ConOut("M2|" + cValToChar(nLoc))
    &("FreeObj(oLoc)")
    ConOut("M3|" + ValType(oLoc))
    ConOut("M4|" + cValToChar(&("nPriv")))
    ConOut("M5|" + Type("nLoc") + "|" + Type("nPriv"))
    bB := &("{|| nLoc + 1}")
    ConOut("M6|" + cValToChar(Eval(bB)))
    ConOut("M7|" + Sub())
Return

Static Function Sub()
    Local cS := "sub"
Return &("cS + '!'")
`)
	want := "M1|1\nM2|5\nM3|U\nM4|2\nM5|U|N\nM6|6\nM7|sub!"
	if out != want {
		t.Fatalf("obtido %q\nquero  %q", out, want)
	}
}
