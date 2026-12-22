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

// webappgen gera pkg/webapp/msgs_gen.go a partir do front-end embutido no
// webapp.so do usuário: o enum `ot` (ids das mensagens), os codecs de
// leitura/escrita (campos e tipos de cada mensagem) e os switches
// needResponse/hasResponseParams/waitMessage/isModalMessage.
//
//	go run ./tools/webappgen -so /caminho/webapp.so -o pkg/webapp/msgs_gen.go
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"log"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/advpl/compiler/pkg/webapp/frontend"
)

// goTypes mapeia os tipos primitivos do protocolo para Go, como chegam no
// caminho JSON (AJAX). Tipo novo num build futuro do front-end = erro.
var goTypes = map[string]string{
	"msint": "int64", "msuint": "int64", "msword": "int64", "mskeycode": "int64",
	"mshandlec": "int64", "mshandlef": "int64", "mshandlet": "int64", "mshandlew": "int64",
	"mscolor":  "int64",
	"msdouble": "float64", "mscoords": "float64",
	"msboolean": "bool",
	"tstring":   "string", "mschar": "string",
	"tstringlist":  "[]string",
	"tvalue":       "Value",
	"tvariantlist": "[]any",
	// ponytail: formato JSON destes ainda não observado em tráfego real —
	// ficam `any`; tipar quando uma tela usar (msint64 pode vir BigInt/string).
	"msint64": "any", "tbinarybuffer": "any", "tmemorystream": "any", "tbinarylist": "any",
	"tvariant": "any", "msdatetime": "any", "msfiletime": "any",
}

var predicates = []string{"needResponse", "hasResponseParams", "waitMessage", "isModalMessage"}

type field struct{ js, proto string }

type message struct {
	name   string
	id     uint64
	fields []field // ordem de primeira aparição
}

var (
	reID      = regexp.MustCompile(`(MS_\w+):(\d+)`)
	reNull    = regexp.MustCompile(`\bMS_NULLHANDLEC:(\d+)`)
	reCodec   = regexp.MustCompile(`((?:case ot\.MS_\w+:)+)r=e([^}]*?)(?:\bbreak\b|\})`)
	reLabel   = regexp.MustCompile(`case ot\.(MS_\w+):`)
	reRead    = regexp.MustCompile(`r\.(\w+)=t\.read_(\w+)\(`)
	reWrite   = regexp.MustCompile(`t\.write_(\w+)\(r\.(\w+)`)
	rePredRet = regexp.MustCompile(`((?:case ot\.MS_\w+:)+)return\s*(!0|!1)`)
)

func main() {
	so := flag.String("so", "", "caminho do webapp.so (SmartClient WebApp)")
	out := flag.String("o", "msgs_gen.go", "arquivo Go de saída")
	flag.Parse()
	if *so == "" {
		log.Fatal("webappgen: informe -so <webapp.so> (ou WEBAPP_SO no go generate)")
	}
	fe, err := frontend.Open(*so)
	if err != nil {
		log.Fatal(err)
	}
	js, err := fe.FrontendJS()
	if err != nil {
		log.Fatal(err)
	}
	src, stats, err := generate(js, fe.Version)
	if err != nil {
		log.Fatal("webappgen: ", err)
	}
	if err := os.WriteFile(*out, src, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "webappgen: front-end %s → %s: %s\n", fe.Version, *out, stats)
}

// object devolve o literal `name={...}` balanceando chaves (o enum `ot`).
func object(js, name string) (string, error) {
	i := strings.Index(js, name+"={MS_")
	if i < 0 {
		return "", fmt.Errorf("objeto %s não encontrado", name)
	}
	return balanced(js, i+len(name)+1)
}

func balanced(js string, open int) (string, error) {
	depth := 0
	for k := open; k < len(js); k++ {
		switch js[k] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return js[open : k+1], nil
			}
		}
	}
	return "", fmt.Errorf("chaves desbalanceadas a partir de %d", open)
}

func generate(js, version string) ([]byte, string, error) {
	ot, err := object(js, "ot")
	if err != nil {
		return nil, "", err
	}
	enum := ot
	if i := strings.Index(ot, ":function("); i >= 0 {
		enum = ot[:i]
	}
	msgs := map[string]*message{}
	var order []*message
	for _, m := range reID.FindAllStringSubmatch(enum, -1) {
		id, _ := strconv.ParseUint(m[2], 10, 32)
		if _, dup := msgs[m[1]]; dup {
			return nil, "", fmt.Errorf("%s repetido no enum", m[1])
		}
		msg := &message{name: m[1], id: id}
		msgs[m[1]] = msg
		order = append(order, msg)
	}
	if len(order) == 0 {
		return nil, "", fmt.Errorf("enum ot vazio")
	}
	nullM := reNull.FindStringSubmatch(js)
	if nullM == nil {
		return nil, "", fmt.Errorf("MS_NULLHANDLEC não encontrado")
	}

	// Codecs: cada bloco `case ot.A:case ot.B: r=e, t.read_x()…` vale para
	// todas as mensagens do grupo. Os switches de leitura e de escrita são do
	// agente binário (lê e escreve as duas direções), então não dizem quem
	// envia: os campos são a união dos dois.
	for _, c := range reCodec.FindAllStringSubmatch(js, -1) {
		reads, writes := reRead.FindAllStringSubmatch(c[2], -1), reWrite.FindAllStringSubmatch(c[2], -1)
		for _, l := range reLabel.FindAllStringSubmatch(c[1], -1) {
			msg := msgs[l[1]]
			if msg == nil {
				return nil, "", fmt.Errorf("codec de %s, que não está no enum", l[1])
			}
			for _, r := range reads {
				if err := msg.add(r[1], r[2]); err != nil {
					return nil, "", err
				}
			}
			for _, w := range writes {
				if err := msg.add(w[2], w[1]); err != nil {
					return nil, "", err
				}
			}
		}
	}

	preds := map[string][]string{}
	for _, p := range predicates {
		set, err := predicate(ot, p, msgs)
		if err != nil {
			return nil, "", err
		}
		preds[p] = set
	}

	var b bytes.Buffer
	fmt.Fprintf(&b, "// Code generated by tools/webappgen from the WebApp %s front-end; DO NOT EDIT.\n\n", version)
	b.WriteString("package webapp\n\n")
	fmt.Fprintf(&b, "// FrontendVersion é a versão do front-end de onde o protocolo foi extraído.\nconst FrontendVersion = %q\n\n", version)
	fmt.Fprintf(&b, "// MS_NULLHANDLEC é o handle nulo (je.MS_NULLHANDLEC).\nconst MS_NULLHANDLEC = %s\n\n", nullM[1])
	b.WriteString("const (\n")
	for _, m := range order {
		fmt.Fprintf(&b, "\t%s MsgType = %d\n", m.name, m.id)
	}
	b.WriteString(")\n\n")

	b.WriteString("var msgNames = map[MsgType]string{\n")
	seen := map[uint64]string{}
	for _, m := range order {
		if first, dup := seen[m.id]; dup {
			fmt.Fprintf(&b, "\t// %d também é %s (id repetido no enum; vale %s)\n", m.id, m.name, first)
			continue
		}
		seen[m.id] = m.name
		fmt.Fprintf(&b, "\t%s: %q,\n", m.name, m.name)
	}
	b.WriteString("}\n\n")

	withFields := 0
	for _, m := range order {
		if len(m.fields) > 0 {
			withFields++
		}
		m.writeStruct(&b)
	}

	b.WriteString("// NewMsg devolve uma mensagem vazia do tipo t (nil se desconhecido).\n")
	b.WriteString("func NewMsg(t MsgType) Msg {\n\tswitch t {\n")
	for _, m := range order {
		if seen[m.id] != m.name {
			continue
		}
		fmt.Fprintf(&b, "\tcase %s:\n\t\treturn &%s{}\n", m.name, goName(m.name))
	}
	b.WriteString("\t}\n\treturn nil\n}\n\n")

	for _, p := range predicates {
		fmt.Fprintf(&b, "var %s = map[MsgType]bool{\n", p)
		for _, n := range preds[p] {
			fmt.Fprintf(&b, "\t%s: true,\n", n)
		}
		b.WriteString("}\n\n")
	}

	src, err := format.Source(b.Bytes())
	if err != nil {
		return nil, "", fmt.Errorf("gofmt do código gerado: %w", err)
	}
	stats := fmt.Sprintf("%d mensagens (%d com campos), %d ids repetidos", len(order), withFields, len(order)-len(seen))
	return src, stats, nil
}

func (m *message) add(js, proto string) error {
	if _, ok := goTypes[proto]; !ok {
		return fmt.Errorf("%s.%s: tipo de protocolo desconhecido %q", m.name, js, proto)
	}
	if js == "comp" || js == "type" {
		return fmt.Errorf("%s.%s: campo colide com o envelope", m.name, js)
	}
	for _, f := range m.fields {
		if f.js != js {
			continue
		}
		if goTypes[f.proto] != goTypes[proto] {
			return fmt.Errorf("%s.%s: tipo %s num codec e %s no outro", m.name, js, f.proto, proto)
		}
		return nil
	}
	m.fields = append(m.fields, field{js, proto})
	return nil
}

func (m *message) writeStruct(b *bytes.Buffer) {
	gn := goName(m.name)
	fmt.Fprintf(b, "// %s é %s (%d).", gn, m.name, m.id)
	if len(m.fields) == 0 {
		b.WriteString(" Sem campos: só comp/type.")
	}
	fmt.Fprintf(b, "\ntype %s struct {\n", gn)
	used := map[string]bool{}
	for _, f := range m.fields {
		name := exportName(f.js)
		for used[name] {
			name += "_"
		}
		used[name] = true
		fmt.Fprintf(b, "\t%s %s `json:%q` // %s\n", name, goTypes[f.proto], f.js, f.proto)
	}
	fmt.Fprintf(b, "}\n\nfunc (%s) MsgType() MsgType { return %s }\n\n", gn, m.name)
}

// predicate lê `name:function(e){switch(e.type){case…:return!0 … default:return!1}}`.
func predicate(ot, name string, msgs map[string]*message) ([]string, error) {
	i := strings.Index(ot, name+":function(e){")
	if i < 0 {
		return nil, fmt.Errorf("ot.%s não encontrado", name)
	}
	body, err := balanced(ot, i+len(name)+len(":function(e)"))
	if err != nil {
		return nil, err
	}
	if !strings.Contains(body, "default:return!1") {
		return nil, fmt.Errorf("ot.%s: default diferente de false — semântica mudou", name)
	}
	var set []string
	for _, g := range rePredRet.FindAllStringSubmatch(body, -1) {
		if g[2] != "!0" {
			continue
		}
		for _, l := range reLabel.FindAllStringSubmatch(g[1], -1) {
			if msgs[l[1]] == nil {
				return nil, fmt.Errorf("ot.%s cita %s, fora do enum", name, l[1])
			}
			set = append(set, l[1])
		}
	}
	if len(set) == 0 {
		return nil, fmt.Errorf("ot.%s: nenhum caso true", name)
	}
	sort.Strings(set)
	return set, nil
}

func goName(ms string) string { return "Msg" + strings.TrimPrefix(ms, "MS_") }

func exportName(js string) string {
	if js == "" {
		return "F"
	}
	c := js[0]
	switch {
	case c >= 'a' && c <= 'z':
		return string(c-'a'+'A') + js[1:]
	case c >= 'A' && c <= 'Z':
		return js
	default:
		return "F" + js
	}
}
