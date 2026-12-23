package parser

import (
	"strings"
	"testing"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

func parse8b(t *testing.T, src string) *ast.Program {
	t.Helper()
	toks, err := lexer.Tokenize(src, "t.prw")
	if err != nil {
		t.Fatal(err)
	}
	prog, err := NewParser(toks, "t.prw", nil).Parse()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return prog
}

// LISTBOX ... HEADER "a","b" 50,40 SIZE ...: os números soltos são as larguras
// das colunas (SIZES) e o comando passa a ser aceito (limitação da leva 7).
func TestLeva8bHeaderComNumerosSoltos(t *testing.T) {
	prog := parse8b(t, "User Function T()\nLocal oBrw\n@ 10,10 LISTBOX oBrw FIELDS \"x\",\"y\" HEADER \"a\",\"b\" 50,40 SIZE 100,50 PIXEL\nReturn\n")
	var st *ast.AssignStmt
	for _, s := range prog.Functions[0].Body {
		if a, ok := s.(*ast.AssignStmt); ok {
			st = a
		}
	}
	if st == nil {
		t.Fatal("o LISTBOX não virou atribuição ao objeto")
	}
	call := st.Value.(*ast.CallExpr)
	if call.Name != "AT_LISTBOX" {
		t.Fatalf("nome %q", call.Name)
	}
	var rot []string
	for i := 2; i+1 < len(call.Args); i += 2 {
		rot = append(rot, call.Args[i].(*ast.StringLit).Value)
	}
	if got := strings.Join(rot, ","); got != "FIELDS,HEADER,SIZES,SIZE,PIXEL" {
		t.Fatalf("cláusulas %q", got)
	}
}
