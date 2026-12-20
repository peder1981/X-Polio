package vm

import "testing"

// AdvPL não diferencia maiúsculas: Private cNome é a mesma variável que
// CNOME/cnome. M->X e MEMVAR->X são a variável de memória X (Private/
// Public), não um campo da área corrente.
func TestMemVarSemCaixaEArrow(t *testing.T) {
	out := rodaComBanco(t, `
User Function Q()
    Private cNome := "a"
    Private ZZ1_COD := "x"
    ConOut(cnome + CNOME + "|" + M->ZZ1_COD + "|" + &("M->zz1_cod") + "|" + MEMVAR->Zz1_Cod)
    M->ZZ1_COD := "y"
    ConOut(ZZ1_COD + Type("M->ZZ1_COD") + Type("cnome"))
    Sub()
    ConOut(cNome)
Return
Static Function Sub()
    cNOME := "b"
Return
`)
	if out != "aa|x|x|x\nyCC\nb" {
		t.Fatalf("saida:\n%s", out)
	}
}
