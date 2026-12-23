// X-Polio — compilador AdvPL/TLPP e toolchain
// Copyright (C) 2026 Peder Munksgaard
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package vm

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/advpl/compiler/pkg/db"
	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Runtime do Embedded SQL (BeginSql ... EndSql), montado pelo
// pré-processador (renderSqlBlock).

// sqlQuote: literal SQL entre aspas simples, com a aspa interna dobrada.
func sqlQuote(s string) string { return db.SQLString(s, false) }

// sqlBackslash diz se o servidor conectado trata "\" como escape em literal
// (MySQL sem NO_BACKSLASH_ESCAPES): então o texto vindo do programa precisa
// ter a barra dobrada, além da aspa.
func (v *VM) sqlBackslash() bool {
	if eng, ok := v.tcSQLEngine(); ok {
		if b, ok := eng.(db.BackslashEscaper); ok {
			return b.BackslashEscapes()
		}
	}
	return false
}

// sqlQuote do servidor conectado.
func (v *VM) sqlQuote(s string) string { return db.SQLString(s, v.sqlBackslash()) }

// sqlExp: %Exp:x% — caractere entra entre aspas (o "%...%" em volta marca
// trecho SQL literal), data como 'AAAAMMDD', lógico 'T'/'F', array como
// lista separada por vírgula.
func sqlExp(x advplrt.Value) string { return sqlExpQ(x, sqlQuote) }

// sqlExpQ é o sqlExp com o quoter do servidor conectado (ver VM.sqlQuote).
func sqlExpQ(x advplrt.Value, quote func(string) string) string {
	switch val := x.(type) {
	case *advplrt.StringValue:
		if s := val.Val; len(s) >= 2 && strings.HasPrefix(s, "%") && strings.HasSuffix(s, "%") {
			return s[1 : len(s)-1]
		}
		return quote(val.Val)
	case *advplrt.NumberValue:
		return strconv.FormatFloat(val.Val, 'f', -1, 64)
	case *advplrt.DateValue:
		if val.Val.IsZero() {
			return "'        '"
		}
		return "'" + val.Val.Format("20060102") + "'"
	case *advplrt.BoolValue:
		if val.Val {
			return "'T'"
		}
		return "'F'"
	case *advplrt.ArrayValue:
		var p []string
		for _, e := range val.Elements {
			p = append(p, sqlExpQ(e, quote))
		}
		return strings.Join(p, ", ")
	case *advplrt.NilValue:
		return "NULL"
	}
	return quote(advplrt.ToString(x))
}

func (v *VM) registerBeginSqlNatives(n map[string]nativeFn) {
	// ChangeQuery(cQuery): T-SQL traduzido para o banco conectado.
	n["CHANGEQUERY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(changeQuery(getArgString(args, 0, ""), v.dbName())), nil
	}
	n["__SQLEXP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(sqlExpQ(getArg(args, 0), v.sqlQuote)), nil
	}
	n["__SQLFIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f, err := n["XFILIAL"](args) // %xFilial% é o xFilial() do programa
		if err != nil {
			return advplrt.Nil, err
		}
		return advplrt.NewString(v.sqlQuote(advplrt.ToString(f))), nil
	}
	n["__SQLNOLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		db, err := n["TCGETDB"](nil)
		if err == nil && strings.EqualFold(strings.TrimSpace(advplrt.ToString(db)), "MSSQL") {
			return advplrt.NewString("WITH (NOLOCK)"), nil
		}
		return advplrt.NewString(""), nil
	}
	// %Order:SA1,n%: colunas da chave do índice n (SIX), separadas por vírgula.
	n["__SQLORDER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		ordem := fmt.Sprint(int(advplrt.ToFloat(getArg(args, 1))))
		eng, ok := v.tcSQLEngine()
		if !ok || !tableCols(eng, "SIX")["CHAVE"] {
			return advplrt.Nil, fmt.Errorf("%%Order:%s%%: sem dicionário de índices (SIX)", alias)
		}
		rows, err := eng.QueryRows("SELECT CHAVE FROM SIX WHERE INDICE = ? AND ORDEM = ?", alias, ordem)
		if err != nil || len(rows) == 0 {
			return advplrt.Nil, fmt.Errorf("%%Order:%s,%s%%: índice não encontrado no SIX", alias, ordem)
		}
		var cols []string
		for _, p := range keyParts(rows[0]["CHAVE"]) {
			cols = append(cols, mvcFieldOf(p))
		}
		return advplrt.NewString(strings.Join(cols, ", ")), nil
	}
	// __BEGINSQL(cAlias, cQuery, aColunas): abre a consulta na área do alias
	// (fecha antes a área de mesmo nome), com TCSetField das colunas.
	n["__BEGINSQL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias := strings.TrimSpace(getArgString(args, 0, ""))
		if alias == "" {
			return advplrt.Nil, fmt.Errorf("BeginSql: alias vazio")
		}
		if sel, err := n["SELECT"]([]advplrt.Value{advplrt.NewString(alias)}); err == nil && advplrt.ToFloat(sel) > 0 {
			v.currentAlias = alias // DbCloseArea fecha a área corrente
			if _, err := n["DBCLOSEAREA"](nil); err != nil {
				return advplrt.Nil, err
			}
		}
		delete(v.fieldTypes, strings.ToUpper(alias)) // COLUMN da consulta anterior
		if _, err := n["MPSYSOPENQUERY"]([]advplrt.Value{getArg(args, 1), advplrt.NewString(alias), getArg(args, 2)}); err != nil {
			return advplrt.Nil, advplrt.NewError(fmt.Sprintf("BeginSql %s: %v", alias, err)) // capturável por Try
		}
		return advplrt.Nil, nil
	}
}

// tcField aplica o TCSetField da área ao valor lido do campo: data gravada
// como AAAAMMDD ou AAAA-MM-DD, lógico T/F e número com as casas decimais
// pedidas. Valor que não converte é erro (parse silencioso esconde dado
// errado); vazio vira o valor vazio do tipo.
func (v *VM) tcField(alias, field string, x advplrt.Value) (advplrt.Value, error) {
	if alias == "" {
		alias = v.currentAlias
	}
	ft, ok := v.fieldTypes[strings.ToUpper(strings.TrimSpace(alias))][strings.ToUpper(field)]
	if !ok {
		return x, nil
	}
	switch x.(type) {
	case *advplrt.DateValue, *advplrt.NilValue:
		return x, nil
	case *advplrt.BoolValue:
		if ft.cType == "L" {
			return x, nil
		}
	case *advplrt.NumberValue:
		if ft.cType == "N" {
			p := math.Pow(10, float64(ft.precision))
			return advplrt.NewNumber(math.Round(advplrt.ToFloat(x)*p) / p), nil
		}
	}
	s := strings.TrimSpace(advplrt.ToString(x))
	bad := func() (advplrt.Value, error) {
		return advplrt.Nil, fmt.Errorf("TCSetField %s->%s (%s): valor %q não converte", alias, field, ft.cType, s)
	}
	switch ft.cType {
	case "D":
		if s == "" {
			return advplrt.NewDate(time.Time{}), nil
		}
		for _, layout := range []string{"20060102", "2006-01-02"} {
			if len(s) >= len(layout) {
				if d, err := time.Parse(layout, s[:len(layout)]); err == nil {
					return advplrt.NewDate(d), nil
				}
			}
		}
		return bad()
	case "L":
		switch strings.ToUpper(s) {
		case "T", ".T.", "1", "S", "Y", "TRUE":
			return advplrt.True, nil
		case "", "F", ".F.", "0", "N", "FALSE":
			return advplrt.False, nil
		}
		return bad()
	case "N":
		if s == "" {
			return advplrt.NewNumber(0), nil
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return bad()
		}
		p := math.Pow(10, float64(ft.precision))
		return advplrt.NewNumber(math.Round(f*p) / p), nil
	}
	return x, nil
}

// Tradução do ChangeQuery: os fontes Protheus escrevem em T-SQL; cada banco
// recebe os nomes de função dele. Só fora dos literais '...'.
// Troca nomes de função, tira WITH (NOLOCK) e traduz a concatenação de texto
// com "+" (cqConcat: só os casos inequívocos, nunca soma numérica).
var cqRules = map[string][][2]string{
	"ORACLE":   {{`ISNULL\s*\(`, "NVL("}, {`SUBSTRING\s*\(`, "SUBSTR("}, {`LEN\s*\(`, "LENGTH("}, {`GETDATE\s*\(\s*\)`, "SYSDATE"}},
	"POSTGRES": {{`ISNULL\s*\(`, "COALESCE("}, {`LEN\s*\(`, "LENGTH("}, {`GETDATE\s*\(\s*\)`, "CURRENT_TIMESTAMP"}},
	"MYSQL":    {{`ISNULL\s*\(`, "IFNULL("}, {`LEN\s*\(`, "CHAR_LENGTH("}, {`GETDATE\s*\(\s*\)`, "NOW()"}},
	"SQLITE":   {{`ISNULL\s*\(`, "IFNULL("}, {`SUBSTRING\s*\(`, "SUBSTR("}, {`LEN\s*\(`, "LENGTH("}, {`GETDATE\s*\(\s*\)`, "CURRENT_TIMESTAMP"}},
}

var (
	cqCompiled = map[string][]*regexp.Regexp{}
	cqNolock   = regexp.MustCompile(`(?i)\s*WITH\s*\(\s*NOLOCK\s*\)`)
	cqLiteral  = regexp.MustCompile(`'(?:[^']|'')*'`)
)

func init() {
	for db, rs := range cqRules {
		for _, r := range rs {
			cqCompiled[db] = append(cqCompiled[db], regexp.MustCompile(`(?i)\b`+r[0]))
		}
	}
}

func changeQuery(q, db string) string {
	db = strings.ToUpper(db)
	for _, k := range []string{"ORACLE", "POSTGRES", "SQLITE", "MYSQL", "MARIADB"} {
		if strings.Contains(db, k) {
			db = k
		}
	}
	if db == "MARIADB" {
		db = "MYSQL"
	}
	rs, ok := cqCompiled[db]
	if !ok {
		return q // MSSQL ou banco desconhecido: T-SQL já é o dialeto
	}
	q = cqConcat(q, db)
	conv := func(seg string) string {
		seg = cqNolock.ReplaceAllString(seg, "")
		for i, re := range rs {
			seg = re.ReplaceAllLiteralString(seg, cqRules[db][i][1])
		}
		return seg
	}
	var out strings.Builder
	last := 0
	for _, m := range cqLiteral.FindAllStringIndex(q, -1) {
		out.WriteString(conv(q[last:m[0]]))
		out.WriteString(q[m[0]:m[1]])
		last = m[1]
	}
	out.WriteString(conv(q[last:]))
	return out.String()
}

// dbName: o banco da conexão ativa (TCGetDB, ou o engine local).
func (v *VM) dbName() string {
	if r, err := v.natives["TCGETDB"].Fn(nil); err == nil && strings.TrimSpace(advplrt.ToString(r)) != "" {
		return advplrt.ToString(r)
	}
	if eng, ok := v.tcSQLEngine(); ok {
		if n, ok := eng.(interface{ DBName() string }); ok {
			return n.DBName()
		}
	}
	return ""
}
