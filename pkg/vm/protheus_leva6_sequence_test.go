package vm

import "testing"

// Medido no Protheus (22/12/2026): Recover Using recebe o valor do Break;
// com ErrorBlock({|e| Break(e)}) recebe o objeto de erro; o ErrorBlock é
// executado no erro e o que ele passar ao Break chega ao Recover.
func TestLeva6BeginSequenceRecoverUsing(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
  Local xR
  Local bOld
  Begin Sequence
    Break("abc")
  Recover Using xR
    ConOut("A " + ValType(xR) + " " + cValToChar(xR))
  End Sequence
  Begin Sequence
    Break(42)
  Recover Using xR
    ConOut("B " + ValType(xR) + " " + cValToChar(xR))
  End Sequence
  Begin Sequence
    Break(Nil)
  Recover Using xR
    ConOut("C " + ValType(xR))
  End Sequence
  bOld := ErrorBlock({|e| Break(e)})
  Begin Sequence
    NaoExisteXyz()
  Recover Using xR
    ConOut("D " + ValType(xR) + " " + xR:Description)
  End Sequence
  ErrorBlock({|e| Break("bloco:" + e:Description)})
  Begin Sequence
    NaoExisteXyz()
  Recover Using xR
    ConOut("E " + ValType(xR) + " " + cValToChar(xR))
  End Sequence
  ErrorBlock(bOld)
  ConOut("fim")
Return
`)
	want := "A C abc\nB N 42\nC U\nD O InterFunctionCall: cannot find function NAOEXISTEXYZ in AppMap\nE C bloco:InterFunctionCall: cannot find function NAOEXISTEXYZ in AppMap\nfim"
	if out != want {
		t.Fatalf("obtido %q\nesperado %q", out, want)
	}
}
