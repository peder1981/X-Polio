package parser

import (
	"fmt"
	"strings"

	"github.com/advpl/compiler/pkg/ast"
	"github.com/advpl/compiler/pkg/lexer"
)

// Comandos do std.ch que movem registros entre tabelas (SORT, TOTAL, UPDATE,
// JOIN, COPY STRUCTURE, CREATE FROM) e listam registros (LIST, DISPLAY).
// Cada um vira a chamada que o std.ch do Protheus manda (__dbSort,
// __dbTotal...), com os mesmos argumentos posicionais.

// nomeArquivo: o argumento "<(file)>" de um comando. Texto entre aspas,
// parênteses ou macro valem como expressão; nome solto (inclusive caminho
// escrito sem aspas, `\dados\arq`) vira texto, colando os tokens sem espaço.
func (p *Parser) nomeArquivo(verbo lexer.Token) (ast.Expression, error) {
	t := p.peek()
	if e, ok := p.macroComoTexto(); ok {
		return e, nil
	}
	switch t.Type {
	case lexer.TOKEN_STRING, lexer.TOKEN_LPAREN:
		return p.parseOr()
	}
	if fimLinha(t, verbo) {
		return nil, nil
	}
	// o lexer guarda a barra invertida no espaço antes do token (Pre)
	var sb strings.Builder
	sb.WriteString(strings.TrimLeft(t.Pre, " \t") + p.advance().Value)
	for {
		n := p.peek()
		if fimLinha(n, verbo) || strings.ContainsAny(n.Pre, " \t\r\n") || n.Type == lexer.TOKEN_COMMA {
			break
		}
		sb.WriteString(n.Pre + p.advance().Value)
	}
	return &ast.StringLit{Loc: p.posFromToken(t), Value: sb.String()}, nil
}

// campoOrdem: item do ON do SORT — `CAMPO`, `ALIAS->CAMPO`, `CAMPO /D`
// (/A crescente, /D decrescente, /C sem diferenciar maiúsculas) ou uma
// expressão entre parênteses/macro com o texto do item.
func (p *Parser) campoOrdem(verbo lexer.Token) (ast.Expression, error) {
	t := p.peek()
	if t.Type == lexer.TOKEN_STRING || t.Type == lexer.TOKEN_LPAREN || t.Type == lexer.TOKEN_AMPERSAND {
		return p.parseOr()
	}
	nome, err := p.expectName()
	if err != nil {
		return nil, err
	}
	txt := nome.Value
	if p.peek().Type == lexer.TOKEN_ARROW && !fimLinha(p.peek(), verbo) {
		p.advance()
		f, err := p.expectName()
		if err != nil {
			return nil, err
		}
		txt += "->" + f.Value
	}
	if p.peek().Type == lexer.TOKEN_SLASH && !fimLinha(p.peek(), verbo) {
		p.advance()
		op, err := p.expectName()
		if err != nil {
			return nil, err
		}
		txt += " /" + strings.ToUpper(op.Value)
	}
	return &ast.StringLit{Loc: p.posFromToken(t), Value: txt}, nil
}

// escopoArgs: bFor, bWhile, nNext, nRecord, lRest — a ordem do std.ch.
func (p *Parser) escopoArgs(e *escopoDB, loc ast.Position) []ast.Expression {
	opt := func(x ast.Expression) ast.Expression {
		if x == nil {
			return p.nilLit(loc)
		}
		return x
	}
	return []ast.Expression{p.blocoDe(e.forC, loc), p.blocoDe(e.whileC, loc), opt(e.next), opt(e.record),
		&ast.BoolLit{Loc: loc, Value: e.rest}}
}

func (p *Parser) opcional(x ast.Expression, loc ast.Position) ast.Expression {
	if x == nil {
		return p.nilLit(loc)
	}
	return x
}

// parseComandoStdA3 trata SORT, TOTAL, UPDATE, JOIN, COPY STRUCTURE, CREATE
// FROM, LIST e DISPLAY. ok=false deixa o statement seguir o caminho normal.
func (p *Parser) parseComandoStdA3(tok lexer.Token) (ast.Statement, bool, error) {
	loc := p.posFromToken(tok)
	n := p.peekAt(1)
	switch {
	case p.isAbrev(tok, "SORT") && (p.isWord(n, "TO") || p.isWord(n, "ON")):
		st, err := p.parseSortTotal(tok, true)
		return st, true, err
	case p.isAbrev(tok, "TOTAL") && (p.isWord(n, "TO") || p.isWord(n, "ON")):
		st, err := p.parseSortTotal(tok, false)
		return st, true, err
	case p.isAbrev(tok, "UPDATE") && p.isWord(n, "FROM"):
		st, err := p.parseUpdateFrom(tok)
		return st, true, err
	case p.isWord(tok, "JOIN") && p.isWord(n, "WITH"):
		st, err := p.parseJoinWith(tok)
		return st, true, err
	case p.isWord(tok, "COPY") && (p.isAbrev(n, "STRUCTURE") || p.isAbrev(n, "EXTENDED")):
		st, err := p.parseCopyStructure(tok)
		return st, true, err
	case p.isAbrev(tok, "CREATE") && !fimLinha(n, tok) && (p.toOuFromAdiante(tok, "FROM") || fimLinha(p.peekAt(2), tok) ||
		n.Type == lexer.TOKEN_AMPERSAND && fimLinha(p.peekAt(3), tok)) &&
		n.Type != lexer.TOKEN_ASSIGN:
		st, err := p.parseCreateFrom(tok)
		return st, true, err
	case p.isAbrev(tok, "DISPLAY") || p.isWord(tok, "LIST"):
		st, err := p.parseListDisplay(tok, p.isWord(tok, "LIST"))
		return st, true, err
	case p.isWord(tok, "READ") && fimLinha(n, tok):
		p.advance()
		return p.chamada(loc, "READ_GETS"), true, nil
	}
	return nil, false, nil
}

// SORT [TO file] [ON campos,...] [escopo] → __dbSort(file, {campos}, escopo).
// TOTAL [TO file] [ON chave] [FIELDS campos,...] [escopo] →
// __dbTotal(file, {|| chave}, {campos}, escopo).
func (p *Parser) parseSortTotal(tok lexer.Token, sort bool) (ast.Statement, error) {
	loc := p.posFromToken(tok)
	p.advance()
	var arq, chave ast.Expression
	var campos []ast.Expression
	esc := &escopoDB{}
	for !fimLinha(p.peek(), tok) {
		switch c := p.peek(); {
		case p.isWord(c, "TO"):
			p.advance()
			a, err := p.nomeArquivo(tok)
			if err != nil {
				return nil, err
			}
			arq = a
		case p.isWord(c, "ON") && sort:
			p.advance()
			for {
				f, err := p.campoOrdem(tok)
				if err != nil {
					return nil, err
				}
				campos = append(campos, f)
				if p.peek().Type != lexer.TOKEN_COMMA || fimLinha(p.peek(), tok) {
					break
				}
				p.advance()
			}
		case p.isWord(c, "ON"):
			p.advance()
			k, err := p.parseOr()
			if err != nil {
				return nil, err
			}
			chave = k
		case p.isAbrev(c, "FIELDS") && !sort:
			p.advance()
			l, err := p.listaNomes()
			if err != nil {
				return nil, err
			}
			campos = l
		default:
			ok, err := p.escopoClausula(esc)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, p.erroComando(tok, c)
			}
		}
	}
	lista := &ast.ArrayLit{Loc: loc, Elements: campos}
	if sort {
		return p.chamada(loc, "__DBSORT", append([]ast.Expression{p.opcional(arq, loc), lista}, p.escopoArgs(esc, loc)...)...), nil
	}
	return p.chamada(loc, "__DBTOTAL", append([]ast.Expression{p.opcional(arq, loc), p.blocoDe(chave, loc), lista},
		p.escopoArgs(esc, loc)...)...), nil
}

// erroComando: cláusula desconhecida num comando do std.ch.
func (p *Parser) erroComando(verbo, t lexer.Token) error {
	return fmt.Errorf("cláusula inesperada %q no comando %s em %s:%d", t.Value, strings.ToUpper(verbo.Value), t.FileName, t.Line)
}

// UPDATE FROM alias ON chave [REPLACE c WITH x, ...] [RANDOM] →
// __dbUpdate(alias, {|| chave}, lRandom, {|| REPLACE_FIELDS(...)}).
func (p *Parser) parseUpdateFrom(tok lexer.Token) (ast.Statement, error) {
	loc := p.posFromToken(tok)
	p.advance() // UPDATE
	p.advance() // FROM
	alias, err := p.nomeOuExpr()
	if err != nil {
		return nil, err
	}
	var chave, bloco ast.Expression
	random := false
	for !fimLinha(p.peek(), tok) {
		switch c := p.peek(); {
		case p.isWord(c, "ON"):
			p.advance()
			if chave, err = p.parseOr(); err != nil {
				return nil, err
			}
		case p.isAbrev(c, "REPLACE"):
			st, err := p.parseReplaceCmd()
			if err != nil {
				return nil, err
			}
			bloco = p.blocoDe(st.(*ast.ExprStmt).Expr, loc)
		case p.isAbrev(c, "RANDOM"):
			p.advance()
			random = true
		default:
			return nil, p.erroComando(tok, c)
		}
	}
	return p.chamada(loc, "__DBUPDATE", alias, p.blocoDe(chave, loc), &ast.BoolLit{Loc: loc, Value: random},
		p.opcional(bloco, loc)), nil
}

// JOIN WITH alias TO file [FIELDS campos,...] [FOR cond] →
// __dbJoin(alias, file, {campos}, {|| cond}).
func (p *Parser) parseJoinWith(tok lexer.Token) (ast.Statement, error) {
	loc := p.posFromToken(tok)
	p.advance() // JOIN
	p.advance() // WITH
	alias, err := p.nomeOuExpr()
	if err != nil {
		return nil, err
	}
	var arq, cond ast.Expression
	var campos []ast.Expression
	for !fimLinha(p.peek(), tok) {
		switch c := p.peek(); {
		case p.isWord(c, "TO"):
			p.advance()
			if arq, err = p.nomeArquivo(tok); err != nil {
				return nil, err
			}
		case p.isAbrev(c, "FIELDS"):
			p.advance()
			if campos, err = p.listaCamposJoin(tok); err != nil {
				return nil, err
			}
		case p.isWord(c, "FOR"):
			p.advance()
			if cond, err = p.parseOr(); err != nil {
				return nil, err
			}
		default:
			return nil, p.erroComando(tok, c)
		}
	}
	return p.chamada(loc, "__DBJOIN", alias, p.opcional(arq, loc), &ast.ArrayLit{Loc: loc, Elements: campos},
		p.blocoDe(cond, loc)), nil
}

// listaCamposJoin: campos do JOIN, que podem vir qualificados (`B->NOME`).
func (p *Parser) listaCamposJoin(verbo lexer.Token) ([]ast.Expression, error) {
	var out []ast.Expression
	for {
		f, err := p.campoOrdem(verbo)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
		if p.peek().Type != lexer.TOKEN_COMMA || fimLinha(p.peek(), verbo) {
			return out, nil
		}
		p.advance()
	}
}

// COPY [STRUCTURE] EXTENDED TO file → __dbCopyXStruct(file);
// COPY STRUCTURE TO file [FIELDS campos,...] → __dbCopyStruct(file, {campos}).
func (p *Parser) parseCopyStructure(tok lexer.Token) (ast.Statement, error) {
	loc := p.posFromToken(tok)
	p.advance() // COPY
	estendido := false
	var arq ast.Expression
	var campos []ast.Expression
	var err error
	for !fimLinha(p.peek(), tok) {
		switch c := p.peek(); {
		case p.isAbrev(c, "STRUCTURE"):
			p.advance()
		case p.isAbrev(c, "EXTENDED"):
			p.advance()
			estendido = true
		case p.isWord(c, "TO"):
			p.advance()
			if arq, err = p.nomeArquivo(tok); err != nil {
				return nil, err
			}
		case p.isAbrev(c, "FIELDS"):
			p.advance()
			if campos, err = p.listaNomes(); err != nil {
				return nil, err
			}
		default:
			return nil, p.erroComando(tok, c)
		}
	}
	if estendido {
		return p.chamada(loc, "__DBCOPYXSTRUCT", p.opcional(arq, loc)), nil
	}
	return p.chamada(loc, "__DBCOPYSTRUCT", p.opcional(arq, loc), &ast.ArrayLit{Loc: loc, Elements: campos}), nil
}

// CREATE file [FROM file2] [VIA rdd] [ALIAS a] [NEW] →
// __dbCreate(file, file2, rdd, lNew, alias).
func (p *Parser) parseCreateFrom(tok lexer.Token) (ast.Statement, error) {
	loc := p.posFromToken(tok)
	p.advance() // CREATE
	arq, err := p.nomeArquivo(tok)
	if err != nil {
		return nil, err
	}
	var origem, rdd, alias ast.Expression
	novo := false
	for !fimLinha(p.peek(), tok) {
		switch c := p.peek(); {
		case p.isWord(c, "FROM"):
			p.advance()
			if origem, err = p.nomeArquivo(tok); err != nil {
				return nil, err
			}
		case p.isWord(c, "VIA"):
			p.advance()
			if rdd, err = p.parseOr(); err != nil {
				return nil, err
			}
		case p.isWord(c, "ALIAS"):
			p.advance()
			if alias, err = p.nomeOuExpr(); err != nil {
				return nil, err
			}
		case p.isWord(c, "NEW"):
			p.advance()
			novo = true
		default:
			return nil, p.erroComando(tok, c)
		}
	}
	return p.chamada(loc, "__DBCREATE", p.opcional(arq, loc), p.opcional(origem, loc), p.opcional(rdd, loc),
		&ast.BoolLit{Loc: loc, Value: novo}, p.opcional(alias, loc)), nil
}

// LIST / DISPLAY [exprs,...] [OFF] [TO PRINTER] [TO FILE f] [escopo] →
// __dbList(lOff, {blocos}, lAll, escopo, lToPrint, cToFile). LIST percorre
// todos os registros; DISPLAY, só o corrente (ou o escopo pedido).
func (p *Parser) parseListDisplay(tok lexer.Token, list bool) (ast.Statement, error) {
	loc := p.posFromToken(tok)
	p.advance()
	var blocos []ast.Expression
	var arq ast.Expression
	off, imp := false, false
	esc := &escopoDB{}
	clausula := func(t lexer.Token) bool {
		return p.isWord(t, "OFF") || p.isWord(t, "TO") || p.isWord(t, "ALL") || p.isWord(t, "REST") ||
			p.isWord(t, "NEXT") || p.isWord(t, "RECORD") || p.isWord(t, "FOR") || p.isWord(t, "WHILE")
	}
	if !fimLinha(p.peek(), tok) && !clausula(p.peek()) {
		for {
			e, err := p.parseOr()
			if err != nil {
				return nil, err
			}
			blocos = append(blocos, p.blocoDe(e, loc))
			if p.peek().Type != lexer.TOKEN_COMMA || fimLinha(p.peek(), tok) {
				break
			}
			p.advance()
		}
	}
	for !fimLinha(p.peek(), tok) {
		switch c := p.peek(); {
		case p.isWord(c, "OFF"):
			p.advance()
			off = true
		case p.isWord(c, "TO") && p.isAbrev(p.peekAt(1), "PRINTER"):
			p.advance()
			p.advance()
			imp = true
		case p.isWord(c, "TO") && p.isWord(p.peekAt(1), "FILE"):
			p.advance()
			p.advance()
			a, err := p.nomeArquivo(tok)
			if err != nil {
				return nil, err
			}
			arq = a
		default:
			ok, err := p.escopoClausula(esc)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, p.erroComando(tok, c)
			}
		}
	}
	tudo := list || esc.all
	args := []ast.Expression{&ast.BoolLit{Loc: loc, Value: off}, &ast.ArrayLit{Loc: loc, Elements: blocos},
		&ast.BoolLit{Loc: loc, Value: tudo}}
	args = append(args, p.escopoArgs(esc, loc)...)
	args = append(args, &ast.BoolLit{Loc: loc, Value: imp}, p.opcional(arq, loc))
	return p.chamada(loc, "__DBLIST", args...), nil
}

// setComArquivo: SET ALTERNATE/PRINTER/EXTRA TO <(arq)> [ADDITIVE].
func setComArquivo(t lexer.Token) bool {
	switch strings.ToUpper(t.Value) {
	case "ALTERNATE", "PRINTER", "PRINT", "EXTRA":
		return true
	}
	return false
}

// parseSetArquivo: o arquivo segue a regra do <(file)> do std.ch (nome solto
// é texto, &cVar é o valor de cVar); sem arquivo, só fecha o atual.
func (p *Parser) parseSetArquivo(setTok, nameTok lexer.Token) (ast.Statement, error) {
	loc := p.posFromToken(setTok)
	toTok := p.advance() // TO
	var args []ast.Expression
	if !fimLinha(p.peek(), toTok) && !p.isWord(p.peek(), "ADDITIVE") {
		arq, err := p.nomeArquivo(toTok)
		if err != nil {
			return nil, err
		}
		args = append(args, arq)
		if p.isWord(p.peek(), "ADDITIVE") && !fimLinha(p.peek(), toTok) {
			p.advance()
			args = append(args, &ast.BoolLit{Loc: loc, Value: true})
		}
	}
	return p.chamada(loc, "SET_"+strings.ToUpper(nameTok.Value), args...), nil
}

// macroComoTexto: no <(x)> do std.ch, `&cVar` (com ou sem o ponto final) é
// o valor de cVar e `&(expr)` é expr — não uma macro avaliada.
func (p *Parser) macroComoTexto() (ast.Expression, bool) {
	if p.peek().Type != lexer.TOKEN_AMPERSAND {
		return nil, false
	}
	save := p.pos
	e, err := p.parsePrimary()
	if m, ok := e.(*ast.MacroExp); err == nil && ok {
		return m.Expr, true
	}
	p.pos = save
	return nil, false
}
