package vm

import (
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// AdvplToSql(cFiltro, cAlias): traduz filtro AdvPL para SQL no formato que o
// Protheus devolve (medido). Campo fora do SX3 do alias, função, data ou
// lógico: "" (o Protheus também devolve "" quando não traduz).

type l10e3Tok struct {
	k string // "id", "str", "num", "op", "(", ")", "and", "or", "not", "$"
	s string
}

func l10e3Lex(f string) ([]l10e3Tok, bool) {
	var t []l10e3Tok
	for i := 0; i < len(f); {
		c := f[i]
		up := strings.ToUpper(f[i:])
		switch {
		case c == ' ' || c == '\t':
			i++
		case strings.HasPrefix(up, ".AND."):
			t, i = append(t, l10e3Tok{k: "and"}), i+5
		case strings.HasPrefix(up, ".OR."):
			t, i = append(t, l10e3Tok{k: "or"}), i+4
		case strings.HasPrefix(up, ".NOT."):
			t, i = append(t, l10e3Tok{k: "not"}), i+5
		case c == '\'' || c == '"':
			j := strings.IndexByte(f[i+1:], c)
			if j < 0 {
				return nil, false
			}
			t, i = append(t, l10e3Tok{k: "str", s: f[i+1 : i+1+j]}), i+j+2
		case c == '(' || c == ')':
			t, i = append(t, l10e3Tok{k: string(c)}), i+1
		case c == '$':
			t, i = append(t, l10e3Tok{k: "$"}), i+1
		case strings.HasPrefix(f[i:], "=="), strings.HasPrefix(f[i:], "<>"), strings.HasPrefix(f[i:], "!="),
			strings.HasPrefix(f[i:], ">="), strings.HasPrefix(f[i:], "<="):
			op := f[i : i+2]
			if op == "==" {
				op = "="
			} else if op == "!=" {
				op = "<>"
			}
			t, i = append(t, l10e3Tok{k: "op", s: op}), i+2
		case c == '!':
			t, i = append(t, l10e3Tok{k: "not"}), i+1
		case c == '=' || c == '<' || c == '>' || c == '#':
			op := string(c)
			if c == '#' {
				op = "<>"
			}
			t, i = append(t, l10e3Tok{k: "op", s: op}), i+1
		case c >= '0' && c <= '9':
			j := i
			for j < len(f) && (f[j] >= '0' && f[j] <= '9' || f[j] == '.') {
				j++
			}
			t, i = append(t, l10e3Tok{k: "num", s: f[i:j]}), j
		case c == '_' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z':
			j := i
			for j < len(f) && (f[j] == '_' || f[j] >= '0' && f[j] <= '9' || f[j]|0x20 >= 'a' && f[j]|0x20 <= 'z') {
				j++
			}
			t, i = append(t, l10e3Tok{k: "id", s: strings.ToUpper(f[i:j])}), j
		default:
			return nil, false
		}
	}
	return t, true
}

type l10e3Sql struct {
	t      []l10e3Tok
	p      int
	campos map[string]int
}

func (q *l10e3Sql) peek() string {
	if q.p < len(q.t) {
		return q.t[q.p].k
	}
	return ""
}

// expr: termos ligados por OR viram "( a ) OR ( b )".
func (q *l10e3Sql) or() (string, bool) {
	a, ok := q.and()
	if !ok || q.peek() != "or" {
		return a, ok
	}
	parts := []string{"( " + a + " )"}
	for q.peek() == "or" {
		q.p++
		b, ok := q.and()
		if !ok {
			return "", false
		}
		parts = append(parts, "( "+b+" )")
	}
	return strings.Join(parts, " OR "), true
}

func (q *l10e3Sql) and() (string, bool) {
	a, ok := q.un()
	parts := []string{a}
	for ok && q.peek() == "and" {
		q.p++
		var b string
		b, ok = q.un()
		parts = append(parts, b)
	}
	return strings.Join(parts, " AND "), ok
}

func (q *l10e3Sql) un() (string, bool) {
	switch q.peek() {
	case "not":
		q.p++
		a, ok := q.un()
		return " NOT ( " + a + " )", ok
	case "(":
		q.p++
		a, ok := q.or()
		if !ok || q.peek() != ")" {
			return "", false
		}
		q.p++
		return "( " + a + " )", true
	}
	l, lc, ok := q.oper()
	if !ok {
		return "", false
	}
	switch q.peek() {
	case "op":
		op := q.t[q.p].s
		q.p++
		r, _, ok := q.oper()
		return l + " " + op + " " + r, ok
	case "$":
		q.p++
		r, _, ok := q.oper()
		if lc > 0 {
			return "position( rpad ( " + l + "," + strconv.Itoa(lc) + ")  in ( " + r + " ))>0", ok
		}
		return "position(( " + l + " ) in ( " + r + " ))>0", ok
	}
	return "", false
}

// oper: campo do alias (devolve o tamanho), texto ou número.
func (q *l10e3Sql) oper() (string, int, bool) {
	if q.p >= len(q.t) {
		return "", 0, false
	}
	t := q.t[q.p]
	q.p++
	switch t.k {
	case "str":
		return "'" + t.s + "'", 0, true
	case "num":
		return t.s, 0, true
	case "id":
		if q.peek() == "(" {
			return "", 0, false
		}
		tam, ok := q.campos[t.s]
		return t.s, tam, ok
	}
	return "", 0, false
}

func (v *VM) registerLeva10e3Sql(n map[string]nativeFn) {
	n["ADVPLTOSQL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l10e3Str(args, 1)
		if !ok {
			return advplrt.Nil, l10eErr("type mismatch on AliasSelect (char expected on left side )", 33)
		}
		alias := strings.ToUpper(strings.TrimSpace(a))
		if tem, err := v.aliasInDic(alias); err != nil || !tem || alias == "" {
			return advplrt.Nil, l10eErr("Alias does not exist "+alias, 15)
		}
		f, _ := l10e3Str(args, 0)
		toks, ok := l10e3Lex(f)
		if !ok || len(toks) == 0 {
			return advplrt.NewString(""), nil
		}
		cs, err := v.sx3Campos(alias)
		if err != nil {
			return advplrt.Nil, err
		}
		q := &l10e3Sql{t: toks, campos: map[string]int{}}
		for _, c := range cs {
			if !c.virtual {
				q.campos[strings.ToUpper(strings.TrimSpace(c.campo))] = c.tam
			}
		}
		r, ok := q.or()
		if !ok || q.p != len(toks) {
			r = ""
		}
		return advplrt.NewString(r), nil
	}
}
