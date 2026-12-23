package parser

// Leva 8B — comandos `@ l,c <CONTROLE>` que criam um objeto de tela
// (LISTBOX, CHECKBOX, COMBOBOX, RADIO, GROUP, BMPBUTTON, BITMAP, FOLDER...).
//
// Cada comando vira `<objeto> := AT_<VERBO>(l, c, "CLAUSULA", valor, ...)`:
// depois das duas coordenadas só há pares (rótulo, valor), sem ambiguidade.
// A variável de dados (o `VAR`/primeiro argumento) vai como um par de
// blocos "VARGET"/"VARSET" no lugar do `bSETGET(var)` do #xcommand oficial.
// Valores que não são retorno de chamada (VALID/WHEN/ACTION/ON ...) são
// embrulhados em bloco para só serem avaliados pela VM: constantes de cor
// (CLR_*) que o ambiente não define não podem quebrar a criação do controle.

import (
	"strings"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

// atClause é uma cláusula já lida de um comando `@`: o nome (maiúsculo) e os
// valores separados por vírgula.
type atClause struct {
	name string
	vals []ast.Expression
}

// atCtlVerbs são os verbos `@` que criam objetos de tela.
var atCtlVerbs = map[string]bool{
	"LISTBOX": true, "CHECKBOX": true, "COMBOBOX": true, "MSCOMBOBOX": true,
	"COMBOZEUS": true, "RADIO": true, "GROUP": true, "BMPBUTTON": true,
	"BITMAP": true, "JPEG": true, "ICON": true, "FOLDER": true, "TABS": true,
	"MSPANEL": true, "SCROLLBOX": true, "BTNBMP": true, "METER": true,
	"REPOSITORY": true, "BROWSE": true, "MSGRAPHIC": true,
	"SPLITTER": true, "TOOLBOX": true, "WORKTIME": true, "SPINBOX": true,
	"SLIDER": true, "SHORTCUT": true, "SCROLLBAR": true, "OVLBUTTON": true,
	"MULTIBUTTON": true, "HBUTTON": true, "EDITOR": true, "CALENDGRID": true,
	"BTNAUTFMT": true, "ANIMATION": true, "MSGRAPH": true,
}

// atCtlDataVerbs: a primeira expressão depois do verbo é a variável de dados
// (`@ 1,1 CHECKBOX lVar PROMPT "x"`), a não ser que haja `VAR` (aí ela é o objeto).
var atCtlDataVerbs = map[string]bool{
	"CHECKBOX": true, "COMBOBOX": true, "MSCOMBOBOX": true, "COMBOZEUS": true,
	"RADIO": true, "METER": true, "LISTBOX": true,
}

// atCtlCallback: cláusulas cujo valor é um bloco de código (não se avalia).
func atCtlCallback(name string) bool {
	return strings.HasPrefix(name, "ON_") || name == "VALID" || name == "WHEN" || name == "ACTION"
}

// atCtlAssignable diz se a expressão pode ser alvo de `:=`.
func atCtlAssignable(e ast.Expression) bool {
	switch e.(type) {
	case *ast.Ident, *ast.ArrayAccess, *ast.PropertyAccess, *ast.FieldAccess:
		return true
	}
	return false
}

func atCtlLiteral(e ast.Expression) bool {
	switch e.(type) {
	case *ast.NumberLit, *ast.StringLit, *ast.BoolLit, *ast.NilLit:
		return true
	}
	return false
}

// atCtlFinish monta a instrução do controle a partir das cláusulas lidas.
func (p *Parser) atCtlFinish(tok ast.Position, verb string, x, y, main ast.Expression, cls []atClause) ast.Statement {
	var objVar, dataVar ast.Expression
	var out []atClause
	hasVar, isFields, hasList, hasCaption := false, false, false, false
	for _, c := range cls {
		switch c.name {
		case "ITEMS", "PROMPT", "PROMPTS":
			hasList = true
		case "CAPTION":
			hasCaption = true
		}
	}
	for _, c := range cls {
		switch {
		case c.name == "VAR" && verb == "MSPANEL":
			// `@ l,c MSPANEL oPanel VAR cTexto`: aqui VAR é o texto do painel
			out = append(out, atClause{"PROMPT", c.vals})
		case c.name == "VAR":
			hasVar = true
			if len(c.vals) > 0 {
				dataVar = c.vals[0]
			}
		case c.name == "OBJECT":
			if len(c.vals) > 0 {
				objVar = c.vals[0]
			}
		case c.name == "FIELDS":
			isFields = true
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	switch {
	case main == nil:
	case hasVar && (verb == "CHECKBOX" && !hasList && !hasCaption && !atCtlAssignable(main)):
		// forma rwmake: `@ l,c CHECKBOX "texto" VAR lVar [OBJECT oCbx]`
		out = append(out, atClause{"PROMPT", []ast.Expression{main}})
	case hasVar && verb == "RADIO" && !hasList:
		// forma rwmake: `@ l,c RADIO aItens VAR nSel [OBJECT oRdx]`
		out = append(out, atClause{"ITEMS", []ast.Expression{main}})
	case hasVar:
		objVar = main
	case atCtlDataVerbs[verb] && !isFields:
		dataVar = main
	case objVar == nil:
		objVar = main
	}
	if dataVar != nil && (verb == "COMBOBOX" || verb == "MSCOMBOBOX") {
		if nome := getTargetSrc(dataVar); nome != "" {
			out = append(out, atClause{"VARNAME", []ast.Expression{&ast.StringLit{Loc: tok, Value: nome}}})
		}
	}

	args := append([]ast.Expression{x, y}, tagClauses(tok, out)...)
	if dataVar != nil {
		args = append(args, &ast.StringLit{Loc: tok, Value: "VARGET"},
			&ast.CodeBlock{Loc: tok, Expr: dataVar})
		if atCtlAssignable(dataVar) {
			args = append(args, &ast.StringLit{Loc: tok, Value: "VARSET"},
				&ast.CodeBlock{Loc: tok, Params: []string{"__DLGX"},
					Expr: &ast.AssignExpr{Loc: tok, Target: dataVar, Value: &ast.Ident{Loc: tok, Name: "__DLGX"}}})
		}
	}
	call := &ast.CallExpr{Loc: tok, Name: "AT_" + verb, Args: args}
	if objVar != nil && atCtlAssignable(objVar) {
		return &ast.AssignStmt{Loc: tok, Target: objVar, Value: call, Op: ":="}
	}
	return &ast.ExprStmt{Loc: tok, Expr: call}
}

// tagClauses converte cláusulas em pares (rótulo, valor): valor único como
// está, vários valores num array, flag como .T.; o que não é retorno de
// chamada nem constante vai em bloco para a VM avaliar só se precisar.
func tagClauses(tok ast.Position, cls []atClause) []ast.Expression {
	var args []ast.Expression
	for _, c := range cls {
		var val ast.Expression
		switch {
		case len(c.vals) == 0:
			val = &ast.BoolLit{Loc: tok, Value: true}
		case len(c.vals) > 1:
			val = &ast.ArrayLit{Loc: tok, Elements: c.vals}
		default:
			val = c.vals[0]
		}
		if _, ok := val.(*ast.CodeBlock); !ok && !atCtlLiteral(val) && len(c.vals) > 0 {
			val = &ast.CodeBlock{Loc: tok, Expr: val}
		}
		args = append(args, &ast.StringLit{Loc: tok, Value: c.name}, val)
	}
	return args
}

// setKeyStmt: `SET KEY <n> TO <proc>` vira SetKey(n, {|p,l,v| proc(p,l,v)})
// (o #command do Clipper/Protheus); sem `TO <proc>` vira SetKey(n, NIL).
func (p *Parser) setKeyStmt(tok lexer.Token, args []ast.Expression) ast.Statement {
	loc := p.posFromToken(tok)
	call := &ast.CallExpr{Loc: loc, Name: "SETKEY", Args: []ast.Expression{args[0]}}
	if len(args) < 2 {
		call.Args = append(call.Args, &ast.NilLit{Loc: loc})
		return &ast.ExprStmt{Loc: loc, Expr: call}
	}
	params := []ast.Expression{&ast.Ident{Loc: loc, Name: "P"}, &ast.Ident{Loc: loc, Name: "L"}, &ast.Ident{Loc: loc, Name: "V"}}
	var blk ast.Expression
	switch x := args[1].(type) {
	case *ast.CodeBlock:
		blk = x
	case *ast.Ident:
		blk = &ast.CodeBlock{Loc: loc, Params: []string{"P", "L", "V"}, Expr: &ast.CallExpr{Loc: loc, Name: x.Name, Args: params}}
	case *ast.CallExpr:
		blk = &ast.CodeBlock{Loc: loc, Params: []string{"P", "L", "V"}, Expr: &ast.CallExpr{Loc: loc, Name: x.Name, Args: params}}
	default:
		blk = &ast.CodeBlock{Loc: loc, Params: []string{"P", "L", "V"}, Expr: args[1]}
	}
	call.Args = append(call.Args, blk)
	return &ast.ExprStmt{Loc: loc, Expr: call}
}
