package vm

import (
	"strings"
	"testing"
)

// Precedência de ^ / ** medida no Protheus (build 7.00.210324P): mesmo nível
// de * / %, da esquerda para a direita; o menos no início do termo nega a
// cadeia inteira, o menos depois de um operador nega só o fator.
func TestPotenciaPrecedenciaProtheus(t *testing.T) {
	out := leva8dRoda(t, `
User Function T()
	ConOut("a=" + cValToChar(2*3^2))
	ConOut("b=" + cValToChar(2^3^2))
	ConOut("c=" + cValToChar(8/2^2))
	ConOut("d=" + cValToChar(2+3^2))
	ConOut("e=" + cValToChar(-2^2))
	ConOut("f=" + cValToChar(2**3*2))
	ConOut("g=" + cValToChar(-2*3^2))
	ConOut("h=" + cValToChar(2*-3^2))
	ConOut("k=" + cValToChar(-2^2+1))
	ConOut("l=" + cValToChar(3^2/3*2))
	ConOut("m=" + cValToChar(10%3^2))
Return
`)
	for _, w := range []string{"a=36", "b=64", "c=16", "d=11", "e=-4", "f=16", "g=-36", "h=36", "k=-3", "l=6", "m=1"} {
		if !strings.Contains(out, w+"\n") && !strings.HasSuffix(strings.TrimSpace(out), w) {
			t.Errorf("faltou %s; saída:\n%s", w, out)
		}
	}
}
