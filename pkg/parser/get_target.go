package parser

import (
	"strings"

	"github.com/advpl/compiler/pkg/ast"
)

// getTargetSrc devolve o texto do alvo de um `@ GET/MSGET` que não é uma
// variável simples: M->CAMPO, ALIAS->CAMPO, aCols[n][2]. Vazio quando a
// expressão não é um alvo gravável conhecido.
func getTargetSrc(e ast.Expression) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.FieldAccess:
		if x.Alias != "" && x.AliasExpr == nil && x.FieldExpr == nil {
			return x.Alias + "->" + x.Field
		}
	case *ast.ArrayAccess:
		base, idx := getTargetSrc(x.Array), getIndexSrc(x.Index)
		if base != "" && idx != "" {
			return base + "[" + idx + "]"
		}
	}
	return ""
}

func getIndexSrc(e ast.Expression) string {
	switch x := e.(type) {
	case *ast.NumberLit:
		if x.Str != "" {
			return x.Str
		}
	case *ast.Ident:
		return x.Name
	case *ast.BinaryOp:
		l, r := getIndexSrc(x.Left), getIndexSrc(x.Right)
		if l != "" && r != "" {
			return strings.TrimSpace(l + x.Op + r)
		}
	case *ast.FieldAccess:
		return getTargetSrc(x)
	}
	return ""
}
