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

package db

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// errBindUnsupported: o driver do dbaccess não implementa prepare
// (tDBConnection::PrepareStmt é stub para Postgres em 24.1 e 26.1).
var errBindUnsupported = errors.New("DBACCESS: bind não suportado pelo driver")

// dbapiBindParams monta os parâmetros do tTOPClient::SqlBind no formato
// que o AppServer usa em TCStmtQry: descritor "T/SSS/D/" de 8 bytes por
// parâmetro + "*" final, e os valores empacotados em sequência.
// T: A = texto/data (SSS bytes), F = double LE 8, L = 1 byte, X = NULL
// (2 bytes). ok=false para tipo sem mapeamento ou texto > 999 bytes
// (descritor maior que 8 bytes quebra a contagem do SqlBind) — quem
// chama cai para literais.
func dbapiBindParams(args []any) (desc string, data []byte, ok bool) {
	var d strings.Builder
	for _, a := range args {
		switch v := a.(type) {
		case nil:
			d.WriteString("X/002/0/")
			data = append(data, 0, 0)
		case string:
			if v == "" {
				v = " " // ponytail: vazio vira 1 espaço (campos Protheus são CHAR com padding)
			}
			if len(v) > 999 {
				return "", nil, false
			}
			fmt.Fprintf(&d, "A/%03d/0/", len(v))
			data = append(data, v...)
		case time.Time:
			d.WriteString("A/008/0/")
			data = append(data, v.Format("20060102")...)
		case bool:
			d.WriteString("L/001/0/")
			b := byte(0)
			if v {
				b = 1
			}
			data = append(data, b)
		default:
			f, isNum := dbapiNum(a)
			if !isNum {
				return "", nil, false
			}
			d.WriteString("F/008/0/")
			data = binary.LittleEndian.AppendUint64(data, math.Float64bits(f))
		}
	}
	d.WriteString("*")
	return d.String(), data, true
}

func dbapiNum(a any) (float64, bool) {
	switch v := a.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case int32:
		return float64(v), true
	}
	return 0, false
}

// dbapiInlineArgs troca cada '?' fora de literal/identificador entre
// aspas pelo literal SQL do argumento — mesma regra do ValToSQL do
// Protheus (texto entre aspas simples com ' dobrado; o dbaccess faz o
// parse do SQL antes de mandar ao SGBD). Quantidade de '?' diferente
// da de args é erro, nunca execução parcial.
func dbapiInlineArgs(query string, args []any) (string, error) {
	return dbapiInlineArgsBS(query, args, false)
}

// dbapiInlineArgsBS: como dbapiInlineArgs; backslash dobra também a "\" do
// texto (ambiente MySQL, onde a barra escapa dentro do literal).
func dbapiInlineArgsBS(query string, args []any, backslash bool) (string, error) {
	if len(args) == 0 {
		return query, nil
	}
	var out strings.Builder
	n := 0
	var quote byte
	for i := 0; i < len(query); i++ {
		ch := query[i]
		switch {
		case quote != 0:
			if ch == quote {
				quote = 0 // '' dentro do literal fecha e reabre: mesmo efeito
			}
		case ch == '\'' || ch == '"':
			quote = ch
		case ch == '?':
			if n >= len(args) {
				return "", fmt.Errorf("DBACCESS: mais '?' que argumentos (%d)", len(args))
			}
			lit, err := dbapiLiteralBS(args[n], backslash)
			if err != nil {
				return "", fmt.Errorf("DBACCESS: argumento %d: %v", n+1, err)
			}
			out.WriteString(lit)
			n++
			continue
		}
		out.WriteByte(ch)
	}
	if n != len(args) {
		return "", fmt.Errorf("DBACCESS: %d '?' para %d argumentos", n, len(args))
	}
	return out.String(), nil
}

func dbapiLiteral(a any) (string, error) { return dbapiLiteralBS(a, false) }

func dbapiLiteralBS(a any, backslash bool) (string, error) {
	switch v := a.(type) {
	case nil:
		return "NULL", nil
	case string:
		if strings.IndexByte(v, 0) >= 0 {
			return "", fmt.Errorf("texto com byte NUL")
		}
		return SQLString(v, backslash), nil
	case time.Time:
		return "'" + v.Format("20060102") + "'", nil
	case bool:
		if v {
			return "'T'", nil
		}
		return "'F'", nil
	}
	f, ok := dbapiNum(a)
	if !ok {
		return "", fmt.Errorf("tipo %T sem literal SQL", a)
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "", fmt.Errorf("número inválido %v", f)
	}
	return strconv.FormatFloat(f, 'f', -1, 64), nil
}
