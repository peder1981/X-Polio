package vm

import "testing"

// A macro chama funções do programa e devolve codeblocks que seguem
// chamáveis depois (X3_VALID/X3_VLDUSER com U_X(), FWBuildFeature).
func TestMacroEnxergaProgramaECodeblock(t *testing.T) {
	out := rodaComBanco(t, `
User Function Q()
    Local b
    Private nX := 2
    ConOut(&("U_Dobro(nX) + 1"))
    b := &("{|n| U_Dobro(n) * nX}")
    ConOut(cValToChar(Eval(b, 5)) + cValToChar(Eval(&("{|| U_Dobro(nX)}"))))
Return
User Function Dobro(n)
Return n * 2
`)
	if out != "5\n204" {
		t.Fatalf("saida:\n%s", out)
	}
}
