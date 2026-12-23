package compiler

import (
	"strings"

	"github.com/advpl/compiler/pkg/ast"
)

// bSetGetBloco: bSETGET(x) é resolvido pelo compilador do Protheus como
// {|u| If(PCount()==0, x, x := u)} — o bloco lê x sem argumento e grava x
// com argumento, sobre a própria variável (Local capturada por
// referência, Private, campo, elemento de array ou ::propriedade). As
// cláusulas que o parser junta aos argumentos (MEMO, HSCROLL...) são
// ignoradas. Devolve nil quando a chamada não é bSETGET intrínseco.
func (c *Compiler) bSetGetBloco(e *ast.CallExpr) ast.Expression {
	if !strings.EqualFold(e.Name, "BSETGET") || len(e.Args) == 0 || c.hasFunction(e.Name) {
		return nil
	}
	alvo := e.Args[0]
	switch alvo.(type) {
	case *ast.Ident, *ast.FieldAccess, *ast.ArrayAccess, *ast.PropertyAccess, *ast.SelfRef:
	default:
		return nil
	}
	loc := e.Loc
	const param = "__BSETGETU"
	return &ast.CodeBlock{
		Loc:    loc,
		Params: []string{param},
		Expr: &ast.CallExpr{Loc: loc, Name: "If", Args: []ast.Expression{
			&ast.BinaryOp{Loc: loc, Op: "==", Left: &ast.CallExpr{Loc: loc, Name: "PCount"}, Right: &ast.NumberLit{Loc: loc, Value: 0, Str: "0"}},
			alvo,
			&ast.AssignExpr{Loc: loc, Target: alvo, Value: &ast.Ident{Loc: loc, Name: param}},
		}},
	}
}

// emitLoadSelf carrega o Self. Dentro de bloco de código criado num método,
// o Self é o do método que criou o bloco (capturado como o slot "self" do
// método), não o de quem avalia o bloco — senão ::prop num bloco avaliado
// fora do método (bSETGET(::prop), {|| ::Metodo()} em botão) dava Nil.
func (c *Compiler) emitLoadSelf(line int) {
	if c.currentFunc != nil && c.currentFunc.parent != nil {
		if uidx, ok := c.resolveUpvalue("self"); ok {
			c.emit(OP_LOAD_UPVAL, uidx, 0, "self", line)
			return
		}
	}
	c.emit(OP_LOAD_SELF, 0, 0, "", line)
}
