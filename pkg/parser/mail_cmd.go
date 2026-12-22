package parser

import (
	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

// Comandos de e-mail do AP5MAIL.CH, traduzidos como o header do Protheus:
//
//	CONNECT SMTP SERVER s ACCOUNT u PASSWORD p [TIMEOUT n] [RESULT l]
//	    => [l :=] MailSmtpOn(s, u, p [, n])
//	SEND MAIL [FROM f] TO t [CC c] [BCC b] SUBJECT s [BODY b]
//	    [FORMAT TEXT] [ATTACHMENT a,...] [RESULT l]
//	    => [l :=] MailSend(f, {t}, {c}, {b}, s, body, {a,...}, lText)
//	GET MAIL ERROR e          => e := MailGetErr()
//	DISCONNECT SMTP SERVER [RESULT l] => [l :=] MailSmtpOff()

// mailCmdStart diz se o token inicia um dos comandos de e-mail.
func (p *Parser) mailCmdStart(tok lexer.Token) bool {
	switch {
	case p.isWord(tok, "CONNECT"):
		return p.isWord(p.peekAt(1), "SMTP") && p.isWord(p.peekAt(2), "SERVER")
	case p.isWord(tok, "DISCONNECT"):
		return p.isWord(p.peekAt(1), "SMTP") && p.isWord(p.peekAt(2), "SERVER")
	case p.isWord(tok, "GET"):
		return p.isWord(p.peekAt(1), "MAIL") && p.isWord(p.peekAt(2), "ERROR")
	case p.isWord(tok, "SEND"):
		return p.isWord(p.peekAt(1), "MAIL")
	}
	return false
}

// parseMailCommand parseia o comando e devolve a chamada (com o RESULT
// atribuído, quando houver).
func (p *Parser) parseMailCommand() (ast.Statement, error) {
	first := p.advance()
	loc := p.posFromToken(first)
	call := &ast.CallExpr{Loc: loc}
	asExpr := func(e ast.Expression) ast.Statement { return &ast.ExprStmt{Loc: loc, Expr: e} }

	switch {
	case p.isWord(first, "GET"):
		p.advance() // MAIL
		p.advance() // ERROR
		target, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		call.Name = "MAILGETERR"
		return asExpr(&ast.AssignExpr{Loc: loc, Target: target, Value: call}), nil
	case p.isWord(first, "SEND"):
		p.advance() // MAIL
	default: // CONNECT / DISCONNECT
		p.advance() // SMTP
		if p.isWord(p.peek(), "SERVER") {
			p.advance()
		}
	}

	clauses := map[string][]ast.Expression{}
	known := []string{"FROM", "TO", "CC", "BCC", "SUBJECT", "BODY", "ATTACHMENT", "RESULT",
		"ACCOUNT", "PASSWORD", "TIMEOUT", "FORMAT", "SERVER"}
	if p.isWord(first, "CONNECT") && !p.isMailClause(p.peek(), known) {
		vals, err := p.parseCommaValues()
		if err != nil {
			return nil, err
		}
		clauses["SERVER"] = vals
	}
	for {
		cur := p.peek()
		name := ""
		for _, k := range known {
			if p.isWord(cur, k) {
				name = k
				break
			}
		}
		if name == "" {
			break
		}
		p.advance()
		if name == "FORMAT" { // FORMAT TEXT
			if p.isWord(p.peek(), "TEXT") {
				p.advance()
			}
			clauses["FORMAT"] = []ast.Expression{&ast.BoolLit{Loc: loc, Value: true}}
			continue
		}
		vals, err := p.parseCommaValues()
		if err != nil {
			return nil, err
		}
		clauses[name] = vals
	}
	one := func(k string, def ast.Expression) ast.Expression {
		if v := clauses[k]; len(v) > 0 {
			return v[0]
		}
		return def
	}
	str := func(s string) ast.Expression { return &ast.StringLit{Loc: loc, Value: s} }
	list := func(k string) ast.Expression {
		return &ast.ArrayLit{Loc: loc, Elements: clauses[k]}
	}

	switch {
	case p.isWord(first, "CONNECT"):
		call.Name = "MAILSMTPON"
		call.Args = []ast.Expression{one("SERVER", str("")), one("ACCOUNT", str("")), one("PASSWORD", str(""))}
		if t := clauses["TIMEOUT"]; len(t) > 0 {
			call.Args = append(call.Args, t[0])
		}
	case p.isWord(first, "DISCONNECT"):
		call.Name = "MAILSMTPOFF"
	default:
		call.Name = "MAILSEND"
		call.Args = []ast.Expression{one("FROM", str("")), list("TO"), list("CC"), list("BCC"),
			one("SUBJECT", str("")), one("BODY", str("")), list("ATTACHMENT"),
			one("FORMAT", &ast.BoolLit{Loc: loc, Value: false})}
	}
	if r := clauses["RESULT"]; len(r) > 0 {
		return asExpr(&ast.AssignExpr{Loc: loc, Target: r[0], Value: call}), nil
	}
	return asExpr(call), nil
}

func (p *Parser) isMailClause(tok lexer.Token, known []string) bool {
	for _, k := range known {
		if p.isWord(tok, k) {
			return true
		}
	}
	return false
}
