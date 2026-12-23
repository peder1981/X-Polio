package parser

import (
	"strings"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

// DSL de XML (xmlxfun.ch), de portal (apwebex.ch) e de árvore (dbtree.ch),
// traduzida como os #xcommand oficiais mandam (leva 8, frente A3). Antes o
// parser consumia a sintaxe e descartava tudo.

// listaTextos: `a, b:c, ...` do marcador <"x"> do pré-processador — cada item
// vira o texto como foi escrito.
func (p *Parser) listaTextos(verbo lexer.Token, para func(lexer.Token) bool) []ast.Expression {
	var out []ast.Expression
	for !fimLinha(p.peek(), verbo) && !para(p.peek()) {
		ini := p.pos
		for !fimLinha(p.peek(), verbo) && p.peek().Type != lexer.TOKEN_COMMA && !para(p.peek()) {
			p.advance()
		}
		var sb strings.Builder
		for i, t := range p.tokens[ini:p.pos] {
			if i > 0 {
				sb.WriteString(strings.Trim(t.Pre, " \t"))
			}
			sb.WriteString(t.Value)
		}
		out = append(out, &ast.StringLit{Loc: p.posFromToken(p.tokens[ini]), Value: sb.String()})
		if p.peek().Type == lexer.TOKEN_COMMA {
			p.advance()
		}
	}
	return out
}

func (p *Parser) atribui(loc ast.Position, alvo, val ast.Expression) ast.Statement {
	return &ast.ExprStmt{Loc: loc, Expr: &ast.AssignExpr{Loc: loc, Target: alvo, Value: val}}
}

// parseDslA3: ok=false deixa o statement seguir o caminho normal.
func (p *Parser) parseDslA3(tok lexer.Token) (ast.Statement, bool, error) {
	loc := p.posFromToken(tok)
	switch {
	// CREATE oXml XMLSTRING|XMLFILE c [ONLYFIRSTNODE] [SETASARRAY a,...] [OPTIONAL b,...]
	//   → oXml := XMLStr|XMLFile(c, {"a",...}, {"b",...}, lOnlyFirst)
	case p.isWord(tok, "CREATE") && (p.toOuFromAdiante(tok, "XMLSTRING") || p.toOuFromAdiante(tok, "XMLFILE")):
		p.advance()
		alvo, err := p.parsePostfix()
		if err != nil {
			return nil, true, err
		}
		fn := "XMLSTR"
		if p.isWord(p.advance(), "XMLFILE") {
			fn = "XMLFILE"
		}
		fonte, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		var asArr, opc []ast.Expression
		so := false
		clausula := func(t lexer.Token) bool {
			return p.isWord(t, "SETASARRAY") || p.isWord(t, "OPTIONAL") || p.isWord(t, "ONLYFIRSTNODE")
		}
		for !fimLinha(p.peek(), tok) {
			c := p.advance()
			switch {
			case p.isWord(c, "ONLYFIRSTNODE"):
				so = true
			case p.isWord(c, "SETASARRAY"):
				asArr = append(asArr, p.listaTextos(tok, clausula)...)
			case p.isWord(c, "OPTIONAL"):
				opc = append(opc, p.listaTextos(tok, clausula)...)
			default:
				return nil, true, p.erroComando(tok, c)
			}
		}
		call := p.callExpr(loc, fn, fonte, &ast.ArrayLit{Loc: loc, Elements: asArr},
			&ast.ArrayLit{Loc: loc, Elements: opc}, &ast.BoolLit{Loc: loc, Value: so})
		return p.atribui(loc, alvo, call), true, nil

	// SAVE oXml XMLSTRING cVar [NEWLINE] → cVar := XMLSaveStr(oXml[, .T.])
	// SAVE oXml XMLFILE cArq [NEWLINE]  → XMLSaveFil(oXml, cArq[, .T.])
	case p.isWord(tok, "SAVE") && (p.toOuFromAdiante(tok, "XMLSTRING") || p.toOuFromAdiante(tok, "XMLFILE")):
		p.advance()
		obj, err := p.parsePostfix()
		if err != nil {
			return nil, true, err
		}
		arquivo := p.isWord(p.advance(), "XMLFILE")
		var dest ast.Expression
		if arquivo {
			dest, err = p.parseOr()
		} else {
			dest, err = p.parsePostfix()
		}
		if err != nil {
			return nil, true, err
		}
		var extra []ast.Expression
		if p.isWord(p.peek(), "NEWLINE") && !fimLinha(p.peek(), tok) {
			p.advance()
			extra = append(extra, &ast.BoolLit{Loc: loc, Value: true})
		}
		if arquivo {
			return p.chamada(loc, "XMLSAVEFIL", append([]ast.Expression{obj, dest}, extra...)...), true, nil
		}
		return p.atribui(loc, dest, p.callExpr(loc, "XMLSAVESTR", append([]ast.Expression{obj}, extra...)...)), true, nil

	// ADDITEM oWhere TAG cTag ON oXml [ASARRAY] [TEXT cText]
	case p.isWord(tok, "ADDITEM") && p.toOuFromAdiante(tok, "TAG"):
		p.advance()
		onde, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		var tag, xml, texto ast.Expression
		arrayL := false
		for !fimLinha(p.peek(), tok) {
			c := p.advance()
			switch {
			case p.isWord(c, "TAG"):
				tag, err = p.parseOr()
			case p.isWord(c, "ON"):
				xml, err = p.parseOr()
			case p.isWord(c, "ASARRAY"):
				arrayL = true
			case p.isWord(c, "TEXT"):
				texto, err = p.parseOr()
			default:
				return nil, true, p.erroComando(tok, c)
			}
			if err != nil {
				return nil, true, err
			}
		}
		return p.chamada(loc, "XMLADDITEM", onde, p.opcional(tag, loc), p.opcional(xml, loc),
			&ast.BoolLit{Loc: loc, Value: arrayL}, p.opcional(texto, loc)), true, nil

	// ADDNODE oWhere NODE cNode ON oXml [SETASARRAY a,...]
	case p.isWord(tok, "ADDNODE"):
		p.advance()
		onde, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		var no, xml ast.Expression
		var filhos []ast.Expression
		for !fimLinha(p.peek(), tok) {
			c := p.advance()
			switch {
			case p.isWord(c, "NODE"):
				no, err = p.parseOr()
			case p.isWord(c, "ON"):
				xml, err = p.parseOr()
			case p.isWord(c, "SETASARRAY"):
				filhos = p.listaTextos(tok, func(lexer.Token) bool { return false })
			default:
				return nil, true, p.erroComando(tok, c)
			}
			if err != nil {
				return nil, true, err
			}
		}
		return p.chamada(loc, "XMLADDNODE", onde, p.opcional(no, loc), p.opcional(xml, loc),
			&ast.ArrayLit{Loc: loc, Elements: filhos}), true, nil

	// DELETENODE cNode ON oXml → XMLDltNode(cNode, @oXml)
	case p.isWord(tok, "DELETENODE"):
		p.advance()
		no, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		if !p.isWord(p.peek(), "ON") {
			return nil, true, p.erroComando(tok, p.peek())
		}
		p.advance()
		nomeTok, err := p.expectName()
		if err != nil {
			return nil, true, err
		}
		return p.chamada(loc, "XMLDLTNODE", no, &ast.RefArg{Loc: loc, Name: nomeTok.Value}), true, nil

	// WEB EXTENDED INIT cHtml [START cFn] ... WEB EXTENDED END
	//   → If APWExInit(@cHtml, cFn) ... EndIf
	case p.isWord(tok, "WEB") && p.isWord(p.peekAt(1), "EXTENDED") && p.isWord(p.peekAt(2), "INIT"):
		p.advance()
		p.advance()
		p.advance()
		nomeTok, err := p.expectName()
		if err != nil {
			return nil, true, err
		}
		var ini ast.Expression = p.nilLit(loc)
		if p.isWord(p.peek(), "START") && !fimLinha(p.peek(), tok) {
			p.advance()
			if ini, err = p.parseOr(); err != nil {
				return nil, true, err
			}
		}
		st := &ast.IfStmt{Loc: loc, Condition: p.callExpr(loc, "APWEXINIT", &ast.RefArg{Loc: loc, Name: nomeTok.Value}, ini)}
		for {
			t := p.peek()
			if t.Type == lexer.TOKEN_EOF || p.isFunctionBoundary(t) {
				return nil, true, p.erroComando(tok, t)
			}
			if p.isWord(t, "WEB") && p.isWord(p.peekAt(1), "EXTENDED") && p.isKeyword(p.peekAt(2), "END") {
				p.advance()
				p.advance()
				p.advance()
				return st, true, nil
			}
			s, err := p.parseStatement()
			if err != nil {
				return nil, true, err
			}
			if s != nil {
				st.ThenBody = append(st.ThenBody, s)
			}
		}
	}
	return nil, false, nil
}
