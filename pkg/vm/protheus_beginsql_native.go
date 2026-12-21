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
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Runtime do Embedded SQL (BeginSql ... EndSql), montado pelo
// pré-processador (renderSqlBlock).

// sqlQuote: literal SQL entre aspas simples, com a aspa interna dobrada.
func sqlQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// sqlExp: %Exp:x% — caractere entra entre aspas (o "%...%" em volta marca
// trecho SQL literal), data como 'AAAAMMDD', lógico 'T'/'F', array como
// lista separada por vírgula.
func sqlExp(x advplrt.Value) string {
	switch val := x.(type) {
	case *advplrt.StringValue:
		if s := val.Val; len(s) >= 2 && strings.HasPrefix(s, "%") && strings.HasSuffix(s, "%") {
			return s[1 : len(s)-1]
		}
		return sqlQuote(val.Val)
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
			p = append(p, sqlExp(e))
		}
		return strings.Join(p, ", ")
	case *advplrt.NilValue:
		return "NULL"
	}
	return sqlQuote(advplrt.ToString(x))
}

func (v *VM) registerBeginSqlNatives(n map[string]nativeFn) {
	n["__SQLEXP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(sqlExp(getArg(args, 0))), nil
	}
	n["__SQLFIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f, err := n["XFILIAL"](args) // %xFilial% é o xFilial() do programa
		if err != nil {
			return advplrt.Nil, err
		}
		return advplrt.NewString(sqlQuote(advplrt.ToString(f))), nil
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
		dbstate.mu.Lock()
		delete(dbstate.fieldTypes, strings.ToUpper(alias)) // COLUMN da consulta anterior
		dbstate.mu.Unlock()
		if _, err := n["MPSYSOPENQUERY"]([]advplrt.Value{getArg(args, 1), advplrt.NewString(alias), getArg(args, 2)}); err != nil {
			return advplrt.Nil, fmt.Errorf("BeginSql %s: %w", alias, err)
		}
		return advplrt.Nil, nil
	}
}

// tcField aplica o TCSetField da área ao valor lido do campo: data gravada
// como AAAAMMDD, lógico T/F e número com as casas decimais pedidas.
func (v *VM) tcField(alias, field string, x advplrt.Value) advplrt.Value {
	if alias == "" {
		alias = v.currentAlias
	}
	dbstate.mu.Lock()
	ft, ok := dbstate.fieldTypes[strings.ToUpper(strings.TrimSpace(alias))][strings.ToUpper(field)]
	dbstate.mu.Unlock()
	if !ok {
		return x
	}
	switch ft.cType {
	case "D":
		if _, isDate := x.(*advplrt.DateValue); isDate {
			return x
		}
		s := strings.TrimSpace(advplrt.ToString(x))
		if len(s) >= 8 {
			if d, err := time.Parse("20060102", s[:8]); err == nil {
				return advplrt.NewDate(d)
			}
		}
		return advplrt.NewDate(time.Time{})
	case "L":
		switch strings.ToUpper(strings.TrimSpace(advplrt.ToString(x))) {
		case "T", ".T.", "1", "S", "Y", "TRUE":
			return advplrt.True
		}
		return advplrt.False
	case "N":
		f := advplrt.ToFloat(x)
		if sv, isStr := x.(*advplrt.StringValue); isStr {
			f, _ = strconv.ParseFloat(strings.TrimSpace(sv.Val), 64)
		}
		p := math.Pow(10, float64(ft.precision))
		return advplrt.NewNumber(math.Round(f*p) / p)
	}
	return x
}
