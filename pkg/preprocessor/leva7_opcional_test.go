package preprocessor

import (
	"strings"
	"testing"
)

// Marcador seguido só de opcional dentro de um grupo (`COLOR <nCor> [,<nCorBack>]`)
// tem de parar também nos literais que vêm depois do grupo (SIZE, OBJECT):
// antes `CLR_RED SIZE 060,020` inteiro virava <nCor>.
func TestMarcadorEmGrupoParaNoLiteralSeguinte(t *testing.T) {
	cabeca := `#Command @ <r>,<c> MEUSAY <cSay> [COLOR <nCor> [,<nBack>] ] [SIZE <w> [,<h>] ] [OBJECT <o>] => [ <o> := ] MySay(<r>,<c>,<cSay>,[<nCor>],[<nBack>],[<w>],[<h>])

Function Test()
`
	casos := map[string]string{
		`@ 1,2 MEUSAY "x" Object oS Color CLR_RED SIZE 60,20`: `MySay(1,2,"x",CLR_RED,,60,20)`,
		`@ 1,2 MEUSAY "x" Color CLR_RED SIZE 60,20 Object oS`: `MySay(1,2,"x",CLR_RED,,60,20)`,
		`@ 1,2 MEUSAY "x" Color CLR_RED,CLR_BLUE SIZE 60,20`:  `MySay(1,2,"x",CLR_RED,CLR_BLUE,60,20)`,
		`@ 1,2 MEUSAY "x" Color CLR_RED Object oS`:            `MySay(1,2,"x",CLR_RED,,,)`,
	}
	for linha, quer := range casos {
		out, err := NewPreprocessor(nil).Process(cabeca+linha+"\nReturn\n", "t.prw")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, quer) {
			t.Errorf("%s\n quer %s\n obtido:\n%s", linha, quer, out)
		}
	}
}
