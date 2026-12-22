package compiler_test

import (
	"testing"

	"github.com/advpl/compiler/pkg/compiler"
)

// `ALIAS->(campo) := v` é atribuição ao campo da área; antes o compilador
// recusava ("unsupported assignment target: *ast.AreaExpr").
func TestAtribuicaoEmExpressaoDeArea(t *testing.T) {
	fontes := map[string]string{
		"campo direto":        "User Function A()\nSE2->(E2_XSTATUS) := \"1\"\nReturn\n",
		"alias dinamico":      "User Function A()\nLocal cAl := \"SE2\"\n(cAl)->(E2_XSTATUS) := \"1\"\nReturn\n",
		"campo por macro":     "User Function A()\nLocal cCmp := \"E2_XSTATUS\"\nSE2->(&cCmp) := \"1\"\nReturn\n",
		"campo por macro (e)": "User Function A()\nLocal cCmp := \"E2_XSTATUS\"\nSE2->( &( \"E2_\"+cCmp ) ) := \"1\"\nReturn\n",
		"variavel local":      "User Function A()\nLocal x := 1\nSE2->(x) := 2\nReturn x\n",
		"elemento de array":   "User Function A()\nLocal a := {1}\nSE2->(a[1]) := 2\nReturn\n",
		"valor de outra area": "User Function A()\nSB1->(&(\"B1_X\")) := SB2->(&(\"B2_X\"))\nReturn\n",
	}
	for nome, src := range fontes {
		prog := parseProjeto(t, "t.prw", src)
		if _, err := compiler.Compile(prog); err != nil {
			t.Errorf("%s: %v", nome, err)
		}
	}
}

// A variável local vence o campo de mesmo nome dentro de `ALIAS->(x) := v`.
func TestAtribuicaoEmAreaVariavelLocal(t *testing.T) {
	src := "User Function A()\nLocal x := 1\nSE2->(x) := 7\nReturn x\n"
	bc, err := compiler.Compile(parseProjeto(t, "t.prw", src))
	if err != nil {
		t.Fatal(err)
	}
	if got := rodaFuncao(t, bc, "A"); got != "7" {
		t.Errorf("x = %q, queria 7", got)
	}
}
