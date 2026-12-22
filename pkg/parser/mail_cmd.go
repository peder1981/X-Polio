package parser

import (
	"strings"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

// Comandos de e-mail do AP5MAIL.CH, traduzidos como o header do Protheus:
//
//	CONNECT SMTP|POP SERVER s ACCOUNT u PASSWORD p [TIMEOUT n] [IN SERVER o] [RESULT l]
//	    => [l :=] MailSmtpOn|MailPopOn(s, u, p [, n])
//	SEND MAIL [FROM f] TO t [CC c] [BCC b] SUBJECT s [BODY b]
//	    [FORMAT TEXT] [ATTACHMENT a,...] [IN SERVER o] [RESULT l]
//	    => [l :=] MailSend(f, {t}, {c}, {b}, s, body, {a,...}, lText)
//	GET MAIL ERROR e [IN SERVER o]   => e := MailGetErr()
//	DISCONNECT SMTP|POP SERVER [IN SERVER o] [RESULT l] => [l :=] MailSmtpOff|MailPopOff()
//	POP MESSAGE COUNT n [IN SERVER o] [RESULT l] => [l :=] PopMsgCount(@n)
//	RECEIVE MAIL MESSAGE n [FROM f] [TO t] [CC c] [BCC b] [SUBJECT s] [BODY b]
//	    [ATTACHMENT a [SAVE IN cPath]] [DELETE] [IN SERVER o] [RESULT l]
//	    => [l :=] MailReceive(n, @f, @t, @c, @b, @s, @b, a, cPath, lDelete)
//
// Com IN SERVER o a chamada vai para o servidor RPC: o:CallProc('<Função>',
// ...); POP MESSAGE COUNT e RECEIVE MAIL MESSAGE remotos chamam
// '_PopMsgCount' / '_MailReceive' e distribuem o array devolvido nas
// variáveis (_aRet / _aResult, como no header).

// mailCmdStart diz se o token inicia um dos comandos de e-mail.
func (p *Parser) mailCmdStart(tok lexer.Token) bool {
	switch {
	case p.isWord(tok, "CONNECT"), p.isWord(tok, "DISCONNECT"):
		return (p.isWord(p.peekAt(1), "SMTP") || p.isWord(p.peekAt(1), "POP")) && p.isWord(p.peekAt(2), "SERVER")
	case p.isWord(tok, "POP"):
		return p.isWord(p.peekAt(1), "MESSAGE") && p.isWord(p.peekAt(2), "COUNT")
	case p.isWord(tok, "RECEIVE"):
		return p.isWord(p.peekAt(1), "MAIL") && p.isWord(p.peekAt(2), "MESSAGE")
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
	pop := false
	asExpr := func(e ast.Expression) ast.Statement { return &ast.ExprStmt{Loc: loc, Expr: e} }

	var alvo ast.Expression // GET MAIL ERROR <e> / POP MESSAGE COUNT <n> / RECEIVE MAIL MESSAGE <n>
	switch {
	case p.isWord(first, "GET"), p.isWord(first, "POP"), p.isWord(first, "RECEIVE"):
		p.advance() // MAIL / MESSAGE
		p.advance() // ERROR / COUNT / MESSAGE
		e, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		alvo = e
	case p.isWord(first, "SEND"):
		p.advance() // MAIL
	default: // CONNECT / DISCONNECT
		pop = p.isWord(p.advance(), "POP") // SMTP / POP
		if p.isWord(p.peek(), "SERVER") {
			p.advance()
		}
	}

	clauses := map[string][]ast.Expression{}
	known := []string{"FROM", "TO", "CC", "BCC", "SUBJECT", "BODY", "ATTACHMENT", "RESULT",
		"ACCOUNT", "PASSWORD", "TIMEOUT", "FORMAT", "SERVER", "IN", "SAVE", "DELETE"}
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
		// cláusula em linha nova sem ";" já é o próximo comando (DELETE ...)
		if name == "" || strings.Contains(cur.Pre, "\n") && !strings.Contains(cur.Pre, ";") {
			break
		}
		p.advance()
		switch name {
		case "FORMAT": // FORMAT TEXT
			if p.isWord(p.peek(), "TEXT") {
				p.advance()
			}
			clauses["FORMAT"] = []ast.Expression{&ast.BoolLit{Loc: loc, Value: true}}
			continue
		case "DELETE":
			clauses["DELETE"] = []ast.Expression{&ast.BoolLit{Loc: loc, Value: true}}
			continue
		case "IN", "SAVE": // IN SERVER <oRpcSrv> / SAVE IN <cPath>
			if p.isWord(p.peek(), "SERVER") || p.isWord(p.peek(), "IN") {
				p.advance()
			}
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
	nilv := &ast.NilLit{Loc: loc}
	str := func(s string) ast.Expression { return &ast.StringLit{Loc: loc, Value: s} }
	list := func(k string) ast.Expression {
		return &ast.ArrayLit{Loc: loc, Elements: clauses[k]}
	}
	ref := func(k string) ast.Expression {
		v := one(k, nil)
		if id, ok := v.(*ast.Ident); ok {
			return &ast.RefArg{Loc: loc, Name: id.Name}
		}
		if v == nil {
			return nilv
		}
		return v
	}
	srv := one("IN", nil)
	// chama: Função(args) local, ou oRpcSrv:CallProc('Função', args) com IN SERVER.
	chama := func(nome, remoto string, args ...ast.Expression) ast.Expression {
		if srv == nil {
			return &ast.CallExpr{Loc: loc, Name: nome, Args: args}
		}
		return &ast.MethodCall{Loc: loc, Object: srv, Method: "CallProc", Args: append([]ast.Expression{str(remoto)}, args...)}
	}
	atrib := func(alvo, val ast.Expression) ast.Statement {
		return asExpr(&ast.AssignExpr{Loc: loc, Target: alvo, Value: val})
	}
	resultado := func(val ast.Expression) ast.Statement {
		if r := clauses["RESULT"]; len(r) > 0 {
			return atrib(r[0], val)
		}
		return asExpr(val)
	}
	bloco := func(stmts []ast.Statement) ast.Statement {
		return &ast.IfStmt{Loc: loc, Condition: &ast.BoolLit{Loc: loc, Value: true}, ThenBody: stmts}
	}
	item := func(arr string, i int) ast.Expression {
		return &ast.ArrayAccess{Loc: loc, Array: &ast.Ident{Loc: loc, Name: arr}, Index: &ast.NumberLit{Loc: loc, Value: float64(i)}}
	}

	switch {
	case p.isWord(first, "GET"):
		return atrib(alvo, chama("MAILGETERR", "MailGetErr")), nil
	case p.isWord(first, "CONNECT"):
		nome, remoto := "MAILSMTPON", "MailSmtpOn"
		if pop {
			nome, remoto = "MAILPOPON", "MailPopOn"
		}
		args := []ast.Expression{one("SERVER", str("")), one("ACCOUNT", str("")), one("PASSWORD", str(""))}
		if t := clauses["TIMEOUT"]; len(t) > 0 || srv != nil {
			args = append(args, one("TIMEOUT", nilv))
		}
		return resultado(chama(nome, remoto, args...)), nil
	case p.isWord(first, "DISCONNECT"):
		if pop {
			return resultado(chama("MAILPOPOFF", "MailPopOff")), nil
		}
		return resultado(chama("MAILSMTPOFF", "MailSmtpOff")), nil
	case p.isWord(first, "POP"):
		if srv == nil {
			var a ast.Expression = alvo
			if id, ok := alvo.(*ast.Ident); ok {
				a = &ast.RefArg{Loc: loc, Name: id.Name}
			}
			return resultado(&ast.CallExpr{Loc: loc, Name: "POPMSGCOUNT", Args: []ast.Expression{a}}), nil
		}
		stmts := []ast.Statement{
			atrib(&ast.Ident{Loc: loc, Name: "_aRet"}, chama("", "_PopMsgCount")),
			atrib(alvo, item("_aRet", 1)),
		}
		if r := clauses["RESULT"]; len(r) > 0 {
			stmts = append(stmts, atrib(r[0], item("_aRet", 2)))
		}
		return bloco(stmts), nil
	case p.isWord(first, "RECEIVE"):
		path, apaga := one("SAVE", nilv), one("DELETE", &ast.BoolLit{Loc: loc, Value: false})
		if srv == nil {
			return resultado(&ast.CallExpr{Loc: loc, Name: "MAILRECEIVE", Args: []ast.Expression{alvo,
				ref("FROM"), ref("TO"), ref("CC"), ref("BCC"), ref("SUBJECT"), ref("BODY"),
				one("ATTACHMENT", nilv), path, apaga}}), nil
		}
		stmts := []ast.Statement{atrib(&ast.Ident{Loc: loc, Name: "_aResult"}, chama("", "_MailReceive", alvo, path, apaga))}
		for i, k := range []string{"FROM", "TO", "CC", "BCC", "SUBJECT", "BODY", "ATTACHMENT", "RESULT"} {
			v := one(k, nil)
			if v == nil {
				continue
			}
			var val ast.Expression = item("_aResult", i+1)
			if k == "ATTACHMENT" {
				val = &ast.CallExpr{Loc: loc, Name: "ACLONE", Args: []ast.Expression{val}}
			}
			stmts = append(stmts, atrib(v, val))
		}
		return bloco(stmts), nil
	}
	return resultado(chama("MAILSEND", "MailSend", one("FROM", str("")), list("TO"), list("CC"), list("BCC"),
		one("SUBJECT", str("")), one("BODY", str("")), list("ATTACHMENT"),
		one("FORMAT", &ast.BoolLit{Loc: loc, Value: false}))), nil
}

func (p *Parser) isMailClause(tok lexer.Token, known []string) bool {
	for _, k := range known {
		if p.isWord(tok, k) {
			return true
		}
	}
	return false
}
