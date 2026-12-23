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
package preprocessor

import (
	"strings"
)

// AdvPL ASP (.aph): HTML com AdvPL embutido. O Protheus compila Nome.aph como
// a função H_Nome(), que devolve o HTML. Aqui o .aph vira, antes do lexer, o
// AdvPL equivalente: cada trecho de HTML é concatenado num acumulador local e
// cada <% código %> entra verbatim; <%= expr %> concatena cValToChar(expr).
//
// Invariante: cada linha do .aph vira exatamente UMA linha de AdvPL (as
// instruções de uma mesma linha são separadas por ';' no meio da linha), para
// que as mensagens de erro apontem a linha do .aph original. O cabeçalho
// "Function H_Nome()" entra na primeira linha que não seja diretiva (#include,
// #define... precisam ficar sozinhas na linha) e o "Return" depois da última.

const aphAcc = "__cAph"

// IsAPH diz se o nome de arquivo é um AdvPL ASP (.aph, qualquer caixa).
func IsAPH(path string) bool {
	return len(path) > 4 && strings.EqualFold(path[len(path)-4:], ".aph")
}

// APHFuncName devolve o nome da função gerada para o arquivo: H_<base sem extensão>.
// Caracteres fora de [A-Za-z0-9_] viram "_" (não medido no Protheus).
func APHFuncName(path string) string {
	base := path
	if i := strings.LastIndexAny(base, `/\`); i >= 0 {
		base = base[i+1:]
	}
	if len(base) > 4 && strings.EqualFold(base[len(base)-4:], ".aph") {
		base = base[:len(base)-4]
	}
	var b strings.Builder
	for _, r := range base {
		if r == '_' || (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return "H_" + b.String()
}

// APHToAdvPL converte o texto de um .aph (já em UTF-8) no AdvPL da função
// H_<name>. name é o nome-base do arquivo (com ou sem extensão).
func APHToAdvPL(src, name string) string {
	fn := APHFuncName(name)
	if !IsAPH(name) {
		fn = APHFuncName(name + ".aph")
	}
	var out strings.Builder
	headerDone := false
	inCode, inExpr := false, false
	var expr strings.Builder

	for _, raw := range strings.SplitAfter(src, "\n") {
		if raw == "" {
			continue
		}
		nl := ""
		line := raw
		if strings.HasSuffix(line, "\r\n") {
			nl, line = "\r\n", line[:len(line)-2]
		} else if strings.HasSuffix(line, "\n") {
			nl, line = "\n", line[:len(line)-1]
		}

		var parts []string
		var html strings.Builder
		// Medido no Protheus: toda linha de HTML termina em CRLF; linha só com
		// código (e espaços) não gera saída; texto antes de um <% %> fecha a
		// linha de saída ali mesmo. <%= %> não quebra.
		iniEmCodigo := inCode || inExpr
		temTexto, temCodigo := false, false
		var idxHTML []int
		flushHTML := func() {
			if html.Len() > 0 {
				if strings.TrimSpace(html.String()) != "" {
					temTexto = true
				}
				idxHTML = append(idxHTML, len(parts))
				parts = append(parts, aphAcc+" += "+aphLiteral(html.String()))
				html.Reset()
			}
		}
		rest := line
		for {
			if inExpr || inCode {
				fim := strings.Index(rest, "%>")
				if fim < 0 {
					if inExpr {
						expr.WriteString(rest)
						parts = append(parts, expr.String()+" ;")
						expr.Reset() // a continuação da expressão segue na próxima linha, após o ';'
					} else if strings.TrimSpace(rest) != "" {
						parts = append(parts, rest)
					}
					rest = ""
					break
				}
				if inExpr {
					expr.WriteString(rest[:fim])
					parts = append(parts, expr.String()+" )")
					expr.Reset()
					inExpr = false
				} else if strings.TrimSpace(rest[:fim]) != "" {
					parts = append(parts, rest[:fim])
				}
				if inCode {
					temCodigo = true
				} else {
					temTexto = true
				}
				inCode = false
				rest = rest[fim+2:]
				continue
			}
			ini := strings.Index(rest, "<%")
			if ini < 0 {
				html.WriteString(rest)
				break
			}
			html.WriteString(rest[:ini])
			if !strings.HasPrefix(rest[ini+2:], "=") && !strings.HasPrefix(rest[ini+2:], "%") && html.Len() > 0 {
				html.WriteString("\r\n")
			}
			flushHTML()
			rest = rest[ini+2:]
			if strings.HasPrefix(rest, "=") {
				rest = rest[1:]
				inExpr = true
				expr.WriteString(aphAcc + " += cValToChar( ")
			} else {
				inCode = true
			}
		}
		// quebra de linha em modo HTML faz parte do texto
		if !inCode && !inExpr {
			if nl != "" || line != "" {
				html.WriteString("\r\n")
			}
			flushHTML()
		}
		if temCodigo && !temTexto && !iniEmCodigo {
			// linha só de código: o HTML (espaços) e o fim de linha somem
			for _, i := range idxHTML {
				parts[i] = aphAcc + ` += ""`
			}
		}
		text := strings.Join(parts, " ; ")
		if !headerDone && !strings.HasPrefix(strings.TrimSpace(text), "#") {
			cab := "Function " + fn + "() ; Local " + aphAcc + " := \"\""
			if strings.TrimSpace(text) != "" {
				text = cab + " ; " + text
			} else {
				text = cab
			}
			headerDone = true
		}
		out.WriteString(text)
		out.WriteString("\n")
	}
	if !headerDone {
		out.WriteString("Function " + fn + "() ; Local " + aphAcc + " := \"\"\n")
	}
	out.WriteString("Return " + aphAcc + "\n")
	return out.String()
}

// aphLiteral escreve o texto como expressão AdvPL de string. AdvPL não tem
// escape dentro de literal: se o texto tem ' e ", as aspas duplas saem como
// '"' entre pedaços; CR e LF saem como Chr(13)/Chr(10).
func aphLiteral(s string) string {
	var pieces []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		pieces = append(pieces, aphQuote(cur.String()))
		cur.Reset()
	}
	for _, r := range s {
		switch r {
		case '\r':
			flush()
			pieces = append(pieces, "Chr(13)")
		case '\n':
			flush()
			pieces = append(pieces, "Chr(10)")
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return strings.Join(pieces, " + ")
}

func aphQuote(s string) string {
	if !strings.Contains(s, `"`) {
		return `"` + s + `"`
	}
	if !strings.Contains(s, "'") {
		return "'" + s + "'"
	}
	chunks := strings.Split(s, `"`)
	var p []string
	for i, c := range chunks {
		if i > 0 {
			p = append(p, `'"'`)
		}
		if c != "" {
			p = append(p, `"`+c+`"`)
		}
	}
	return strings.Join(p, " + ")
}
