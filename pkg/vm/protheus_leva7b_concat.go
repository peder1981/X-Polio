package vm

import "strings"

// Concatenação de texto do ChangeQuery: T-SQL concatena com "+", Oracle,
// Postgres e SQLite com "||" e MySQL com CONCAT(...). "+" também é soma
// numérica, então só se traduz a cadeia a + b + c em que algum operando é
// inequivocamente texto: literal '...', função de texto (SUBSTRING, RTRIM,
// UPPER, ...), CAST/CONVERT para tipo caractere ou grupo (...) que contém
// uma cadeia assim. Cadeia vizinha de * / - % (expressão numérica) e
// operando que o analisador não reconhece (CASE, subconsulta, "-1") ficam
// como estão. Literais '...' nunca são alterados.
//
// Diferença que a tradução não esconde: com NULL, "||" do Oracle trata como
// vazio, enquanto "+" do T-SQL, "||" do Postgres/SQLite e CONCAT do MySQL
// devolvem NULL.

type cqTok struct {
	kind byte // 's' literal, 'w' palavra/identificador, 'n' número, 'o' outro, ' ' espaço/comentário
	txt  string
}

func cqTokenize(q string) []cqTok {
	var out []cqTok
	i := 0
	isW := func(c byte) bool {
		return c == '_' || c == '@' || c == '#' || c == '$' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
	}
	for i < len(q) {
		c := q[i]
		j := i + 1
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			for j < len(q) && (q[j] == ' ' || q[j] == '\t' || q[j] == '\r' || q[j] == '\n') {
				j++
			}
			out = append(out, cqTok{' ', q[i:j]})
		case c == '-' && i+1 < len(q) && q[i+1] == '-':
			for j < len(q) && q[j] != '\n' {
				j++
			}
			out = append(out, cqTok{' ', q[i:j]})
		case c == '\'':
			for j < len(q) {
				if q[j] == '\'' {
					if j+1 < len(q) && q[j+1] == '\'' {
						j += 2
						continue
					}
					j++
					break
				}
				j++
			}
			out = append(out, cqTok{'s', q[i:j]})
		case c == '"':
			for j < len(q) && q[j] != '"' {
				j++
			}
			if j < len(q) {
				j++
			}
			out = append(out, cqTok{'w', q[i:j]})
		case c >= '0' && c <= '9':
			for j < len(q) && (q[j] >= '0' && q[j] <= '9' || q[j] == '.') {
				j++
			}
			if j < len(q) && isW(q[j]) { // 1ABC: identificador
				for j < len(q) && isW(q[j]) {
					j++
				}
				out = append(out, cqTok{'w', q[i:j]})
			} else {
				out = append(out, cqTok{'n', q[i:j]})
			}
		case isW(c):
			for j < len(q) && isW(q[j]) {
				j++
			}
			out = append(out, cqTok{'w', q[i:j]})
		default:
			out = append(out, cqTok{'o', q[i : i+1]})
		}
		i = j
	}
	return out
}

var cqKeywords = map[string]bool{
	"SELECT": true, "FROM": true, "WHERE": true, "AND": true, "OR": true, "NOT": true, "ON": true,
	"WHEN": true, "THEN": true, "ELSE": true, "CASE": true, "END": true, "BY": true, "HAVING": true,
	"SET": true, "IN": true, "AS": true, "IS": true, "LIKE": true, "BETWEEN": true, "EXISTS": true,
	"UNION": true, "ALL": true, "DISTINCT": true, "TOP": true, "VALUES": true, "JOIN": true,
	"INNER": true, "OUTER": true, "GROUP": true, "ORDER": true, "INTO": true, "UPDATE": true,
	"DELETE": true, "INSERT": true, "NULL": true, "ASC": true, "DESC": true,
}

var cqTextFuncs = map[string]bool{
	"SUBSTRING": true, "SUBSTR": true, "RTRIM": true, "LTRIM": true, "TRIM": true, "UPPER": true,
	"LOWER": true, "REPLACE": true, "REPLICATE": true, "SPACE": true, "STR": true, "LEFT": true,
	"RIGHT": true, "CONCAT": true, "CHAR": true, "CHR": true,
}

// cqSkipWs: índice do primeiro token não-espaço a partir de i na direção d.
func cqSkipWs(t []cqTok, i, d int) int {
	for i >= 0 && i < len(t) && t[i].kind == ' ' {
		i += d
	}
	return i
}

// cqMatchClose: índice do ")" que fecha o "(" em i (-1 se não há).
func cqMatchClose(t []cqTok, i int) int {
	n := 0
	for ; i < len(t); i++ {
		if t[i].kind == 'o' {
			switch t[i].txt {
			case "(":
				n++
			case ")":
				if n--; n == 0 {
					return i
				}
			}
		}
	}
	return -1
}

// cqMatchOpen: índice do "(" que abre o ")" em i (-1 se não há).
func cqMatchOpen(t []cqTok, i int) int {
	n := 0
	for ; i >= 0; i-- {
		if t[i].kind == 'o' {
			switch t[i].txt {
			case ")":
				n++
			case "(":
				if n--; n == 0 {
					return i
				}
			}
		}
	}
	return -1
}

func cqIsOp(t cqTok, s string) bool { return t.kind == 'o' && t.txt == s }

func cqIsName(t cqTok) bool { return t.kind == 'w' && !cqKeywords[strings.ToUpper(t.txt)] }

// cqLeftOperand: [início, fim] (índices de token) do operando que termina em
// j; ok=false se o que há antes do "+" não é um operando.
func cqLeftOperand(t []cqTok, j int) (int, bool) {
	if j < 0 {
		return 0, false
	}
	switch {
	case t[j].kind == 's' || t[j].kind == 'n':
		return j, true
	case cqIsOp(t[j], ")"):
		o := cqMatchOpen(t, j)
		if o < 0 {
			return 0, false
		}
		if p := cqSkipWs(t, o-1, -1); p >= 0 && cqIsName(t[p]) {
			return cqDotted(t, p), true
		}
		return o, true
	case cqIsName(t[j]):
		return cqDotted(t, j), true
	}
	return 0, false
}

// cqDotted estende para a esquerda a/b.c (qualificação por ponto).
func cqDotted(t []cqTok, p int) int {
	for p >= 2 && cqIsOp(t[p-1], ".") && cqIsName(t[p-2]) {
		p -= 2
	}
	return p
}

// cqRightOperand: índice do último token do operando que começa em j.
func cqRightOperand(t []cqTok, j int) (int, bool) {
	if j >= len(t) {
		return 0, false
	}
	switch {
	case t[j].kind == 's' || t[j].kind == 'n':
		return j, true
	case cqIsOp(t[j], "("):
		c := cqMatchClose(t, j)
		return c, c >= 0
	case cqIsName(t[j]):
		e := j
		for e+2 < len(t) && cqIsOp(t[e+1], ".") && cqIsName(t[e+2]) {
			e += 2
		}
		if n := cqSkipWs(t, e+1, 1); n < len(t) && cqIsOp(t[n], "(") {
			c := cqMatchClose(t, n)
			return c, c >= 0
		}
		return e, true
	}
	return 0, false
}

var cqCharTypes = map[string]bool{"CHAR": true, "VARCHAR": true, "NVARCHAR": true, "NCHAR": true, "TEXT": true, "VARCHAR2": true}

// cqIsText: o operando t[a..b] é inequivocamente texto.
func cqIsText(t []cqTok, a, b int) bool {
	if a == b && t[a].kind == 's' {
		return true
	}
	if !cqIsOp(t[b], ")") {
		return false
	}
	o := a
	for o <= b && !cqIsOp(t[o], "(") {
		o++
	}
	if o > b {
		return false
	}
	if o > a { // chamada de função: o nome é o último token antes do "("
		p := cqSkipWs(t, o-1, -1)
		nome := strings.ToUpper(t[p].txt)
		if cqTextFuncs[nome] {
			return true
		}
		if nome == "CAST" || nome == "CONVERT" {
			for _, x := range t[o:b] {
				if x.kind == 'w' && cqCharTypes[strings.ToUpper(x.txt)] {
					return true
				}
			}
		}
		return false
	}
	// grupo (...): texto se contém, no nível dele, "literal +" ou "+ literal"
	n := 0
	for i := o + 1; i < b; i++ {
		switch {
		case cqIsOp(t[i], "("):
			n++
		case cqIsOp(t[i], ")"):
			n--
		case n == 0 && cqIsOp(t[i], "+"):
			l, r := cqSkipWs(t, i-1, -1), cqSkipWs(t, i+1, 1)
			if (l > o && t[l].kind == 's') || (r < b && t[r].kind == 's') {
				return true
			}
		}
	}
	return false
}

func cqArith(t []cqTok, i int) bool {
	if i < 0 || i >= len(t) || t[i].kind != 'o' {
		return false
	}
	switch t[i].txt {
	case "*", "/", "-", "%", "+":
		return true
	}
	return false
}

// cqConcat reescreve as cadeias de "+" de texto de q para o banco (ORACLE,
// POSTGRES, SQLITE: "||"; MYSQL: CONCAT).
func cqConcat(q, db string) string {
	if !strings.Contains(q, "+") {
		return q
	}
	t := cqTokenize(q)
	var out strings.Builder
	emitido := 0
	for i := 0; i < len(t); i++ {
		if !cqIsOp(t[i], "+") || i < emitido {
			continue
		}
		type op struct{ a, b int }
		l, ok := cqLeftOperand(t, cqSkipWs(t, i-1, -1))
		if !ok || l < emitido {
			continue // "+" unário (ou já tratado)
		}
		ops := []op{{l, cqSkipWs(t, i-1, -1)}}
		fim, texto := i, false
		for p := i; p < len(t) && cqIsOp(t[p], "+"); {
			r := cqSkipWs(t, p+1, 1)
			e, ok := cqRightOperand(t, r)
			if !ok {
				ops = nil
				break
			}
			ops = append(ops, op{r, e})
			fim = e
			p = cqSkipWs(t, e+1, 1)
		}
		if ops == nil {
			continue
		}
		for _, o := range ops {
			texto = texto || cqIsText(t, o.a, o.b)
		}
		if !texto || cqArith(t, cqSkipWs(t, l-1, -1)) || cqArith(t, cqSkipWs(t, fim+1, 1)) {
			continue
		}
		for _, x := range t[emitido:l] {
			out.WriteString(x.txt)
		}
		partes := make([]string, len(ops))
		for k, o := range ops {
			var b strings.Builder
			for _, x := range t[o.a : o.b+1] {
				b.WriteString(x.txt)
			}
			partes[k] = cqConcat(b.String(), db) // "+" dentro de parênteses do operando
		}
		if db == "MYSQL" {
			out.WriteString("CONCAT(" + strings.Join(partes, ", ") + ")")
		} else {
			out.WriteString(strings.Join(partes, " || "))
		}
		emitido, i = fim+1, fim
	}
	for _, x := range t[emitido:] {
		out.WriteString(x.txt)
	}
	return out.String()
}
