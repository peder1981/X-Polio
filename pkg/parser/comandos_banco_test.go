package parser

import (
	"testing"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

// Cada comando de banco/ambiente vira uma chamada cujo nome consta nas listas
// NomesComandosBanco/NomesSetBanco (que a VM precisa implementar).
func TestComandosBancoGeramNomesDaLista(t *testing.T) {
	casos := map[string]string{
		"REPLACE_FIELDS":    "REPLACE A WITH 1, B WITH 2 ALL FOR C > 1",
		"COUNT_RECORDS":     "COUNT TO n FOR A > 1",
		"SUM_RECORDS":       "SUM A TO n",
		"AVERAGE_RECORDS":   "AVERAGE A TO n",
		"DELETE_RECORD":     "DELETE ALL FOR A > 1",
		"RECALL_RECORD":     "RECALL ALL",
		"LOCATE_RECORD":     "LOCATE FOR A > 1",
		"CONTINUE_RECORD":   "CONTINUE",
		"INDEX_ON":          "INDEX ON A+B TO arq",
		"APPEND_FROM":       `APPEND FROM "x" FOR A > 1`,
		"COPY_TO":           `COPY TO "x" SDF`,
		"COPY_TO_MEMORY":    `COPY "A" TO MEMORY`,
		"COPY_FILE":         `COPY FILE "a" TO "b"`,
		"DELETE_FILE":       `DELETE FILE "a"`,
		"USE_AREA":          `USE X ALIAS Y NEW`,
		"STORE_VARS":        "STORE 1 TO a, b",
		"RELEASE_VARS":      "RELEASE OBJECT a",
		"DECLARE_MACRO_VAR": `Private &("a") := 1`,
		"PARAM_TYPE":        "PARAMTYPE 1 VAR a AS Numeric",
		"CREATE_SCOPE":      "CREATE SCOPE s FOR A > 1",
		"RESET_ENVIRONMENT": "RESET ENVIRONMENT",
		"SET_FILTER":        "SET FILTER TO A > 1",
		"SET_DELETED":       "SET DELETED ON",
		"SET_INDEX":         "SET INDEX TO a, b",
		"SET_ORDER":         "SET ORDER TO 1",
		"SET_EXACT":         "SET EXACT ON",
	}
	lista := map[string]bool{}
	for _, n := range append(append([]string{}, NomesComandosBanco...), NomesSetBanco...) {
		lista[n] = true
	}
	for esperado, cmd := range casos {
		src := "User Function T()\n" + cmd + "\nReturn\n"
		toks, err := lexer.Tokenize(src, "t.prw")
		if err != nil {
			t.Fatal(err)
		}
		prog, err := NewParser(toks, "t.prw", nil).Parse()
		if err != nil {
			t.Fatalf("%s: %v", cmd, err)
		}
		var nomes []string
		for _, f := range prog.Functions {
			for _, st := range f.Body {
				if es, ok := st.(*ast.ExprStmt); ok {
					if c, ok := es.Expr.(*ast.CallExpr); ok {
						nomes = append(nomes, c.Name)
					}
				}
			}
		}
		if len(nomes) != 1 || nomes[0] != esperado {
			t.Errorf("%q gerou %v, quero [%s]", cmd, nomes, esperado)
		}
		if !lista[esperado] {
			t.Errorf("%s não está nas listas de nomes sintetizados", esperado)
		}
	}
}
