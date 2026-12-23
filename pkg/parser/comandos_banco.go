package parser

import (
	"fmt"
	"strings"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

// NomesComandosBanco lista os nomes de chamada que o parser sintetiza para os
// comandos xBase/AdvPL de banco, arquivo, variável e ambiente. A VM precisa
// ter uma função nativa para cada um (teste em pkg/vm); o teste do parser
// garante que esta lista acompanha o que ele gera. Os comandos de tela (AT_*,
// DIALOG, SET_KEY...) não entram aqui.
var NomesComandosBanco = []string{
	"REPLACE_FIELDS", "COUNT_RECORDS", "SUM_RECORDS", "AVERAGE_RECORDS",
	"DELETE_RECORD", "RECALL_RECORD", "LOCATE_RECORD", "CONTINUE_RECORD",
	"INDEX_ON", "APPEND_FROM", "COPY_TO", "COPY_TO_MEMORY", "COPY_FILE", "DELETE_FILE", "RENAME_FILE",
	"USE_AREA", "STORE_VARS", "STORE_MACRO", "RELEASE_VARS", "DECLARE_MACRO_VAR",
	"PARAM_TYPE", "CREATE_SCOPE", "RESET_ENVIRONMENT",
}

// NomesSetBanco: opções de `SET <opção> ...` (nome de chamada SET_<opção>)
// de banco e de ambiente. As de tela (SET KEY, COLOR, CURSOR, MESSAGE,
// RESOURCES) são tratadas pela frente de interface.
var NomesSetBanco = []string{
	"SET_FILTER", "SET_DELETED", "SET_DELETE", "SET_DELE", "SET_INDEX", "SET_ORDER",
	"SET_EXACT", "SET_FIXED", "SET_DECIMALS", "SET_EPOCH", "SET_SOFTSEEK",
	"SET_DEFAULT", "SET_PATH", "SET_EXCLUSIVE", "SET_UNIQUE",
	"SET_CENTURY", "SET_DATE", "SET_DEVICE", "SET_PRINTER", "SET_PRINT",
	"SET_CONSOLE", "SET_ALTERNATE", "SET_EXTRA", "SET_BELL", "SET_CONFIRM",
	"SET_ESCAPE", "SET_INTENSITY", "SET_SCOREBOARD", "SET_WRAP", "SET_TYPEAHEAD",
	"SET_MARGIN", "SET_FUNCTION", "SET_CANCEL", "SET_AUTOPEN", "SET_AUTORDER",
	"SET_AUTOSHARE",
}

// escopoDB: cláusulas de escopo do Clipper (ALL, REST, NEXT n, RECORD n,
// FOR cond, WHILE cond) de um comando que percorre registros.
type escopoDB struct {
	forC, whileC, next, record ast.Expression
	rest, all                  bool
}

func (p *Parser) nilLit(loc ast.Position) ast.Expression { return &ast.NilLit{Loc: loc} }

// blocoDe embrulha a expressão em {|| expr }, como o #command do std.ch faz
// com as cláusulas FOR/WHILE/WITH (avaliadas por registro, não na chamada).
func (p *Parser) blocoDe(e ast.Expression, loc ast.Position) ast.Expression {
	if e == nil {
		return p.nilLit(loc)
	}
	return &ast.CodeBlock{Loc: loc, Expr: e}
}

// setterDe: {|__X| alvo := __X } — atribui a variável/campo/propriedade
// de destino de um comando (COUNT TO, STORE TO...).
func (p *Parser) setterDe(alvo ast.Expression, loc ast.Position) ast.Expression {
	return &ast.CodeBlock{Loc: loc, Params: []string{"__X"},
		Expr: &ast.AssignExpr{Loc: loc, Target: alvo, Value: &ast.Ident{Loc: loc, Name: "__X"}}}
}

// escopoClausula consome UMA cláusula de escopo na mesma linha do token
// anterior; devolve false quando o token atual não é cláusula.
func (p *Parser) escopoClausula(e *escopoDB) (bool, error) {
	cur := p.peek()
	if p.pos == 0 || p.tokens[p.pos-1].Line != cur.Line {
		return false, nil
	}
	switch {
	case p.isWord(cur, "ALL"):
		p.advance()
		e.all = true
	case p.isWord(cur, "REST"):
		p.advance()
		e.rest = true
	case p.isWord(cur, "NEXT"), p.isWord(cur, "RECORD"), p.isWord(cur, "FOR"), p.isWord(cur, "WHILE"):
		p.advance()
		val, err := p.parseOr()
		if err != nil {
			return false, err
		}
		switch strings.ToUpper(cur.Value) {
		case "NEXT":
			e.next = val
		case "RECORD":
			e.record = val
		case "FOR":
			e.forC = val
		default:
			e.whileC = val
		}
	default:
		return false, nil
	}
	return true, nil
}

// escopoExpr: {bFor, bWhile, nNext, nRecord, lRest, lAll} — Nil nos ausentes.
func (p *Parser) escopoExpr(e *escopoDB, loc ast.Position) ast.Expression {
	opt := func(x ast.Expression) ast.Expression {
		if x == nil {
			return p.nilLit(loc)
		}
		return x
	}
	return &ast.ArrayLit{Loc: loc, Elements: []ast.Expression{
		p.blocoDe(e.forC, loc), p.blocoDe(e.whileC, loc), opt(e.next), opt(e.record),
		&ast.BoolLit{Loc: loc, Value: e.rest}, &ast.BoolLit{Loc: loc, Value: e.all},
	}}
}

// parseEscopoTodo consome todas as cláusulas de escopo seguidas.
func (p *Parser) parseEscopoTodo() (*escopoDB, error) {
	e := &escopoDB{}
	for {
		ok, err := p.escopoClausula(e)
		if err != nil {
			return nil, err
		}
		if !ok {
			return e, nil
		}
	}
}

// nomeOuExpr: o argumento "<(x)>" do std.ch — nome solto vira texto, texto
// entre aspas, parênteses ou macro valem como expressão.
func (p *Parser) nomeOuExpr() (ast.Expression, error) {
	if e, ok := p.macroComoTexto(); ok {
		return e, nil
	}
	t := p.peek()
	if (t.Type == lexer.TOKEN_IDENT || t.Type == lexer.TOKEN_KEYWORD) && p.peek().Line == p.tokens[p.pos-1].Line {
		n := p.peekAt(1)
		if n.Type != lexer.TOKEN_LPAREN && n.Type != lexer.TOKEN_COLON && n.Type != lexer.TOKEN_LBRACKET &&
			n.Type != lexer.TOKEN_ARROW && n.Type != lexer.TOKEN_DOT {
			p.advance()
			return &ast.StringLit{Loc: p.posFromToken(t), Value: t.Value}, nil
		}
	}
	return p.parseOr()
}

// listaNomes: `a, b, c` de campos/arquivos — nome solto vira texto.
func (p *Parser) listaNomes() ([]ast.Expression, error) {
	var out []ast.Expression
	for {
		e, err := p.nomeOuExpr()
		if err != nil {
			return nil, err
		}
		if f, ok := e.(*ast.FieldAccess); ok && f.Field != "" {
			e = &ast.StringLit{Loc: f.Loc, Value: f.Field}
		}
		out = append(out, e)
		if p.peek().Type != lexer.TOKEN_COMMA {
			return out, nil
		}
		p.advance()
	}
}

// parseReplaceCmd: `REPLACE c1 WITH v1 [, c2 WITH v2 ...] [escopo]` →
// REPLACE_FIELDS({{alias, "CAMPO", {|| v}, setter}, ...}, escopo).
func (p *Parser) parseReplaceCmd() (ast.Statement, error) {
	rTok := p.advance()
	loc := p.posFromToken(rTok)
	var itens []ast.Expression
	for {
		alvo, err := p.parsePostfix()
		if err != nil {
			return nil, err
		}
		if !p.isWord(p.peek(), "WITH") {
			break
		}
		p.advance()
		// parseAssignRHS: `WITH x := expr` (atribuição como valor) é idioma real
		val, err := p.parseAssignRHS()
		if err != nil {
			return nil, err
		}
		alias, campo, setter := p.nilLit(loc), "", p.nilLit(loc)
		var campoExpr ast.Expression // `REPLACE (cAlias)->&(cCpo) WITH v`
		switch a := alvo.(type) {
		case *ast.Ident:
			campo = a.Name
		case *ast.FieldAccess:
			switch {
			case a.FieldExpr != nil && !isMemvarAlias(a.Alias):
				campoExpr = a.FieldExpr
				if a.AliasExpr != nil {
					alias = a.AliasExpr
				} else if a.Alias != "" {
					alias = &ast.StringLit{Loc: loc, Value: a.Alias}
				}
			case isMemvarAlias(a.Alias):
				setter = p.setterDe(alvo, loc)
			case a.AliasExpr != nil:
				alias, campo = a.AliasExpr, a.Field
			default:
				if a.Alias != "" {
					alias = &ast.StringLit{Loc: loc, Value: a.Alias}
				}
				campo = a.Field
			}
		default:
			setter = p.setterDe(alvo, loc)
		}
		if campoExpr == nil {
			campoExpr = &ast.StringLit{Loc: loc, Value: campo}
		}
		itens = append(itens, &ast.ArrayLit{Loc: loc, Elements: []ast.Expression{
			alias, campoExpr, p.blocoDe(val, loc), setter}})
		if p.peek().Type != lexer.TOKEN_COMMA {
			break
		}
		p.advance()
	}
	esc, err := p.parseEscopoTodo()
	if err != nil {
		return nil, err
	}
	call := &ast.CallExpr{Loc: loc, Name: "REPLACE_FIELDS",
		Args: []ast.Expression{&ast.ArrayLit{Loc: loc, Elements: itens}, p.escopoExpr(esc, loc)}}
	return &ast.ExprStmt{Loc: loc, Expr: call}, nil
}

func isMemvarAlias(a string) bool { return strings.EqualFold(a, "M") || strings.EqualFold(a, "MEMVAR") }

// parseStoreTo: `STORE <expr> TO v1, v2` → STORE_VARS(valor, {setter1, ...}).
func (p *Parser) parseStoreTo() (ast.Statement, error) {
	stTok := p.advance()
	loc := p.posFromToken(stTok)
	val, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	var setters []ast.Expression
	if p.isKeyword(p.peek(), "TO") {
		p.advance()
		for {
			alvo, err := p.parsePostfix()
			if err != nil {
				return nil, err
			}
			setters = append(setters, p.setterDe(alvo, loc))
			if p.peek().Type != lexer.TOKEN_COMMA {
				break
			}
			p.advance()
		}
	}
	call := &ast.CallExpr{Loc: loc, Name: "STORE_VARS",
		Args: []ast.Expression{val, &ast.ArrayLit{Loc: loc, Elements: setters}}}
	return &ast.ExprStmt{Loc: loc, Expr: call}, nil
}

// parseAgregado: COUNT/SUM/AVERAGE → COUNT_RECORDS(escopo, {setters}) /
// SUM_RECORDS|AVERAGE_RECORDS(escopo, {blocos}, {setters}).
func (p *Parser) parseAgregado(aggTok lexer.Token) (ast.Statement, error) {
	loc := p.posFromToken(aggTok)
	nome := strings.ToUpper(aggTok.Value)
	var exprs, setters []ast.Expression
	if nome != "COUNT" && !p.isKeyword(p.peek(), "TO") {
		vals, err := p.parseCommaValues()
		if err != nil {
			return nil, err
		}
		for _, v := range vals {
			exprs = append(exprs, p.blocoDe(v, loc))
		}
	}
	esc := &escopoDB{}
	for {
		if p.isKeyword(p.peek(), "TO") {
			p.advance()
			for {
				// alvo pode ser expressão (`self:nTotReg`), não só nome
				alvo, err := p.parsePostfix()
				if err != nil {
					return nil, err
				}
				setters = append(setters, p.setterDe(alvo, loc))
				if p.peek().Type != lexer.TOKEN_COMMA {
					break
				}
				p.advance()
			}
			continue
		}
		ok, err := p.escopoClausula(esc)
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
	}
	args := []ast.Expression{p.escopoExpr(esc, loc)}
	if nome != "COUNT" {
		args = append(args, &ast.ArrayLit{Loc: loc, Elements: exprs})
	}
	args = append(args, &ast.ArrayLit{Loc: loc, Elements: setters})
	return &ast.ExprStmt{Loc: loc, Expr: &ast.CallExpr{Loc: loc, Name: nome + "_RECORDS", Args: args}}, nil
}

// parseComandoBanco trata comandos que não tinham tratamento: USE,
// RECALL e CONTINUE. ok=false deixa o statement seguir o caminho normal.
func (p *Parser) parseComandoBanco(tok lexer.Token) (ast.Statement, bool, error) {
	loc := p.posFromToken(tok)
	proximaLinha := func() bool {
		n := p.peekAt(1)
		return n.Type == lexer.TOKEN_EOF || n.Line != tok.Line || n.Type == lexer.TOKEN_SEMICOLON
	}
	switch {
	case p.isAbrev(tok, "CONTINUE") && proximaLinha():
		p.advance()
		return &ast.ExprStmt{Loc: loc, Expr: &ast.CallExpr{Loc: loc, Name: "CONTINUE_RECORD"}}, true, nil
	case p.isAbrev(tok, "RECALL") && p.usoComoComando(tok):
		n := p.peekAt(1)
		escopo := n.Line == tok.Line && (p.isWord(n, "ALL") || p.isWord(n, "REST") || p.isWord(n, "NEXT") ||
			p.isWord(n, "RECORD") || p.isWord(n, "FOR") || p.isWord(n, "WHILE"))
		if !escopo && !proximaLinha() {
			return nil, false, nil
		}
		p.advance()
		esc, err := p.parseEscopoTodo()
		if err != nil {
			return nil, true, err
		}
		return &ast.ExprStmt{Loc: loc, Expr: &ast.CallExpr{Loc: loc, Name: "RECALL_RECORD",
			Args: []ast.Expression{p.escopoExpr(esc, loc)}}}, true, nil
	case p.isWord(tok, "ERASE") && p.arquivoAdiante(tok):
		p.advance()
		a, err := p.nomeOuExpr()
		if err != nil {
			return nil, true, err
		}
		return &ast.ExprStmt{Loc: loc, Expr: &ast.CallExpr{Loc: loc, Name: "DELETE_FILE", Args: []ast.Expression{a}}}, true, nil
	case p.isWord(tok, "RENAME") && p.arquivoAdiante(tok) && p.toAdiante(tok):
		p.advance()
		a, err := p.nomeOuExpr()
		if err != nil {
			return nil, true, err
		}
		if !p.isKeyword(p.peek(), "TO") {
			return nil, true, fmt.Errorf("esperado TO no RENAME em %s:%d", tok.FileName, tok.Line)
		}
		p.advance()
		b, err := p.nomeOuExpr()
		if err != nil {
			return nil, true, err
		}
		return &ast.ExprStmt{Loc: loc, Expr: &ast.CallExpr{Loc: loc, Name: "RENAME_FILE", Args: []ast.Expression{a, b}}}, true, nil
	case p.isWord(tok, "USE") && p.useCommand(tok):
		st, err := p.parseUse()
		return st, true, err
	}
	return p.parseComandoStd(tok)
}

// useCommand: `USE` abre/fecha área quando sozinho na linha ou seguido de um
// arquivo/cláusula na mesma linha; `Use(...)`/`Use := ...` ficam como código.
func (p *Parser) useCommand(tok lexer.Token) bool {
	n := p.peekAt(1)
	if n.Type == lexer.TOKEN_EOF || n.Line != tok.Line || n.Type == lexer.TOKEN_SEMICOLON {
		return true
	}
	switch n.Type {
	case lexer.TOKEN_IDENT, lexer.TOKEN_KEYWORD, lexer.TOKEN_STRING, lexer.TOKEN_AMPERSAND:
		return true
	case lexer.TOKEN_LPAREN:
		for i := 2; i < 40; i++ {
			t := p.peekAt(i)
			if t.Type == lexer.TOKEN_EOF || t.Line != tok.Line {
				return false
			}
			for _, w := range []string{"ALIAS", "NEW", "SHARED", "EXCLUSIVE", "VIA", "READONLY", "INDEX"} {
				if p.isWord(t, w) {
					return true
				}
			}
		}
	}
	return false
}

// parseUse: `USE [<arq>] [VIA <rdd>] [ALIAS <a>] [NEW] [EXCLUSIVE|SHARED]
// [READONLY] [INDEX <i1>[, ...]]` → USE_AREA(arq, alias, via, lNew, lShared,
// lReadonly, {indices}); sem arquivo fecha a área corrente.
func (p *Parser) parseUse() (ast.Statement, error) {
	tok := p.advance()
	loc := p.posFromToken(tok)
	nulo := func() ast.Expression { return p.nilLit(loc) }
	arq, alias, via, novo, shared, ro := nulo(), nulo(), nulo(), ast.Expression(&ast.BoolLit{Loc: loc}), nulo(), ast.Expression(&ast.BoolLit{Loc: loc})
	var idx []ast.Expression
	linha := func() bool { return p.peek().Line == tok.Line && p.peek().Type != lexer.TOKEN_EOF }
	clausa := func(t lexer.Token) bool {
		for _, w := range []string{"ALIAS", "NEW", "SHARED", "EXCLUSIVE", "VIA", "READONLY", "INDEX"} {
			if p.isWord(t, w) {
				return true
			}
		}
		return false
	}
	if linha() && !clausa(p.peek()) {
		e, err := p.nomeOuExpr()
		if err != nil {
			return nil, err
		}
		arq = e
	}
	for linha() {
		cur := p.peek()
		switch {
		case p.isWord(cur, "NEW"):
			p.advance()
			novo = &ast.BoolLit{Loc: loc, Value: true}
		case p.isWord(cur, "SHARED"):
			p.advance()
			shared = &ast.BoolLit{Loc: loc, Value: true}
		case p.isWord(cur, "EXCLUSIVE"):
			p.advance()
			shared = &ast.BoolLit{Loc: loc, Value: false}
		case p.isWord(cur, "READONLY"):
			p.advance()
			ro = &ast.BoolLit{Loc: loc, Value: true}
		case p.isWord(cur, "ALIAS"), p.isWord(cur, "VIA"):
			p.advance()
			e, err := p.nomeOuExpr()
			if err != nil {
				return nil, err
			}
			if strings.EqualFold(cur.Value, "ALIAS") {
				alias = e
			} else {
				via = e
			}
		case p.isWord(cur, "INDEX"):
			p.advance()
			l, err := p.listaNomes()
			if err != nil {
				return nil, err
			}
			idx = append(idx, l...)
		default:
			goto fim
		}
	}
fim:
	call := &ast.CallExpr{Loc: loc, Name: "USE_AREA",
		Args: []ast.Expression{arq, alias, via, novo, shared, ro, &ast.ArrayLit{Loc: loc, Elements: idx}}}
	return &ast.ExprStmt{Loc: loc, Expr: call}, nil
}

// parseSetFilter: `SET FILTER TO <cond>` → SET_FILTER({|| cond}, "COND");
// sem condição limpa o filtro (SET_FILTER()).
func (p *Parser) parseSetFilter(setTok lexer.Token) (ast.Statement, error) {
	loc := p.posFromToken(setTok)
	toTok := p.advance() // TO
	call := &ast.CallExpr{Loc: loc, Name: "SET_FILTER"}
	n := p.peek()
	tem := false
	if n.Line == toTok.Line {
		switch n.Type {
		case lexer.TOKEN_STRING, lexer.TOKEN_NUMBER, lexer.TOKEN_LPAREN, lexer.TOKEN_LBRACE, lexer.TOKEN_AMPERSAND:
			tem = true
		case lexer.TOKEN_IDENT, lexer.TOKEN_KEYWORD:
			// um nome só é condição se não abrir o próximo statement
			// (`Set Filter To` \n `cChave := ...`, outro `SET`...)
			tem = !p.isWord(n, "SET") && p.peekAt(1).Type != lexer.TOKEN_ASSIGN &&
				!((p.peekAt(1).Type == lexer.TOKEN_PLUS || p.peekAt(1).Type == lexer.TOKEN_MINUS ||
					p.peekAt(1).Type == lexer.TOKEN_STAR || p.peekAt(1).Type == lexer.TOKEN_SLASH) &&
					p.peekAt(2).Type == lexer.TOKEN_ASSIGN)
		}
	}
	if tem {
		ini := p.pos
		cond, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		texto := p.fonteBloco(p.tokens[ini:p.pos])
		call.Args = []ast.Expression{p.blocoDe(cond, loc), &ast.StringLit{Loc: loc, Value: texto}}
	}
	return &ast.ExprStmt{Loc: loc, Expr: call}, nil
}

// parseSetIndexOrdem: `SET INDEX TO a, b` / `SET ORDER TO n|TAG x` — nomes
// soltos viram texto, como no std.ch.
func (p *Parser) parseSetIndexOrdem(setTok, nameTok lexer.Token) (ast.Statement, error) {
	loc := p.posFromToken(setTok)
	toTok := p.advance() // TO
	call := &ast.CallExpr{Loc: loc, Name: "SET_" + strings.ToUpper(nameTok.Value)}
	if p.peek().Line == toTok.Line && p.peek().Type != lexer.TOKEN_EOF && !p.isWord(p.peek(), "SET") &&
		p.peekAt(1).Type != lexer.TOKEN_ASSIGN {
		if p.isWord(p.peek(), "TAG") {
			p.advance()
		}
		l, err := p.listaNomes()
		if err != nil {
			return nil, err
		}
		call.Args = l
		// `IN <arquivo>` / `OF <arquivo>` depois do TAG: consumidos
		for p.peek().Line == toTok.Line && (p.isWord(p.peek(), "IN") || p.isWord(p.peek(), "OF")) {
			p.advance()
			if _, err := p.nomeOuExpr(); err != nil {
				return nil, err
			}
		}
	}
	return &ast.ExprStmt{Loc: loc, Expr: call}, nil
}

// parseCallProc: `CALLPROC IN <srv> FUNCTION <f> [PARAMETERS a, b] [RESULT <v>]`
// → srv:CallProc(f, a, b) [atribuído a <v>].
func (p *Parser) parseCallProc() (ast.Statement, error) {
	tok := p.advance() // CALLPROC
	loc := p.posFromToken(tok)
	p.advance() // IN
	srv, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if !p.isWord(p.peek(), "FUNCTION") {
		for p.peek().Type != lexer.TOKEN_EOF && p.peek().Line == tok.Line {
			p.advance()
		}
		return &ast.ExprStmt{Loc: loc, Expr: &ast.NilLit{Loc: loc}}, nil
	}
	p.advance()
	fn, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	args := []ast.Expression{fn}
	if p.isWord(p.peek(), "PARAMETERS") {
		p.advance()
		vals, err := p.parseCommaValues()
		if err != nil {
			return nil, err
		}
		args = append(args, vals...)
	}
	var expr ast.Expression = &ast.MethodCall{Loc: loc, Object: srv, Method: "CallProc", Args: args}
	if p.isWord(p.peek(), "RESULT") {
		p.advance()
		alvo, err := p.parsePostfix()
		if err != nil {
			return nil, err
		}
		expr = &ast.AssignExpr{Loc: loc, Target: alvo, Value: expr}
	}
	return &ast.ExprStmt{Loc: loc, Expr: expr}, nil
}

// releaseCommand: `Release Object|Objects|All ...` ou `Release n1[, n2]`.
func (p *Parser) releaseCommand() bool {
	n := p.peekAt(1)
	if p.isWord(n, "OBJECT") || p.isWord(n, "OBJECTS") || p.isWord(n, "ALL") {
		return true
	}
	if n.Line != p.peek().Line || (n.Type != lexer.TOKEN_IDENT && n.Type != lexer.TOKEN_KEYWORD) {
		return false
	}
	f := p.peekAt(2)
	return f.Type == lexer.TOKEN_COMMA || f.Type == lexer.TOKEN_EOF || f.Line != n.Line || f.Type == lexer.TOKEN_SEMICOLON
}

// parseRelease: RELEASE_VARS("OBJECT"|"VARS"|"ALL", {setters|nomes}, [cMáscara, cModo]).
// OBJECT recebe setters (zeram a variável, local ou não); VARS e ALL operam
// sobre as memvars (Private/Public) pelo nome.
func (p *Parser) parseRelease() (ast.Statement, error) {
	relTok := p.advance() // RELEASE
	loc := p.posFromToken(relTok)
	modo := "VARS"
	var itens []ast.Expression
	var mascara ast.Expression = p.nilLit(loc)
	var modoMasc ast.Expression = p.nilLit(loc)
	switch {
	case p.isWord(p.peek(), "OBJECT") || p.isWord(p.peek(), "OBJECTS"):
		p.advance()
		modo = "OBJECT"
		for {
			a, err := p.parsePostfix()
			if err != nil {
				return nil, err
			}
			itens = append(itens, p.setterDe(a, loc))
			if p.peek().Type != lexer.TOKEN_COMMA {
				break
			}
			p.advance()
		}
	case p.isWord(p.peek(), "ALL"):
		p.advance()
		modo = "ALL"
		if p.isWord(p.peek(), "LIKE") || p.isWord(p.peek(), "EXCEPT") {
			modoMasc = &ast.StringLit{Loc: loc, Value: strings.ToUpper(p.advance().Value)}
			if p.peek().Type == lexer.TOKEN_STRING || p.peek().Type == lexer.TOKEN_LPAREN {
				m, err := p.parseOr()
				if err != nil {
					return nil, err
				}
				mascara = m
			} else {
				// máscara solta (`cAbc*`, `x?y`): os tokens da linha viram o texto
				var sb strings.Builder
				for p.peek().Type != lexer.TOKEN_EOF && p.peek().Line == relTok.Line {
					sb.WriteString(p.advance().Value)
				}
				mascara = &ast.StringLit{Loc: loc, Value: sb.String()}
			}
		}
	default:
		for {
			t, err := p.expectName()
			if err != nil {
				return nil, err
			}
			itens = append(itens, &ast.StringLit{Loc: loc, Value: t.Value})
			if p.peek().Type != lexer.TOKEN_COMMA {
				break
			}
			p.advance()
		}
	}
	call := &ast.CallExpr{Loc: loc, Name: "RELEASE_VARS",
		Args: []ast.Expression{&ast.StringLit{Loc: loc, Value: modo}, &ast.ArrayLit{Loc: loc, Elements: itens}, mascara, modoMasc}}
	return &ast.ExprStmt{Loc: loc, Expr: call}, nil
}

// parseOpcoesArquivo: cláusulas de APPEND FROM / COPY TO além do escopo;
// devolve {via, {campos}, "SDF"|"DELIMITED"|Nil, delimitador|Nil}.
func (p *Parser) parseOpcoesArquivo(esc *escopoDB, loc ast.Position) (ast.Expression, error) {
	var via, formato, delim ast.Expression = p.nilLit(loc), p.nilLit(loc), p.nilLit(loc)
	var campos []ast.Expression
	for {
		ok, err := p.escopoClausula(esc)
		if err != nil {
			return nil, err
		}
		if ok {
			continue
		}
		cur := p.peek()
		if p.pos == 0 || p.tokens[p.pos-1].Line != cur.Line {
			break
		}
		switch {
		case p.isWord(cur, "VIA"):
			p.advance()
			if via, err = p.nomeOuExpr(); err != nil {
				return nil, err
			}
		case p.isWord(cur, "FIELDS"):
			p.advance()
			l, err := p.listaNomes()
			if err != nil {
				return nil, err
			}
			campos = append(campos, l...)
		case p.isWord(cur, "SDF"):
			p.advance()
			formato = &ast.StringLit{Loc: loc, Value: "SDF"}
		case p.isWord(cur, "DELIMITED"):
			p.advance()
			formato = &ast.StringLit{Loc: loc, Value: "DELIMITED"}
			if p.isWord(p.peek(), "WITH") && p.peek().Line == cur.Line {
				p.advance()
				if delim, err = p.nomeOuExpr(); err != nil {
					return nil, err
				}
			}
		default:
			return &ast.ArrayLit{Loc: loc, Elements: []ast.Expression{via, &ast.ArrayLit{Loc: loc, Elements: campos}, formato, delim}}, nil
		}
	}
	return &ast.ArrayLit{Loc: loc, Elements: []ast.Expression{via, &ast.ArrayLit{Loc: loc, Elements: campos}, formato, delim}}, nil
}

// parseAppendFromCmd: APPEND_FROM(origem, escopo, opções).
func (p *Parser) parseAppendFromCmd() (ast.Statement, error) {
	tok := p.advance() // APPEND
	p.advance()        // FROM
	loc := p.posFromToken(tok)
	origem, err := p.nomeOuExpr()
	if err != nil {
		return nil, err
	}
	esc := &escopoDB{}
	op, err := p.parseOpcoesArquivo(esc, loc)
	if err != nil {
		return nil, err
	}
	return &ast.ExprStmt{Loc: loc, Expr: &ast.CallExpr{Loc: loc, Name: "APPEND_FROM",
		Args: []ast.Expression{origem, p.escopoExpr(esc, loc), op}}}, nil
}

// parseCopyToCmd: COPY_TO(destino, escopo, opções).
func (p *Parser) parseCopyToCmd() (ast.Statement, error) {
	tok := p.advance() // COPY
	p.advance()        // TO
	loc := p.posFromToken(tok)
	dest, err := p.nomeOuExpr()
	if err != nil {
		return nil, err
	}
	esc := &escopoDB{}
	op, err := p.parseOpcoesArquivo(esc, loc)
	if err != nil {
		return nil, err
	}
	return &ast.ExprStmt{Loc: loc, Expr: &ast.CallExpr{Loc: loc, Name: "COPY_TO",
		Args: []ast.Expression{dest, p.escopoExpr(esc, loc), op}}}, nil
}

// parseIndexOnCmd: INDEX_ON("CHAVE", {|| chave}, "FILTRO"|Nil, {|| filtro}|Nil,
// arquivo|Nil, tag|Nil, {"UNIQUE","DESCENDING","ADDITIVE"}).
func (p *Parser) parseIndexOnCmd() (ast.Statement, error) {
	tok := p.advance() // INDEX
	p.advance()        // ON
	loc := p.posFromToken(tok)
	ini := p.pos
	chave, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	textoChave := p.fonteBloco(p.tokens[ini:p.pos])
	var textoFor, blocoFor, arquivo, tag ast.Expression = p.nilLit(loc), p.nilLit(loc), p.nilLit(loc), p.nilLit(loc)
	var flags []ast.Expression
	for {
		cur := p.peek()
		if p.pos == 0 || p.tokens[p.pos-1].Line != cur.Line {
			break
		}
		switch {
		case p.isWord(cur, "TAG"):
			p.advance()
			if tag, err = p.nomeOuExpr(); err != nil {
				return nil, err
			}
		case p.isWord(cur, "FOR"):
			p.advance()
			i2 := p.pos
			c, err := p.parseOr()
			if err != nil {
				return nil, err
			}
			textoFor = &ast.StringLit{Loc: loc, Value: p.fonteBloco(p.tokens[i2:p.pos])}
			blocoFor = p.blocoDe(c, loc)
		case p.isWord(cur, "UNIQUE"), p.isWord(cur, "DESCENDING"), p.isWord(cur, "ADDITIVE"):
			p.advance()
			flags = append(flags, &ast.StringLit{Loc: loc, Value: strings.ToUpper(cur.Value)})
		case p.isWord(cur, "TO"):
			p.advance()
			if arquivo, err = p.nomeOuExpr(); err != nil {
				return nil, err
			}
		default:
			goto fim
		}
	}
fim:
	return &ast.ExprStmt{Loc: loc, Expr: &ast.CallExpr{Loc: loc, Name: "INDEX_ON", Args: []ast.Expression{
		&ast.StringLit{Loc: loc, Value: textoChave}, p.blocoDe(chave, loc), textoFor, blocoFor, arquivo, tag,
		&ast.ArrayLit{Loc: loc, Elements: flags}}}}, nil
}

// parseEscopoCmd: DELETE / LOCATE → NOME(escopo).
func (p *Parser) parseEscopoCmd(nome string, tok lexer.Token) (ast.Statement, error) {
	loc := p.posFromToken(tok)
	esc, err := p.parseEscopoTodo()
	if err != nil {
		return nil, err
	}
	return &ast.ExprStmt{Loc: loc, Expr: &ast.CallExpr{Loc: loc, Name: nome, Args: []ast.Expression{p.escopoExpr(esc, loc)}}}, nil
}

// arquivoAdiante: depois do verbo há um nome/texto/expressão do arquivo na
// mesma linha (e não uma atribuição ou acesso a membro).
func (p *Parser) arquivoAdiante(tok lexer.Token) bool {
	n := p.peekAt(1)
	if n.Line != tok.Line || n.Type == lexer.TOKEN_EOF {
		return false
	}
	switch n.Type {
	case lexer.TOKEN_STRING, lexer.TOKEN_LPAREN, lexer.TOKEN_AMPERSAND:
		return true
	case lexer.TOKEN_IDENT, lexer.TOKEN_KEYWORD:
		return !p.isKeyword(n, "TO")
	}
	return false
}

// toAdiante: há um TO na mesma linha.
func (p *Parser) toAdiante(tok lexer.Token) bool {
	for i := 1; i < 40; i++ {
		t := p.peekAt(i)
		if t.Type == lexer.TOKEN_EOF || t.Line != tok.Line {
			return false
		}
		if p.isKeyword(t, "TO") {
			return true
		}
	}
	return false
}
