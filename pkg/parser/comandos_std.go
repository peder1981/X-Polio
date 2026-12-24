package parser

import (
	"fmt"
	"strings"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

// Comandos do std.ch que a frente de banco ainda deixava virar texto solto
// (o parser lia `GO TOP` como dois identificadores e a VM não fazia nada).
// Cada um vira uma chamada de função: as que existem no Protheus (DbGoTop,
// DbSkip, DbSeek...) chamam a própria função; as que precisam de adaptação
// têm nome sintetizado, listado em NomesComandosStd e implementado na VM.

// NomesComandosStd: nomes sintetizados por parseComandoStd. A VM precisa
// implementar cada um (o teste de cobertura confere).
var NomesComandosStd = []string{
	"SET_RELATION", "SEEK_RECORD", "CMD_NAO_SUPORTADO", "CMD_SEM_EFEITO", "CLEAR_ALL", "CLEAR_MEMORY",
	"QOUT", "QQOUT", "INPUT_VAR", "SAVE_MEMORY", "RESTORE_MEMORY", "TYPE_FILE",
	"__DBSORT", "__DBTOTAL", "__DBUPDATE", "__DBJOIN", "__DBCOPYSTRUCT", "__DBCOPYXSTRUCT",
	"__DBCREATE", "__DBLIST", "READ_GETS",
}

// verbosStdCh: palavras de comando do std.ch. Uma delas sozinha como
// statement (sem ser variável nem chamada) é comando que o parser não
// reconheceu: vira aviso no `check`, em vez de ser ignorada em silêncio.
var verbosStdCh = map[string]bool{
	"GO": true, "GOTO": true, "SKIP": true, "SEEK": true, "FIND": true, "SELECT": true, "APPEND": true,
	"PACK": true, "ZAP": true, "COMMIT": true, "UNLOCK": true, "CLOSE": true, "REINDEX": true,
	"EJECT": true, "QUIT": true, "CANCEL": true, "CLEAR": true, "CLS": true, "WAIT": true, "INPUT": true,
	"KEYBOARD": true, "DISPLAY": true, "LIST": true, "TOTAL": true, "UPDATE": true, "SORT": true,
	"JOIN": true, "RUN": true, "SAVE": true, "RESTORE": true, "TCQUERY": true, "DELETE": true,
	"RECALL": true, "LOCATE": true, "CONTINUE": true, "REPLACE": true, "COPY": true, "INDEX": true,
}

// isAbrev: palavra de comando do Clipper, inteira ou abreviada a 4+ letras
// (`REPL`, `DELE`, `BOTT`). Palavras com menos de 4 letras só casam inteiras.
func (p *Parser) isAbrev(t lexer.Token, full string) bool {
	if t.Type != lexer.TOKEN_IDENT && t.Type != lexer.TOKEN_KEYWORD {
		return false
	}
	v := strings.ToUpper(t.Value)
	if len(full) < 4 {
		return v == full
	}
	return len(v) >= 4 && len(v) <= len(full) && strings.HasPrefix(full, v)
}

// fimLinha: o token não está na linha do verbo (ou acabou o fonte).
func fimLinha(t, verbo lexer.Token) bool {
	return t.Type == lexer.TOKEN_EOF || t.Line != verbo.Line || t.Type == lexer.TOKEN_SEMICOLON
}

// usoComoComando: o verbo, no início do statement, não é variável nem chamada
// de função. Falso para `go := 1`, `skip.x`, `seek(x)` (parêntese colado:
// chamada), `commit[1]`...
func (p *Parser) usoComoComando(tok lexer.Token) bool {
	n := p.peekAt(1)
	if fimLinha(n, tok) {
		return true
	}
	switch n.Type {
	case lexer.TOKEN_ASSIGN, lexer.TOKEN_COLON, lexer.TOKEN_DOUBLECOLON, lexer.TOKEN_ARROW, lexer.TOKEN_DOT,
		lexer.TOKEN_LBRACKET, lexer.TOKEN_INCREMENT, lexer.TOKEN_DECREMENT, lexer.TOKEN_COMMA, lexer.TOKEN_RPAREN,
		lexer.TOKEN_RBRACE, lexer.TOKEN_RBRACKET, lexer.TOKEN_EQ, lexer.TOKEN_NEQ, lexer.TOKEN_LT, lexer.TOKEN_GT,
		lexer.TOKEN_LTE, lexer.TOKEN_GTE, lexer.TOKEN_STAR, lexer.TOKEN_SLASH, lexer.TOKEN_PERCENT:
		return false
	case lexer.TOKEN_PLUS, lexer.TOKEN_MINUS:
		return p.peekAt(2).Type != lexer.TOKEN_ASSIGN
	case lexer.TOKEN_LPAREN:
		return n.Pre != ""
	}
	return true
}

// sozinho: o verbo é o único token do statement na linha.
func (p *Parser) sozinho(tok lexer.Token) bool { return fimLinha(p.peekAt(1), tok) }

func (p *Parser) chamada(loc ast.Position, nome string, args ...ast.Expression) ast.Statement {
	return &ast.ExprStmt{Loc: loc, Expr: &ast.CallExpr{Loc: loc, Name: nome, Args: args}}
}

// naArea: expr avaliada na área do alias (nome solto vira texto).
func (p *Parser) naArea(loc ast.Position, alias, expr ast.Expression) ast.Expression {
	if s, ok := alias.(*ast.StringLit); ok {
		return &ast.AreaExpr{Loc: loc, Alias: s.Value, Expr: expr}
	}
	return &ast.AreaExpr{Loc: loc, AliasExpr: alias, Expr: expr}
}

func (p *Parser) callExpr(loc ast.Position, nome string, args ...ast.Expression) ast.Expression {
	return &ast.CallExpr{Loc: loc, Name: nome, Args: args}
}

// restoDaLinha consome o que sobrou da linha do comando (cláusulas que a
// execução não usa) e devolve o texto.
func (p *Parser) restoDaLinha(tok lexer.Token) string {
	ini := p.pos
	for !fimLinha(p.peek(), tok) {
		p.advance()
	}
	return p.fonteBloco(p.tokens[ini:p.pos])
}

// naoSuportado: comando reconhecido que o X-Polio não executa. Vira uma
// chamada que falha em execução com o nome do comando (e um aviso no check),
// nunca texto ignorado.
func (p *Parser) naoSuportado(tok lexer.Token, nome string) ast.Statement {
	loc := p.posFromToken(tok)
	resto := p.restoDaLinha(tok)
	p.avisos = append(p.avisos, Aviso{Line: tok.Line, Col: tok.Col,
		Message: "comando " + nome + " não é suportado pelo X-Polio (falha na execução)"})
	return p.chamada(loc, "CMD_NAO_SUPORTADO", &ast.StringLit{Loc: loc, Value: nome},
		&ast.StringLit{Loc: loc, Value: resto})
}

// parseComandoStd trata os comandos do std.ch não cobertos por
// parseComandoBanco. ok=false deixa o statement seguir o caminho normal.
func (p *Parser) parseComandoStd(tok lexer.Token) (ast.Statement, bool, error) {
	if tok.Type != lexer.TOKEN_IDENT && tok.Type != lexer.TOKEN_KEYWORD && tok.Type != lexer.TOKEN_QUESTION {
		return nil, false, nil
	}
	loc := p.posFromToken(tok)
	if tok.Type == lexer.TOKEN_QUESTION {
		st, err := p.parseQuestion(tok)
		return st, err == nil, err
	}
	if !p.usoComoComando(tok) {
		return nil, false, nil
	}
	n := p.peekAt(1)
	linha := !fimLinha(n, tok)
	switch {
	case p.isWord(tok, "GO") || p.isAbrev(tok, "GOTO"):
		if !linha {
			return nil, false, nil
		}
		p.advance()
		switch {
		case p.isWord(p.peek(), "TOP"):
			p.advance()
			return p.chamada(loc, "DBGOTOP"), true, nil
		case p.isAbrev(p.peek(), "BOTTOM"):
			p.advance()
			return p.chamada(loc, "DBGOBOTTOM"), true, nil
		}
		reg, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		return p.chamada(loc, "DBGOTO", reg), true, nil

	case p.isAbrev(tok, "SKIP"):
		p.advance()
		var qtd, alias ast.Expression
		for !fimLinha(p.peek(), tok) {
			if p.isWord(p.peek(), "ALIAS") {
				p.advance()
				a, err := p.nomeOuExpr()
				if err != nil {
					return nil, true, err
				}
				alias = a
				continue
			}
			if qtd != nil {
				break
			}
			q, err := p.parseOr()
			if err != nil {
				return nil, true, err
			}
			qtd = q
		}
		var args []ast.Expression
		if qtd != nil {
			args = append(args, qtd)
		}
		call := p.callExpr(loc, "DBSKIP", args...)
		if alias != nil {
			call = p.naArea(loc, alias, call)
		}
		return &ast.ExprStmt{Loc: loc, Expr: call}, true, nil

	case p.isAbrev(tok, "SEEK"):
		if !linha {
			return nil, false, nil
		}
		p.advance()
		chave, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		soft, last := false, false
		for !fimLinha(p.peek(), tok) {
			switch {
			case p.isWord(p.peek(), "SOFTSEEK"):
				soft = true
			case p.isWord(p.peek(), "LAST"):
				last = true
			default:
				return p.chamada(loc, "SEEK_RECORD", chave, seekSoftArg(loc, soft), &ast.BoolLit{Loc: loc, Value: last}), true, nil
			}
			p.advance()
		}
		return p.chamada(loc, "SEEK_RECORD", chave, seekSoftArg(loc, soft), &ast.BoolLit{Loc: loc, Value: last}), true, nil

	case p.isWord(tok, "FIND"):
		// FIND <texto>: o texto vai como está, sem avaliar (um literal entre
		// aspas vale o conteúdo).
		if !linha {
			return nil, false, nil
		}
		p.advance()
		var chave ast.Expression
		if p.peek().Type == lexer.TOKEN_STRING && fimLinha(p.peekAt(1), tok) {
			chave = &ast.StringLit{Loc: loc, Value: p.advance().Value}
		} else {
			chave = &ast.StringLit{Loc: loc, Value: p.restoDaLinha(tok)}
		}
		return p.chamada(loc, "SEEK_RECORD", chave), true, nil

	case p.isAbrev(tok, "SELECT"):
		return p.parseSelectCmd(tok)

	case p.isAbrev(tok, "APPEND") && p.isWord(n, "BLANK"):
		p.advance()
		p.advance()
		return p.chamada(loc, "DBAPPEND"), true, nil

	case p.isWord(tok, "PACK") && !linha:
		p.advance()
		return p.chamada(loc, "__DBPACK"), true, nil
	case p.isWord(tok, "ZAP") && !linha:
		p.advance()
		return p.chamada(loc, "__DBZAP"), true, nil
	case p.isAbrev(tok, "COMMIT") && !linha:
		p.advance()
		return p.chamada(loc, "DBCOMMITALL"), true, nil
	case p.isAbrev(tok, "REINDEX") && !linha:
		p.advance()
		return p.chamada(loc, "ORDLISTREBUILD"), true, nil
	case p.isAbrev(tok, "UNLOCK") && (!linha || p.isWord(n, "ALL")):
		p.advance()
		if linha {
			p.advance()
			return p.chamada(loc, "DBUNLOCKALL"), true, nil
		}
		return p.chamada(loc, "DBUNLOCK"), true, nil

	case p.isAbrev(tok, "CLOSE") && !p.isWord(n, "RPCCONN"):
		return p.parseCloseCmd(tok)

	case p.isAbrev(tok, "TCQUERY") && linha:
		return p.parseTcQueryCmd(tok)

	case p.isWord(tok, "EJECT") && !linha:
		p.advance()
		return p.chamada(loc, "CMD_SEM_EFEITO", &ast.StringLit{Loc: loc, Value: "EJECT"}), true, nil
	case (p.isAbrev(tok, "QUIT") || p.isAbrev(tok, "CANCEL")) && !linha:
		p.advance()
		return p.chamada(loc, "__QUIT"), true, nil
	case p.isWord(tok, "CLS") && !linha:
		p.advance()
		return p.chamada(loc, "CMD_SEM_EFEITO", &ast.StringLit{Loc: loc, Value: "CLS"}), true, nil
	case p.isAbrev(tok, "CLEAR"):
		return p.parseClearCmd(tok)
	case p.isAbrev(tok, "KEYBOARD") && linha:
		p.advance()
		if _, err := p.parseOr(); err != nil {
			return nil, true, err
		}
		return p.chamada(loc, "CMD_SEM_EFEITO", &ast.StringLit{Loc: loc, Value: "KEYBOARD"}), true, nil

	case p.isWord(tok, "WAIT") && (!linha || p.isWord(n, "TO") || n.Type == lexer.TOKEN_STRING):
		return p.parseWaitCmd(tok)
	case p.isWord(tok, "INPUT") && linha && n.Type != lexer.TOKEN_LBRACE:
		return p.parseInputCmd(tok)

	case p.isWord(tok, "DO") && linha && (n.Type == lexer.TOKEN_IDENT) && !p.isWord(n, "WHILE") && !p.isWord(n, "CASE"):
		p.advance()
		nome := p.advance()
		var args []ast.Expression
		if p.isWord(p.peek(), "WITH") && !fimLinha(p.peek(), tok) {
			p.advance()
			vals, err := p.parseCommaValues()
			if err != nil {
				return nil, true, err
			}
			args = vals
		}
		return p.chamada(loc, nome.Value, args...), true, nil

	case p.isWord(tok, "RUN") && linha && (n.Type == lexer.TOKEN_STRING || n.Type == lexer.TOKEN_LPAREN || n.Type == lexer.TOKEN_AMPERSAND):
		p.advance()
		cmd, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		return p.chamada(loc, "WAITRUN", cmd), true, nil

	case p.isWord(tok, "TYPE") && linha && (n.Type == lexer.TOKEN_STRING || (n.Type == lexer.TOKEN_LPAREN && n.Pre != "")):
		p.advance()
		arq, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		if !fimLinha(p.peek(), tok) {
			return p.naoSuportado(tok, "TYPE ... TO"), true, nil
		}
		return p.chamada(loc, "TYPE_FILE", arq), true, nil

	case (p.isWord(tok, "SAVE") && p.isWord(n, "TO")) || (p.isAbrev(tok, "RESTORE") && p.isWord(n, "FROM")):
		return p.parseMemoriaCmd(tok)

	// LABEL FORM e REPORT FORM não estão no std.ch do Protheus (os
	// geradores .lbl/.frm são do Clipper): erro explícito na execução.
	case p.isWord(tok, "LABEL") && p.isWord(n, "FORM"),
		p.isWord(tok, "REPORT") && p.isWord(n, "FORM"):
		return p.naoSuportado(tok, strings.ToUpper(tok.Value)), true, nil
	}
	return p.parseComandoStdA3(tok)
}

// toOuFromAdiante: a palavra aparece na linha do verbo.
func (p *Parser) toOuFromAdiante(tok lexer.Token, palavra string) bool {
	for i := 1; i < 40; i++ {
		t := p.peekAt(i)
		if fimLinha(t, tok) {
			return false
		}
		if p.isWord(t, palavra) {
			return true
		}
	}
	return false
}

// parseQuestion: `? a, b` (QOut) e `?? a, b` (QQOut).
func (p *Parser) parseQuestion(tok lexer.Token) (ast.Statement, error) {
	loc := p.posFromToken(tok)
	p.advance()
	nome := "QOUT"
	if n := p.peek(); n.Type == lexer.TOKEN_QUESTION && n.Line == tok.Line && n.Pre == "" {
		p.advance()
		nome = "QQOUT"
	}
	var args []ast.Expression
	if !fimLinha(p.peek(), tok) {
		vals, err := p.parseCommaValues()
		if err != nil {
			return nil, err
		}
		args = vals
	}
	return p.chamada(loc, nome, args...), nil
}

// parseSelectCmd: `SELECT <área>` (número, nome solto, texto ou (expr)) →
// DbSelectArea. `Select("X")` com parêntese colado é a função, não o comando.
func (p *Parser) parseSelectCmd(tok lexer.Token) (ast.Statement, bool, error) {
	loc := p.posFromToken(tok)
	n, depois := p.peekAt(1), p.peekAt(2)
	if fimLinha(n, tok) {
		return nil, false, nil
	}
	switch n.Type {
	case lexer.TOKEN_NUMBER, lexer.TOKEN_STRING, lexer.TOKEN_IDENT, lexer.TOKEN_KEYWORD:
		if !fimLinha(depois, tok) {
			return nil, false, nil
		}
		p.advance()
		a := p.advance()
		switch a.Type {
		case lexer.TOKEN_NUMBER:
			x, err := p.parsePrimaryDe(a)
			return p.chamada(loc, "DBSELECTAREA", x), true, err
		case lexer.TOKEN_STRING:
			return p.chamada(loc, "DBSELECTAREA", &ast.StringLit{Loc: loc, Value: a.Value}), true, nil
		}
		return p.chamada(loc, "DBSELECTAREA", &ast.StringLit{Loc: loc, Value: a.Value}), true, nil
	case lexer.TOKEN_LPAREN:
		if n.Pre == "" {
			return nil, false, nil
		}
		p.advance()
		e, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		return p.chamada(loc, "DBSELECTAREA", e), true, nil
	}
	return nil, false, nil
}

// parsePrimaryDe: literal numérico já consumido.
func (p *Parser) parsePrimaryDe(t lexer.Token) (ast.Expression, error) {
	p.pos--
	return p.parsePrimary()
}

// parseCloseCmd: CLOSE [ALL | DATABASES | INDEXES | ALTERNATE | FORMAT |
// PROCEDURE | <alias>].
func (p *Parser) parseCloseCmd(tok lexer.Token) (ast.Statement, bool, error) {
	loc := p.posFromToken(tok)
	n := p.peekAt(1)
	if !fimLinha(n, tok) {
		switch n.Type {
		case lexer.TOKEN_IDENT, lexer.TOKEN_KEYWORD, lexer.TOKEN_STRING, lexer.TOKEN_LPAREN:
		default:
			return nil, false, nil
		}
	}
	p.advance()
	if fimLinha(p.peek(), tok) {
		return p.chamada(loc, "DBCLOSEAREA"), true, nil
	}
	w := p.peek()
	switch {
	case p.isWord(w, "ALL") || p.isAbrev(w, "DATABASES"):
		p.advance()
		return p.chamada(loc, "DBCLOSEALL"), true, nil
	case p.isAbrev(w, "INDEXES"):
		p.advance()
		return p.chamada(loc, "DBCLEARINDEX"), true, nil
	case p.isAbrev(w, "ALTERNATE"):
		p.advance()
		return p.chamada(loc, "SET_ALTERNATE"), true, nil // Set(_SET_ALTFILE, "")
	case p.isAbrev(w, "FORMAT") || p.isAbrev(w, "PROCEDURE"):
		p.advance()
		return p.chamada(loc, "CMD_SEM_EFEITO", &ast.StringLit{Loc: loc, Value: "CLOSE " + strings.ToUpper(w.Value)}), true, nil
	}
	alias, err := p.nomeOuExpr()
	if err != nil {
		return nil, true, err
	}
	return &ast.ExprStmt{Loc: loc, Expr: p.naArea(loc, alias, p.callExpr(loc, "DBCLOSEAREA"))}, true, nil
}

// parseClearCmd: CLEAR [ALL | MEMORY | SCREEN | GETS | TYPEAHEAD].
func (p *Parser) parseClearCmd(tok lexer.Token) (ast.Statement, bool, error) {
	loc := p.posFromToken(tok)
	n := p.peekAt(1)
	switch {
	case fimLinha(n, tok), p.isWord(n, "SCREEN"), p.isWord(n, "GETS"), p.isAbrev(n, "TYPEAHEAD"):
		p.advance()
		quem := "CLEAR"
		if !fimLinha(p.peek(), tok) {
			quem += " " + strings.ToUpper(p.advance().Value)
		}
		return p.chamada(loc, "CMD_SEM_EFEITO", &ast.StringLit{Loc: loc, Value: quem}), true, nil
	case p.isWord(n, "ALL") && fimLinha(p.peekAt(2), tok):
		p.advance()
		p.advance()
		return p.chamada(loc, "CLEAR_ALL"), true, nil
	case p.isAbrev(n, "MEMORY") && fimLinha(p.peekAt(2), tok):
		p.advance()
		p.advance()
		return p.chamada(loc, "CLEAR_MEMORY"), true, nil
	}
	return nil, false, nil
}

// parseWaitCmd: WAIT [<msg>] [TO <var>] → [var :=] leitura do teclado.
func (p *Parser) parseWaitCmd(tok lexer.Token) (ast.Statement, bool, error) {
	loc := p.posFromToken(tok)
	p.advance()
	var msg ast.Expression
	if !fimLinha(p.peek(), tok) && !p.isKeyword(p.peek(), "TO") {
		m, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		msg = m
	}
	var args []ast.Expression
	if msg != nil {
		args = append(args, msg)
	}
	call := p.callExpr(loc, "CONIN", args...)
	if p.isKeyword(p.peek(), "TO") && !fimLinha(p.peek(), tok) {
		p.advance()
		alvo, err := p.parsePostfix()
		if err != nil {
			return nil, true, err
		}
		return &ast.AssignStmt{Loc: loc, Target: alvo, Value: call, Op: ":="}, true, nil
	}
	return &ast.ExprStmt{Loc: loc, Expr: call}, true, nil
}

// parseInputCmd: INPUT [<msg>] TO <var> — lê uma expressão e a avalia.
func (p *Parser) parseInputCmd(tok lexer.Token) (ast.Statement, bool, error) {
	loc := p.posFromToken(tok)
	if !p.toOuFromAdiante(tok, "TO") {
		return nil, false, nil
	}
	p.advance()
	var args []ast.Expression
	if !p.isKeyword(p.peek(), "TO") {
		m, err := p.parseOr()
		if err != nil {
			return nil, true, err
		}
		args = append(args, m)
	}
	if !p.isKeyword(p.peek(), "TO") {
		return nil, true, fmt.Errorf("esperado TO no INPUT em %s:%d", tok.FileName, tok.Line)
	}
	p.advance()
	alvo, err := p.parsePostfix()
	if err != nil {
		return nil, true, err
	}
	return &ast.AssignStmt{Loc: loc, Target: alvo, Value: p.callExpr(loc, "INPUT_VAR", args...), Op: ":="}, true, nil
}

// parseMemoriaCmd: SAVE TO <arq> [ALL LIKE|EXCEPT <máscara>] e
// RESTORE FROM <arq> [ADDITIVE].
func (p *Parser) parseMemoriaCmd(tok lexer.Token) (ast.Statement, bool, error) {
	loc := p.posFromToken(tok)
	salvar := p.isWord(tok, "SAVE")
	p.advance()
	p.advance() // TO / FROM
	arq, err := p.nomeOuExpr()
	if err != nil {
		return nil, true, err
	}
	var mascara, modo ast.Expression = p.nilLit(loc), p.nilLit(loc)
	aditivo := false
	for !fimLinha(p.peek(), tok) {
		switch {
		case p.isWord(p.peek(), "ALL"):
			p.advance()
		case p.isWord(p.peek(), "LIKE") || p.isWord(p.peek(), "EXCEPT"):
			modo = &ast.StringLit{Loc: loc, Value: strings.ToUpper(p.advance().Value)}
			if p.peek().Type == lexer.TOKEN_STRING || p.peek().Type == lexer.TOKEN_LPAREN {
				m, err := p.parseOr()
				if err != nil {
					return nil, true, err
				}
				mascara = m
			} else {
				mascara = &ast.StringLit{Loc: loc, Value: strings.ReplaceAll(p.restoDaLinha(tok), " ", "")}
			}
		case p.isWord(p.peek(), "ADDITIVE"):
			p.advance()
			aditivo = true
		default:
			p.advance()
		}
	}
	if salvar {
		return p.chamada(loc, "SAVE_MEMORY", arq, mascara, modo), true, nil
	}
	return p.chamada(loc, "RESTORE_MEMORY", arq, &ast.BoolLit{Loc: loc, Value: aditivo}), true, nil
}

// parseTcQueryCmd: TCQUERY <sql> [ALIAS <a>] [NEW] [SERVER <s>] [ENVIRONMENT <e>]
// → DbUseArea(lNew, "TOPCONN", TcGenQry(s, e, sql), a, .F., .T.), como o
// TOPCONN.CH. Vale quando o fonte não inclui o header.
func (p *Parser) parseTcQueryCmd(tok lexer.Token) (ast.Statement, bool, error) {
	loc := p.posFromToken(tok)
	p.advance()
	sql, err := p.parseOr()
	if err != nil {
		return nil, true, err
	}
	var alias, srv, env ast.Expression = &ast.StringLit{Loc: loc, Value: ""}, &ast.StringLit{Loc: loc, Value: ""}, &ast.StringLit{Loc: loc, Value: ""}
	novo := false
	for !fimLinha(p.peek(), tok) {
		cur := p.peek()
		var alvo *ast.Expression
		switch {
		case p.isWord(cur, "NEW"):
			p.advance()
			novo = true
			continue
		case p.isWord(cur, "ALIAS"):
			alvo = &alias
		case p.isWord(cur, "SERVER"):
			alvo = &srv
		case p.isWord(cur, "ENVIRONMENT"):
			alvo = &env
		default:
			goto fim
		}
		p.advance()
		if *alvo, err = p.nomeOuExpr(); err != nil {
			return nil, true, err
		}
	}
fim:
	qry := p.callExpr(loc, "TCGENQRY", srv, env, sql)
	return p.chamada(loc, "DBUSEAREA", &ast.BoolLit{Loc: loc, Value: novo}, &ast.StringLit{Loc: loc, Value: "TOPCONN"},
		qry, alias, &ast.BoolLit{Loc: loc, Value: false}, &ast.BoolLit{Loc: loc, Value: true}), true, nil
}

// parseSetRelation: SET RELATION [ADDITIVE] TO <expr> INTO <alias>
// [, [TO] <expr> INTO <alias>]... e SET RELATION TO (limpa).
// → SET_RELATION(lAditivo, {{bExpr, "expr", cAlias}, ...}).
func (p *Parser) parseSetRelation() (ast.Statement, error) {
	setTok := p.advance() // SET
	p.advance()           // RELATION
	loc := p.posFromToken(setTok)
	aditivo := false
	if p.isWord(p.peek(), "ADDITIVE") && !fimLinha(p.peek(), setTok) {
		p.advance()
		aditivo = true
	}
	if p.isKeyword(p.peek(), "TO") {
		p.advance()
	}
	var itens []ast.Expression
	for !fimLinha(p.peek(), setTok) && !p.isWord(p.peek(), "ADDITIVE") {
		ini := p.pos
		e, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		texto := p.fonteBloco(p.tokens[ini:p.pos])
		if !p.isWord(p.peek(), "INTO") {
			return nil, fmt.Errorf("esperado INTO no SET RELATION em %s:%d", setTok.FileName, setTok.Line)
		}
		p.advance()
		alias, err := p.nomeOuExpr()
		if err != nil {
			return nil, err
		}
		itens = append(itens, &ast.ArrayLit{Loc: loc, Elements: []ast.Expression{
			p.blocoDe(e, loc), &ast.StringLit{Loc: loc, Value: texto}, alias}})
		if p.peek().Type != lexer.TOKEN_COMMA {
			break
		}
		p.advance()
		if p.isKeyword(p.peek(), "TO") {
			p.advance()
		}
	}
	if p.isWord(p.peek(), "ADDITIVE") && !fimLinha(p.peek(), setTok) {
		p.advance()
		aditivo = true
	}
	return p.chamada(loc, "SET_RELATION", &ast.BoolLit{Loc: loc, Value: aditivo}, &ast.ArrayLit{Loc: loc, Elements: itens}), nil
}

// seekSoftArg: SEEK ... SOFTSEEK passa .T.; sem a palavra passa Nil, para
// valer o SET SOFTSEEK (um .F. explícito o anularia).
func seekSoftArg(loc ast.Position, soft bool) ast.Expression {
	if soft {
		return &ast.BoolLit{Loc: loc, Value: true}
	}
	return &ast.NilLit{Loc: loc}
}
