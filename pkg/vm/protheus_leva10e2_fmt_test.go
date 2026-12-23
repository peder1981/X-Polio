package vm

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Matriz de formatação numérica e conversões medida no AppServer 20.3.2.14
// (leva 10, frente E2): Str, StrZero, Transform, PadL/PadR/PadC, cValToChar,
// Val, Round, NoRound, Int, aritmética de 15 dígitos e comparação com
// tolerância. Cada testdata/protheus_fmt/fmtN.prw tem os casos; fmtN.ptc é a
// saída do Protheus para os mesmos casos, linha a linha.
//
// Ficam de fora, de propósito, os casos que dependem de coisa que o X-Polio
// não reproduz: datas (formato configurável), @C/@X (o Protheus devolve 2050
// bytes de lixo), Str de -Inf, IIf com número e a precedência de ^ (no
// Protheus 2^0.5*2^0.5 vale ((2^0.5)*2)^0.5).
func TestProtheusMatrizFormatacao(t *testing.T) {
	fontes, _ := filepath.Glob("testdata/protheus_fmt/*.prw")
	if len(fontes) == 0 {
		t.Fatal("sem fontes em testdata/protheus_fmt")
	}
	for _, f := range fontes {
		f := f
		t.Run(filepath.Base(f), func(t *testing.T) {
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			esperado, err := os.ReadFile(strings.TrimSuffix(f, ".prw") + ".ptc")
			if err != nil {
				t.Fatal(err)
			}
			v := NewVM(compilarPrg(t, string(src)), false)
			var out bytes.Buffer
			v.SetOutputWriter(&out)
			if _, err := v.Run(); err != nil {
				t.Fatalf("erro: %v", err)
			}
			got := strings.Split(strings.TrimSpace(out.String()), "\n")
			want := strings.Split(strings.TrimSpace(string(esperado)), "\n")
			if len(got) != len(want) {
				t.Errorf("linhas: %d, esperado %d", len(got), len(want))
			}
			ruins := 0
			for i := 0; i < len(got) && i < len(want); i++ {
				g := strings.TrimRight(got[i], " \r")
				w := strings.TrimRight(want[i], " \r")
				if g != w {
					t.Errorf("caso %d:\n  X-Polio  %s\n  Protheus %s", i+1, g, w)
					if ruins++; ruins > 40 {
						return
					}
				}
			}
		})
	}
}
