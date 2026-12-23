package vm

import (
	"math"
	"math/rand"
	"strconv"
	"testing"
)

// l10e2Num15 tem de dar o mesmo que arredondar o texto decimal a 15 dígitos
// (empates exatos no 16º dígito podem diferir de uma unidade).
func TestNum15ContraStrconv(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 200000; i++ {
		x := (r.Float64() - 0.5) * math.Pow(10, float64(r.Intn(30)-12))
		want, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'g', 15, 64), 64)
		if got := l10e2Num15(x); got != want && math.Abs(got-want) > math.Abs(want)*1.1e-14 {
			t.Fatalf("Num15(%v) = %v, quer %v", x, got, want)
		}
	}
	for _, x := range []float64{0.1 + 0.2, 100 * 1.1, 1.15 * 100, 4.35 * 100, 1 / 3.0 * 3, 0.57 * 100} {
		want, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'g', 15, 64), 64)
		if got := l10e2Num15(x); got != want {
			t.Errorf("Num15(%v) = %v, quer %v", x, got, want)
		}
	}
}

func TestIgualdadeComTolerancia(t *testing.T) {
	casos := []struct {
		a, b float64
		eq   bool
	}{
		{1.00000005, 1, true}, {1.00000006, 1, false}, {0.00000001, 0, true},
		{0.0000001, 0, false}, {0.1 + 0.2, 0.3, true}, {1000000.00000001, 1000000, true},
		{1000000.0000001, 1000000, false},
	}
	for _, c := range casos {
		if got := l10e2Igual(c.a, c.b); got != c.eq {
			t.Errorf("Igual(%v, %v) = %v, quer %v", c.a, c.b, got, c.eq)
		}
	}
}

// Valores medidos no Protheus para a aritmética de 15 dígitos e para o
// resto fracionário.
func TestAritmetica15Digitos(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local n3 := 3
    Local nZ := 0
    ConOut(cValToChar(Int(100/n3*n3)))
    ConOut(cValToChar(Int(1/9*9)))
    ConOut(cValToChar(Int(4.35*100)))
    ConOut(cValToChar(Int(1/7*7)))
    ConOut(cValToChar((0.1+0.2) == 0.3))
    ConOut(cValToChar((0.1+0.2) > 0.3))
    ConOut(cValToChar((0.1+0.2) >= 0.3))
    ConOut(cValToChar(7.5 % 2))
    ConOut(cValToChar(0.3 % 0.1))
    ConOut(cValToChar(10 / nZ))
Return
`)
	want := "99\n0\n435\n1\n.T.\n.F.\n.T.\n1.5\n0\n0"
	if out != want {
		t.Fatalf("saída:\n%s\nesperado:\n%s", out, want)
	}
}
