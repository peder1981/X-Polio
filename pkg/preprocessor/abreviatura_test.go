package preprocessor

import (
	"strings"
	"testing"
)

// Clipper/Protheus: palavra de comando abreviada a 4+ letras casa com a
// palavra inteira do padrão (`PICT` == `PICTURE`).
func TestCommandRuleAbreviatura4Letras(t *testing.T) {
	src := `#command @ <r>,<c> MEUGET <v> [PICTURE <pic>] [SIZE <w>] => Get(<r>,<c>,<v>,<pic>,<w>)

Function Test()
@ 1,2 MEUGET cVar PICT "@!" SIZE 10
Return
`
	out, err := NewPreprocessor(nil).Process(src, "t.prw")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `Get(1,2,cVar,"@!",10)`) {
		t.Errorf("PICT não casou com PICTURE:\n%s", out)
	}
}

// #xcommand/#xtranslate casam a palavra exata (só #command/#translate
// aceitam a abreviatura de 4 letras).
func TestXCommandNaoAbrevia(t *testing.T) {
	for _, dir := range []string{"#xcommand", "#xtranslate"} {
		src := dir + ` @ <r>,<c> MEUGET <v> [PICTURE <pic>] [SIZE <w>] => Get(<r>,<c>,<v>,<pic>,<w>)

Function Test()
@ 1,2 MEUGET cVar PICT "@!" SIZE 10
@ 1,2 MEUGET cVar PICTURE "@!" SIZE 10
Return
`
		out, err := NewPreprocessor(nil).Process(src, "t.prw")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out, `Get(1,2,cVar,PICT`) || strings.Count(out, `Get(1,2,cVar,"@!",10)`) != 1 {
			t.Errorf("%s abreviou ou não casou o exato:\n%s", dir, out)
		}
	}
}
