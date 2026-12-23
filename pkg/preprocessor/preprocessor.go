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
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// funcDefine é um #define função-like: `#define NOME(p1, p2) corpo`.
// Suportado porque o corpus 12.1.2510 usa macros assim de verdade
// (ex.: avgeral.prw `#define MsgStopLM( cMensagem ) ( Iif(...), ... )`).
type funcDefine struct {
	params []string
	body   string
}

// Preprocessor represents a core AdvPP type.
var tcsqlExecRe = regexp.MustCompile(`(?i)\bTCSqlExec\s*\(`)

var callProcRe = regexp.MustCompile(`(?i):\s*CallProc\s*\(`)

type Preprocessor struct {
	avisos       []Aviso
	includePaths []string
	defines      map[string]string
	funcDefines  map[string]funcDefine
	processed    map[string]bool
	deps         []string // caminhos resolvidos dos #include (na ordem)
	sqlCounter   int
	commandRules []commandRule

	// RootBoundaryLine é a linha (1-based, já no texto final pós-#include)
	// onde começa o primeiro conteúdo não-branco do ARQUIVO RAIZ, ou 0 se
	// ainda não identificada. #include cola bibliotecas auxiliares no
	// texto final ANTES desse ponto (convenção real: includes no topo do
	// arquivo) — o codegen usa isso para não deixar uma função de
	// biblioteca incluída virar o ponto de entrada implícito do programa.
	RootBoundaryLine int
}

// NewPreprocessor performs a core operation.
// Aviso do pré-processador (ex.: #include de fonte não encontrado).
type Aviso struct {
	Arquivo  string
	Linha    int
	Mensagem string
}

// Avisos devolve os avisos acumulados pelo Process, na ordem em que surgiram.
func (p *Preprocessor) Avisos() []Aviso { return p.avisos }

// Dependencias devolve os caminhos resolvidos dos #include efetivamente
// lidos (o arquivo raiz não entra — quem chama já o conhece). Serve ao
// --watch do advplc serve para recompilar quando um .ch/include muda.
func (p *Preprocessor) Dependencias() []string {
	return append([]string(nil), p.deps...)
}

func NewPreprocessor(includePaths []string) *Preprocessor {
	return &Preprocessor{
		includePaths: includePaths,
		defines:      make(map[string]string),
		funcDefines:  make(map[string]funcDefine),
		processed:    make(map[string]bool),
	}
}

// Define registra um símbolo antes do Process (opção -D da linha de comando).
func (p *Preprocessor) Define(name, value string) { p.defines[name] = value }

func (p *Preprocessor) Process(source, fileName string) (string, error) {
	return p.processFile(source, fileName, 0)
}

func (p *Preprocessor) processFile(source, fileName string, depth int) (string, error) {
	if depth > 30 {
		return "", nil
	}

	lines := strings.Split(source, "\n")
	var output strings.Builder

	i := 0
	inComment := false
	// Linhas que uma diretiva consome sem gerar saída voltam como linhas em
	// branco, para o resto do fonte manter a numeração dos erros e avisos.
	ini, tam := 0, 0
	completa := func() {
		if gerou := strings.Count(output.String()[tam:], "\n"); gerou < i-ini {
			output.WriteString(strings.Repeat("\n", i-ini-gerou))
		}
	}
	for i < len(lines) {
		completa()
		ini, tam = i, output.Len()
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		// `upper` só é usada para casar prefixos de diretiva (`#INCLUDE`,
		// `#DEFINE`, ...) ou o início de um bloco `BeginSql` — ambos
		// reconhecíveis por um prefixo curto e barato de checar. ToUpper
		// da LINHA INTEIRA (às vezes centenas de bytes: SQL embutido,
		// strings longas) para TODA linha do arquivo, mesmo as que nunca
		// poderiam bater com nada disso, era ~31% do tempo de compilação
		// de um arquivo grande em profile real — computa só quando o
		// prefixo já sugere que vale a pena.
		var upper string
		if len(trimmed) > 0 && (trimmed[0] == '#' ||
			(len(trimmed) >= 8 && strings.EqualFold(trimmed[:8], "beginsql"))) {
			upper = strings.ToUpper(trimmed)
		}

		// Dentro de comentário de bloco `/* ... */`, NADA é diretiva: um
		// `#ENDIF*/` comentado (`/*#IFDEF TOP ... #ENDIF*/`, idioma real de
		// desativar código) seria consumido como diretiva, DELETANDO o `*/`
		// e invertendo a fase de comentários do resto do arquivo. Linhas em
		// comentário passam direto, só atualizando o estado.
		if inComment {
			inComment = scanBlockComment(line, true)
			output.WriteString(line)
			output.WriteString("\n")
			i++
			continue
		}

		if strings.HasPrefix(upper, "#INCLUDE") {
			includeFile := extractIncludeFile(trimmed)
			if includeFile != "" {
				incSource, incPath, err := p.loadInclude(includeFile, filepath.Dir(fileName))
				if err != nil {
					return "", err
				}
				if incSource == "" && incPath == "" && isSourceInclude(includeFile) {
					// Fonte incluído que não existe: aviso (sai no advplc check), não
					// erro — como os terminadores órfãos (4.8.1), para não quebrar
					// programa existente com include morto. Antes sumia em silêncio.
					p.avisos = append(p.avisos, Aviso{Arquivo: fileName, Linha: i + 1,
						Mensagem: fmt.Sprintf("#include \"%s\" não encontrado (ignorado; procurado ao lado de %s e nos caminhos de include)", includeFile, fileName)})
				}
				if incSource == "" && incPath == "" && !isSourceInclude(includeFile) && !headersPadrao[strings.ToLower(filepath.Base(includeFile))] {
					// Header ausente que não é padrão embutido: o Protheus recusa
					// (Error C2090 File not found); aqui vira aviso, como o fonte acima.
					p.avisos = append(p.avisos, Aviso{Arquivo: fileName, Linha: i + 1,
						Mensagem: fmt.Sprintf("#include \"%s\" não encontrado (o Protheus recusa: Error C2090 File not found; procurado ao lado de %s e nos caminhos de include)", includeFile, fileName)})
				}
				if incSource != "" {
					processed, err := p.processFile(incSource, incPath, depth+1)
					if err != nil {
						return "", err
					}
					output.WriteString(semLinhasVazias(processed))
					output.WriteString("\n")
				}
			}
			i++
			continue
		}

		// #pragma TCSQLEXEC NUMERIC|LOGICAL: fixa o retorno de TCSqlExec no
		// resto deste arquivo (sem a diretiva, o compilador decide pelo uso).
		if strings.HasPrefix(upper, "#PRAGMA") {
			if f := strings.Fields(upper); len(f) >= 3 && f[1] == "TCSQLEXEC" {
				nome := map[string]string{"NUMERIC": "__TCSqlExecN(", "LOGICAL": "__TCSqlExecL("}[f[2]]
				if nome == "" {
					return "", fmt.Errorf("%s:%d: #pragma TCSQLEXEC aceita NUMERIC ou LOGICAL, não %q", fileName, i+1, f[2])
				}
				for j := i + 1; j < len(lines); j++ {
					lines[j] = tcsqlExecRe.ReplaceAllString(lines[j], nome)
				}
			}
			// #pragma CALLPROC EXECUTA: o CallProc do resto do arquivo executa
			// também Len/SubStr/Upper..., que o Protheus não acha pelo nome.
			if f := strings.Fields(upper); len(f) >= 3 && f[1] == "CALLPROC" {
				if f[2] != "EXECUTA" && f[2] != "PROTHEUS" {
					return "", fmt.Errorf("%s:%d: #pragma CALLPROC aceita EXECUTA ou PROTHEUS, não %q", fileName, i+1, f[2])
				}
				if f[2] == "EXECUTA" {
					for j := i + 1; j < len(lines); j++ {
						lines[j] = callProcRe.ReplaceAllString(lines[j], ":__CallProcExec(")
					}
				}
			}
			// #pragma OPERADORES XPOLIO|PROTHEUS segue até o parser (marca o fonte).
			if f := strings.Fields(upper); len(f) >= 3 && f[1] == "OPERADORES" {
				if f[2] != "XPOLIO" && f[2] != "PROTHEUS" {
					return "", fmt.Errorf("%s:%d: #pragma OPERADORES aceita XPOLIO ou PROTHEUS, não %q", fileName, i+1, f[2])
				}
				output.WriteString("#pragma OPERADORES " + f[2])
			}
			output.WriteString("\n")
			i++
			continue
		}

		if strings.HasPrefix(upper, "#DEFINE") {
			def := trimmed
			i++
			// `#define nome { valor1,;\n  valor2,; ...}` — arrays/valores
			// multi-linha via continuação com ';' no final (mesma
			// convenção usada em #command). Sem juntar, as linhas de
			// continuação vazam como código bruto (sobra "valor2," etc.
			// como se fosse uma statement de verdade). O ';' em si é só a
			// marca de continuação — precisa sair, ou sobra um separador
			// de statement inválido no meio do valor expandido (ex.:
			// dentro de um array literal `{...}`).
			for strings.HasSuffix(strings.TrimRight(def, " \t\r"), ";") {
				def = strings.TrimSuffix(strings.TrimRight(def, " \t\r"), ";")
				if i >= len(lines) {
					break
				}
				def += " " + strings.TrimSpace(lines[i])
				i++
			}
			p.parseDefine(def)
			continue
		}

		if strings.HasPrefix(upper, "#UNDEFINE") || strings.HasPrefix(upper, "#UNDEF") {
			name := extractDefineName(trimmed)
			delete(p.defines, name)
			delete(p.funcDefines, name)
			i++
			continue
		}

		if strings.HasPrefix(upper, "#IFDEF") || strings.HasPrefix(upper, "#IFNDEF") {
			isIfDef := strings.HasPrefix(upper, "#IFDEF")
			defineName := strings.TrimSpace(trimmed[6:])
			if !isIfDef {
				defineName = strings.TrimSpace(trimmed[7:])
			}
			_, defined := p.defines[defineName]

			condMatch := isIfDef == defined

			var thenLines, elseLines []string
			inElse := false
			nested := 1
			i++
			for i < len(lines) && nested > 0 {
				innerUpper := strings.ToUpper(strings.TrimSpace(lines[i]))
				if strings.HasPrefix(innerUpper, "#IFDEF") || strings.HasPrefix(innerUpper, "#IFNDEF") {
					nested++
				}
				if strings.HasPrefix(innerUpper, "#ENDIF") {
					nested--
					if nested == 0 {
						i++
						break
					}
				}
				if nested == 1 && strings.HasPrefix(innerUpper, "#ELSE") {
					inElse = true
					i++
					continue
				}
				if inElse {
					elseLines = append(elseLines, lines[i])
				} else {
					thenLines = append(thenLines, lines[i])
				}
				i++
			}

			// Recurse through the normal pipeline instead of writing the
			// picked branch's raw lines straight to output — otherwise
			// anything needing its own processing inside the guard
			// (nested #include, #define, and critically the #xcommand/
			// #xtranslate multi-line-continuation skip above) never gets
			// it. This was silently corrupting real code: a `#xtranslate
			// ... ;` template inside an `#ifndef HEADER_GUARD` block
			// (extremely common) had its raw pattern-template text,
			// escaped braces and all, fed straight to the lexer.
			branch := thenLines
			antes := 1 // a linha do #ifdef
			if !condMatch {
				branch = elseLines
				antes += len(thenLines) + 1 // o ramo do #if e o #else
			}
			if len(branch) > 0 {
				processed, err := p.processFile(strings.Join(branch, "\n"), fileName, depth+1)
				if err == nil {
					output.WriteString(strings.Repeat("\n", antes))
					output.WriteString(strings.TrimSuffix(processed, "\n"))
					output.WriteString("\n")
				}
			}
			continue
		}

		if strings.HasPrefix(upper, "#ENDIF") || strings.HasPrefix(upper, "#ELSE") {
			i++
			continue
		}

		if strings.HasPrefix(upper, "#XCOMMAND") || strings.HasPrefix(upper, "#XTRANSLATE") ||
			strings.HasPrefix(upper, "#COMMAND") || strings.HasPrefix(upper, "#TRANSLATE") {
			// Corta a palavra-chave da diretiva ("#xcommand ", "#command ",
			// ...), mantendo o resto: "STORE HEADER <cA> TO <aH> => ...".
			def := trimmed
			if sp := strings.IndexAny(def, " \t"); sp >= 0 {
				def = def[sp+1:]
			}
			i++
			// Estas definições costumam se espalhar por várias linhas
			// físicas via continuação com ';' no final (mesma convenção do
			// código normal) — junta tudo antes de compilar a regra. O ';'
			// de FIM de linha é só a marca de continuação e é removido ao
			// juntar; um ';' no meio/começo de linha é conteúdo (no lado do
			// resultado, separa dois comandos gerados) e fica. Comentário
			// `//` após o ';' é comum (`[ STYLE <n> ] ; // Styles`) e não
			// pode esconder a marca de continuação.
			def = strings.TrimRight(stripLineComment(def), " \t\r")
			trimmed = strings.TrimRight(stripLineComment(trimmed), " \t\r")
			for strings.HasSuffix(trimmed, ";") && i < len(lines) {
				def = strings.TrimSuffix(strings.TrimRight(def, " \t\r"), ";")
				trimmed = strings.TrimRight(stripLineComment(strings.TrimSpace(lines[i])), " \t\r")
				def += " " + trimmed
				i++
			}
			if rule, ok := parseCommandDef(def, strings.HasPrefix(upper, "#X")); ok {
				p.commandRules = append(p.commandRules, rule)
			}
			continue
		}

		// `BEGIN REPORT QUERY <alias>` / `END REPORT QUERY <alias> [PARAM
		// ...]` — wrapper de TReport em torno de um bloco BeginSql/EndSql
		// (documenta o alias e os parâmetros do relatório, sem sintaxe
		// própria de statement AdvPL). Sem tratamento, essas duas linhas
		// sobram como código bruto após o BeginSql/EndSql interno virar
		// AdvPL — "END REPORT QUERY x PARAM a, b" não é uma expressão
		// válida e a vírgula de PARAM quebra o parser. Vira linha em
		// branco (preserva numeração de diagnóstico do resto do arquivo).
		if len(trimmed) >= 5 && (trimmed[0]|0x20 == 'b' || trimmed[0]|0x20 == 'e') && reportQueryRe.MatchString(trimmed) {
			// A seção passa a ler a query aberta entre as duas linhas.
			if m := reportQueryObjRe.FindStringSubmatch(stripLineComment(trimmed)); m != nil {
				metodo := ":BeginQuery()"
				if strings.EqualFold(m[1], "END") {
					metodo = ":EndQuery()"
				}
				output.WriteString(strings.TrimSpace(m[2]) + metodo)
			}
			output.WriteString("\n")
			i++
			continue
		}

		if upper == "BEGINSQL" || strings.HasPrefix(upper, "BEGINSQL ") {
			i++
			alias := extractSqlAlias(stripLineComment(trimmed))
			var sqlLines []string
			for i < len(lines) {
				lu := strings.ToUpper(strings.TrimSpace(lines[i]))
				if lu == "ENDSQL" || strings.HasPrefix(lu, "ENDSQL ") {
					i++
					break
				}
				sqlLines = append(sqlLines, lines[i])
				i++
			}
			output.WriteString(p.renderSqlBlock(alias, sqlLines))
			continue
		}

		line = expSolto(line)

		// Junta a linha lógica: um ';' no fim da linha física é continuação
		// em AdvPL, e o casamento de #command precisa da linha inteira
		// (`Store COLS ... ;` + `While ...`). Preserva a contagem de linhas
		// emitindo em branco as linhas absorvidas (diagnósticos apontam
		// para a primeira linha do comando).
		joined := line
		extra := 0
		if len(p.commandRules) > 0 {
			for strings.HasSuffix(strings.TrimRight(stripLineComment(joined), " \t\r"), ";") && i+extra+1 < len(lines) {
				joined = strings.TrimSuffix(strings.TrimRight(stripLineComment(joined), " \t\r"), ";")
				joined += " " + strings.TrimSpace(lines[i+extra+1])
				extra++
			}
			// se nenhuma regra casa na linha juntada, mantém as linhas
			// físicas originais intactas (o lexer entende a continuação e
			// as posições de erro ficam exatas).
			if extra > 0 && p.applyCommandRulesDepth(joined, 0) == joined {
				joined = line
				extra = 0
			}
		}
		if depth == 0 && p.RootBoundaryLine == 0 {
			joinedTrimmed := strings.TrimSpace(joined)
			if joinedTrimmed != "" && !strings.HasPrefix(joinedTrimmed, "//") && !strings.HasPrefix(joinedTrimmed, "/*") {
				p.RootBoundaryLine = 1 + strings.Count(output.String(), "\n")
			}
		}

		processed := p.applyDefines(p.applyCommandRules(joined))
		output.WriteString(processed)
		output.WriteString("\n")
		for k := 0; k < extra; k++ {
			output.WriteString("\n")
		}
		inComment = scanBlockComment(joined, false)
		i += 1 + extra
	}

	completa()
	return output.String(), nil
}

// semLinhasVazias tira as linhas em branco de um include: as diretivas dele
// viram linhas em branco, e o include inteiro ocupa só a linha do #include.
func semLinhasVazias(s string) string {
	var b strings.Builder
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			b.WriteString(l)
			b.WriteString("\n")
		}
	}
	return strings.TrimSuffix(b.String(), "\n")
}

// scanBlockComment percorre uma linha atualizando o estado "dentro de
// comentário de bloco" (`/* ... */`), respeitando aspas e `//` fora de
// comentário. Retorna o estado ao FIM da linha.
func scanBlockComment(line string, inComment bool) bool {
	i := 0
	n := len(line)
	for i < n {
		if inComment {
			if line[i] == '*' && i+1 < n && line[i+1] == '/' {
				inComment = false
				i += 2
				continue
			}
			i++
			continue
		}
		c := line[i]
		if c == '/' && i+1 < n && line[i+1] == '/' {
			return false // resto da linha é comentário de linha
		}
		if c == '/' && i+1 < n && line[i+1] == '*' {
			inComment = true
			i += 2
			continue
		}
		if c == '"' || c == '\'' {
			j := i + 1
			for j < n && line[j] != c {
				j++
			}
			i = j + 1
			continue
		}
		i++
	}
	return inComment
}

var reportQueryRe = regexp.MustCompile(`(?i)^(BEGIN|END)\s+REPORT\s+QUERY\b`)

// reportQueryObjRe: a seção do BEGIN/END REPORT QUERY (sem a cláusula PARAM).
var reportQueryObjRe = regexp.MustCompile(`(?i)^(BEGIN|END)\s+REPORT\s+QUERY\s+(.+?)(?:\s+PARAM\b.*)?\s*$`)

var sqlAliasRe = regexp.MustCompile(`(?i)\bALIAS\s+(.+?)\s*$`)

// extractSqlAlias: a expressão do alias do BeginSql (variável, como em
// `BeginSql Alias cAlias`, ou literal `"QRY"`).
func extractSqlAlias(header string) string {
	if m := sqlAliasRe.FindStringSubmatch(header); m != nil {
		return m[1]
	}
	return ""
}

var sqlMacroRe = regexp.MustCompile(`%(\w+)(?::([^%]*))?%`)

// renderSqlBlock transforma o BeginSql...EndSql em AdvPL: a consulta é
// montada linha a linha numa string e, com ALIAS, aberta por __BEGINSQL.
// Cada %macro% vira chamada de runtime (o nome físico da tabela, a filial e
// o dialeto do banco só se conhecem na execução); macro desconhecida fica
// como está (padrão de LIKE '%ABC%'). Linhas COLUMN x AS tipo viram
// TCSetField da área aberta.
func (p *Preprocessor) renderSqlBlock(alias string, sqlLines []string) string {
	p.sqlCounter++
	varName := "__sql" + strconv.Itoa(p.sqlCounter)

	var out strings.Builder
	var cols []string
	out.WriteString(varName + " := \"\"\n")
	for _, line := range sqlLines {
		content := strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(content) == "" {
			continue
		}
		if m := sqlColumnRe.FindStringSubmatch(content); m != nil {
			cols = append(cols, sqlColumnSpec(m))
			continue
		}
		out.WriteString(varName + " += " + sqlLineToExpr(content) + " + \" \"\n")
	}
	if alias != "" {
		out.WriteString("__BEGINSQL(" + alias + ", " + varName + ", {" + strings.Join(cols, ", ") + "})\n")
	}
	return out.String()
}

// COLUMN <campo> AS <tipo>[(<tam>, <dec>)] — antes do SELECT.
var sqlColumnRe = regexp.MustCompile(`(?i)^\s*COLUMN\s+(\w+)\s+AS\s+(\w+)\s*(?:\(\s*(\d+)\s*(?:,\s*(\d+)\s*)?\))?\s*$`)

func sqlColumnSpec(m []string) string {
	tipo := map[string]string{"DATE": "D", "NUMERIC": "N", "NUMBER": "N", "LOGICAL": "L", "BOOLEAN": "L", "CHAR": "C", "CHARACTER": "C"}[strings.ToUpper(m[2])]
	if tipo == "" {
		tipo = "C"
	}
	tam, dec := m[3], m[4]
	switch {
	case tam == "" && tipo == "D":
		tam = "8"
	case tam == "" && tipo == "L":
		tam = "1"
	case tam == "":
		tam = "15"
	}
	if dec == "" {
		dec = "0"
	}
	return "{\"" + strings.ToUpper(m[1]) + "\", \"" + tipo + "\", " + tam + ", " + dec + "}"
}

// sqlLineToExpr renders one BeginSql body line as an AdvPL string
// expression, with each %macro% as a runtime call.
func sqlLineToExpr(line string) string {
	var parts []string
	last := 0
	for _, m := range sqlMacroRe.FindAllStringSubmatchIndex(line, -1) {
		name := strings.ToUpper(line[m[2]:m[3]])
		arg := ""
		if m[4] >= 0 {
			arg = strings.TrimSpace(line[m[4]:m[5]])
		}
		var expr string
		switch name {
		case "EXP":
			expr = "__SQLEXP(" + arg + ")"
		case "TABLE":
			expr = "RetSqlName(\"" + strings.ToUpper(arg) + "\")"
		case "XFILIAL":
			expr = "__SQLFIL(\"" + strings.ToUpper(arg) + "\")"
		case "NOTDEL":
			expr = "\"D_E_L_E_T_ = ' '\""
		case "NOLOCK":
			expr = "__SQLNOLOCK()"
		case "ORDER":
			t, n, _ := strings.Cut(arg, ",")
			if strings.TrimSpace(n) == "" {
				n = "1"
			}
			expr = "__SQLORDER(\"" + strings.ToUpper(strings.TrimSpace(t)) + "\", " + strings.TrimSpace(n) + ")"
		case "NOPARSER":
			expr = "\"\""
		default:
			continue // não é macro do Embedded SQL: texto da consulta
		}
		parts = append(parts, quoteSqlLit(line[last:m[0]]), expr)
		last = m[1]
	}
	parts = append(parts, quoteSqlLit(line[last:]))
	return strings.Join(parts, " + ")
}

// quoteSqlLit: literal AdvPL do trecho SQL; a aspa dupla (identificador
// entre aspas no Postgres/Oracle) entra como Chr(34), não vira aspa simples.
func quoteSqlLit(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `" + Chr(34) + "`) + `"`
}

var includeRe = regexp.MustCompile(`#include\s+[<"]([^>"]+)[>"]`)

func extractIncludeFile(line string) string {
	matches := includeRe.FindStringSubmatch(line)
	if len(matches) >= 2 {
		return matches[1]
	}
	return ""
}

func extractDefineName(line string) string {
	parts := strings.Fields(line)
	if len(parts) >= 2 {
		return parts[1]
	}
	return ""
}

func (p *Preprocessor) parseDefine(line string) {
	// Não usa SplitN(line, " ", 3): quebra com mais de um espaço entre
	// "#define" e o nome (`#define  __aNotCampos    valor`, estilo comum
	// em código real de verdade) — o split cai num campo vazio entre os
	// dois espaços e a macro fica armazenada com nome "".
	rest := strings.TrimSpace(line)
	if sp := strings.IndexAny(rest, " \t"); sp >= 0 {
		rest = rest[sp+1:]
	} else {
		rest = ""
	}
	rest = strings.TrimLeft(rest, " \t")

	// `#define NOME(p1, p2) corpo` — macro função-like: o '(' encosta no
	// nome (sem espaço). Detectar ANTES do split por espaço, senão o nome
	// sai como "NOME(" e a "substituição" injeta o corpo cru no call-site
	// (corpus 12.1.2510: MsgStopLM/MsgStopM de avgeral.prw).
	parenIdx := strings.IndexByte(rest, '(')
	spaceIdx := strings.IndexAny(rest, " \t")
	if parenIdx > 0 && (spaceIdx < 0 || parenIdx < spaceIdx) {
		name := rest[:parenIdx]
		closeIdx := matchingParen(rest, parenIdx)
		if closeIdx > 0 {
			params := splitTopLevelComma(rest[parenIdx+1 : closeIdx])
			for i := range params {
				params[i] = strings.TrimSpace(params[i])
			}
			body := strings.TrimSpace(stripTrailingLineComment(rest[closeIdx+1:]))
			if name != "" && body != "" {
				p.funcDefines[name] = funcDefine{params: params, body: body}
			}
			return
		}
	}

	nameEnd := spaceIdx
	if nameEnd < 0 {
		nameEnd = len(rest)
	}
	name := rest[:nameEnd]
	if name != "" {
		value := strings.TrimSpace(stripTrailingLineComment(strings.TrimSpace(rest[nameEnd:])))
		p.defines[name] = value
	}
}

// matchingParen devolve o índice do ')' que fecha o '(' em s[start],
// ignorando parênteses dentro de strings. -1 se não fechar.
func matchingParen(s string, start int) int {
	depth := 0
	var quote byte
	for i := start; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		switch ch {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// splitTopLevelComma divide em vírgulas fora de parênteses/strings.
func splitTopLevelComma(s string) []string {
	var out []string
	depth := 0
	var quote byte
	start := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		switch ch {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, s[start:])
	return out
}

// stripTrailingLineComment removes a `// ...` tail from a #define value.
// Without this, a very common real-world style (`#Define X "1" + Y // why`)
// stores the comment text as part of the macro's replacement value — every
// later use of X then injects a stray `//` mid-line, silently swallowing
// the rest of that physical line (this was the root cause of several
// "only fails inside a large real file" parser bugs). Quote-aware so a
// genuine `//` inside a string value (e.g. a URL) isn't mistaken for one.
func stripTrailingLineComment(s string) string {
	inString := byte(0)
	for i := 0; i < len(s)-1; i++ {
		ch := s[i]
		if inString != 0 {
			if ch == inString {
				inString = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			inString = ch
			continue
		}
		if ch == '/' && s[i+1] == '/' {
			return s[:i]
		}
	}
	return s
}

// codeMask marca as posições de `s` que estão DENTRO de literais de
// string ('...' ou "...", com escape por aspas duplicadas — `"a""b"` é
// um único literal em AdvPL). Usado para que expansão de #define nunca
// toque em texto entre aspas: `#define JURIDICA "J"` + `Set(JURIDICA,
// "JURIDICA")` não pode virar `Set("J", ""J"")` (corpus 12.1.2510).
func codeMask(s string) []bool {
	mask := make([]bool, len(s))
	var q byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if q == 0 {
			if c == '"' || c == '\'' {
				q = c
				mask[i] = true
			}
			continue
		}
		mask[i] = true
		if c == q {
			if i+1 < len(s) && s[i+1] == q {
				mask[i+1] = true
				i++
				continue
			}
			q = 0
		}
	}
	return mask
}

func (p *Preprocessor) applyDefines(line string) string {
	// Multi-passa com teto: corpos de macro função-like podem chamar
	// outras macros (`MsgStopLM` → `MsgStopM`) e defines objeto-like
	// podem referenciar defines. O teto evita loop infinito em definições
	// cíclicas patológicas.
	names := make([]string, 0, len(p.defines))
	for name := range p.defines {
		names = append(names, name)
	}
	sort.Strings(names)
	for iter := 0; iter < 10; iter++ {
		prev := line
		for _, name := range names {
			line = replaceWord(line, name, p.defines[name])
		}
		line = p.expandFuncDefines(line)
		if line == prev {
			break
		}
	}
	return line
}

// expandFuncDefines expande macros função-like `NOME(args)` na linha.
// Nomes em ordem determinística para saída reproduzível.
func (p *Preprocessor) expandFuncDefines(line string) string {
	if len(p.funcDefines) == 0 {
		return line
	}
	names := make([]string, 0, len(p.funcDefines))
	for name := range p.funcDefines {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		line = expandFuncMacro(line, name, p.funcDefines[name])
	}
	return line
}

// expandFuncMacro substitui cada ocorrência de `name(` por seu corpo com
// os parâmetros trocados pelos argumentos da chamada (mesma linha —
// chamadas multi-linha não são suportadas, limitação conhecida).
func expandFuncMacro(line, name string, fd funcDefine) string {
	var out strings.Builder
	mask := codeMask(line)
	i := 0
	for i < len(line) {
		idx := strings.Index(line[i:], name)
		if idx == -1 {
			out.WriteString(line[i:])
			break
		}
		at := i + idx
		beforeOK := at == 0 || !isWordChar(line[at-1])
		afterName := at + len(name)
		// precisa ser `name(` — '(' encostado, como no #define — e fora
		// de string literal.
		if !beforeOK || mask[at] || afterName >= len(line) || line[afterName] != '(' {
			out.WriteString(line[i : at+1])
			i = at + 1
			continue
		}
		closeIdx := matchingParen(line, afterName)
		if closeIdx < 0 {
			out.WriteString(line[i:])
			break
		}
		args := splitTopLevelComma(line[afterName+1 : closeIdx])
		for j := range args {
			args[j] = strings.TrimSpace(args[j])
		}
		body := fd.body
		for pi, param := range fd.params {
			if pi < len(args) {
				body = replaceWord(body, param, args[pi])
			}
		}
		out.WriteString(line[i:at])
		out.WriteString(body)
		i = closeIdx + 1
	}
	return out.String()
}

func replaceWord(line, old, new string) string {
	if old == "" {
		return line
	}
	mask := codeMask(line)
	var result strings.Builder
	i := 0
	for i < len(line) {
		idx := strings.Index(line[i:], old)
		if idx == -1 {
			result.WriteString(line[i:])
			break
		}
		actualIdx := i + idx
		beforeOK := actualIdx == 0 || !isWordChar(line[actualIdx-1])
		afterIdx := actualIdx + len(old)
		afterOK := afterIdx >= len(line) || !isWordChar(line[afterIdx])
		// mask[actualIdx]: ocorrência dentro de string literal não expande
		if beforeOK && afterOK && !mask[actualIdx] {
			result.WriteString(line[i:actualIdx])
			result.WriteString(new)
			i = afterIdx
		} else {
			result.WriteString(line[i : actualIdx+1])
			i = actualIdx + 1
		}
	}
	return result.String()
}

func isWordChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_'
}

// loadInclude devolve o conteúdo e o caminho resolvido do include. Procura
// primeiro no diretório do arquivo que o inclui (include aninhado relativo,
// ex.: "GEBDB_CORE.prw" dentro de src/X.prw rodado de outro diretório), depois
// nos caminhos de include e no diretório corrente. Um arquivo já incluído
// (mesmo caminho absoluto, por qualquer grafia) devolve ("", caminho, nil).
// Não encontrado: ("", "", nil).
func (p *Preprocessor) loadInclude(fileName, dirAtual string) (string, string, error) {
	dirs := []string{}
	if dirAtual != "" && !filepath.IsAbs(fileName) {
		dirs = append(dirs, dirAtual)
	}
	dirs = append(dirs, p.includePaths...)

	// Além do diretório em si, projetos reais guardam os headers em
	// subpastas convencionais ("ch/", "include/", "includes/") ao lado dos
	// fontes; e em Linux o nome no #include quase nunca bate o case do
	// arquivo em disco (fonte CP-1252 vindo de Windows) — tenta exato e
	// depois case-insensitive.
	for _, dir := range dirs {
		for _, sub := range []string{"", "ch", "include", "includes"} {
			base := dir
			if sub != "" {
				base = filepath.Join(dir, sub)
			}
			if src, path, ok := p.leInclude(filepath.Join(base, fileName)); ok {
				return src, path, nil
			}
			if found := findFileFold(base, fileName); found != "" {
				if src, path, ok := p.leInclude(found); ok {
					return src, path, nil
				}
			}
		}
	}
	if src, path, ok := p.leInclude(fileName); ok {
		return src, path, nil
	}
	// FWMVCDEF.CH ausente: as constantes do MVC (fwmvcdef_embutido.go; o
	// header do projeto, se existir, já foi achado acima e prevalece).
	if strings.EqualFold(filepath.Base(fileName), "fwmvcdef.ch") {
		key := "<embutido>/fwmvcdef.ch"
		if p.processed[key] {
			return "", key, nil
		}
		p.processed[key] = true
		return fwMvcDefEmbutido, key, nil
	}
	// SET.CH ausente: os números do Set() (setch_embutido.go).
	if strings.EqualFold(filepath.Base(fileName), "set.ch") {
		key := "<embutido>/set.ch"
		if p.processed[key] {
			return "", key, nil
		}
		p.processed[key] = true
		return setChEmbutido, key, nil
	}
	return "", "", nil
}

// leInclude lê o arquivo se existir e for texto; já incluído devolve "" com ok.
func (p *Preprocessor) leInclude(path string) (string, string, bool) {
	data, err := os.ReadFile(path)
	if err != nil || isBinary(data) {
		return "", "", false
	}
	key := strings.ToLower(path)
	if abs, err := filepath.Abs(path); err == nil {
		key = strings.ToLower(abs)
	}
	if p.processed[key] {
		return "", path, true
	}
	p.processed[key] = true
	p.deps = append(p.deps, path)
	return SourceToUTF8(data), path, true
}

// isSourceInclude: o include é um fonte (.prw/.prx/.prg/.tlpp), não um header.
func isSourceInclude(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".prw", ".prx", ".prg", ".tlpp":
		return true
	}
	return false
}

// findFileFold procura em `dir` uma entrada cujo nome case-insensitive seja
// igual a `name`. Devolve o caminho completo ou "".
func findFileFold(dir, name string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(e.Name(), name) {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}

// isBinary reports whether data looks like a compiled/compressed header
// (e.g. Aquele-Que-Não-Deve-Ser-Nomeado "#zip"-packed .ch files) rather than plain AdvPL/TLPP source.
// Such includes can't be preprocessed as text, so callers should treat them
// as unavailable rather than feeding raw bytes into the lexer.
func isBinary(data []byte) bool {
	sample := data
	if len(sample) > 512 {
		sample = sample[:512]
	}
	for _, b := range sample {
		if b == 0 {
			return true
		}
	}
	return false
}

func (p *Preprocessor) GetDefines() map[string]string {
	out := make(map[string]string, len(p.defines)+len(p.funcDefines))
	for k, v := range p.defines {
		out[k] = v
	}
	for k, v := range p.funcDefines {
		out[k] = v.body
	}
	return out
}

// expSolto troca `%exp:X%` fora de BeginSql por `(X)`: medido no Protheus,
// `"x" + %exp:cB% + "y"` vale "x" + cB + "y". Texto entre aspas fica como
// está.
func expSolto(line string) string {
	if !strings.Contains(strings.ToLower(line), "%exp:") {
		return line
	}
	var b strings.Builder
	var aspa byte
	for i := 0; i < len(line); i++ {
		c := line[i]
		if aspa != 0 {
			if c == aspa {
				aspa = 0
			}
			b.WriteByte(c)
			continue
		}
		if c == '"' || c == '\'' {
			aspa = c
			b.WriteByte(c)
			continue
		}
		if c == '%' && i+5 <= len(line) && strings.EqualFold(line[i:i+5], "%exp:") {
			if fim := strings.IndexByte(line[i+5:], '%'); fim >= 0 {
				b.WriteString("(" + line[i+5:i+5+fim] + ")")
				i += 5 + fim
				continue
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}
