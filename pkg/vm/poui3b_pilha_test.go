package vm

import (
	"strings"
	"testing"
)

// Método de PoStepper/PoAccordion/PoCarousel devolve um valor só: antes o
// resultado entrava duas vezes na pilha e "G=" + cValToChar(o:GetStep())
// somava número com texto.
func TestPo3bMetodoNaoVazaPilha(t *testing.T) {
	_, out, err := rodaPrg(t, `
User Function Main()
	Local oApp := PoApp():New("T")
	Local oPg  := PoPage():New(oApp, "P")
	Local oSt  := PoStepper():New(oPg)
	PoStep():New(oSt, "Um")
	PoStep():New(oSt, "Dois")
	oSt:Next()
	ConOut("G=" + cValToChar(oSt:GetStep()))
Return
`)
	if err != nil || !strings.Contains(out, "G=1") {
		t.Fatalf("err=%v out=%q", err, out)
	}
}
