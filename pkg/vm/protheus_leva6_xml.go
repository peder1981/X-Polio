package vm

import (
	"encoding/xml"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	advplrt "github.com/advpl/compiler/pkg/runtime"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/htmlindex"
)

// Leva 6 — grupo xml: XmlParser/XmlParserFile fiéis ao Protheus, XmlNode2Arr,
// XmlSaveStr, FInfo, _SetNamedPrvt e _SetOwnerPrvt (medidos nas sondas
// XP6XML1..XP6XML9).

// l6xmlNo é o estado guardado em ObjectValue.Native de cada nó do XmlParser:
// o nó pai (o XmlNode2Arr troca a propriedade do pai).
type l6xmlNo struct{ parent *advplrt.ObjectValue }

var l6xmlEncRe = regexp.MustCompile(`(?i)^\s*<\?xml[^>]*encoding\s*=\s*["']([^"']+)["']`)

// l6xmlEntrada devolve o texto em UTF-8. Strings do VM já são Unicode; bytes
// inválidos em UTF-8 (arquivo ou string vinda de CP-1252) são decodificados
// pelo charset declarado, ou CP-1252 (o Protheus aceita os dois sem erro).
func l6xmlEntrada(raw []byte) string {
	raw = []byte(strings.TrimPrefix(string(raw), "\xef\xbb\xbf"))
	if utf8.Valid(raw) {
		return string(raw)
	}
	if m := l6xmlEncRe.FindSubmatch(raw); m != nil {
		if enc, err := htmlindex.Get(string(m[1])); err == nil {
			if out, err := enc.NewDecoder().Bytes(raw); err == nil {
				return string(out)
			}
		}
	}
	out, _ := charmap.Windows1252.NewDecoder().Bytes(raw)
	return string(out)
}

func l6xmlQName(n xml.Name) string {
	if n.Space != "" {
		return n.Space + ":" + n.Local
	}
	return n.Local
}

func l6xmlNomeValido(s string) bool {
	if s == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(s)
	return r == '_' || r == ':' || unicode.IsLetter(r)
}

var l6xmlEntRe = regexp.MustCompile(`&([^;\s]*)`)

// l6xmlErroGo traduz o erro do decoder do Go para a mensagem do Protheus.
func l6xmlErroGo(err error) string {
	msg := err.Error()
	if se, ok := err.(*xml.SyntaxError); ok {
		msg = se.Msg
	}
	if strings.Contains(msg, "invalid character entity") {
		if m := l6xmlEntRe.FindStringSubmatch(msg); m != nil {
			return "Entity '" + m[1] + "' not defined\n"
		}
	}
	if strings.Contains(msg, "invalid XML name") || (strings.Contains(msg, "name") && strings.Contains(msg, "element")) {
		return "xmlParseStartTag: invalid element name\n"
	}
	return msg + "\n"
}

type l6xmlQuadro struct {
	qn    string
	line  int
	node  *advplrt.ObjectValue
	text  strings.Builder
	ordem []string
	kids  map[string][]advplrt.Value
}

func (q *l6xmlQuadro) add(key string, val advplrt.Value) {
	if _, ok := q.kids[key]; !ok {
		q.ordem = append(q.ordem, key)
	}
	q.kids[key] = append(q.kids[key], val)
}

func (q *l6xmlQuadro) fecha() {
	q.node.SetProp("TEXT", advplrt.NewString(q.text.String()))
	for _, k := range q.ordem {
		vals := q.kids[k]
		if len(vals) == 1 {
			q.node.SetProp(k, vals[0])
		} else {
			q.node.SetProp(k, advplrt.NewArray(vals))
		}
	}
}

func l6xmlNovoNo(real, tipo, texto string, pai *advplrt.ObjectValue) *advplrt.ObjectValue {
	n := advplrt.NewObject("XMLNODE", nil)
	n.Native = &l6xmlNo{parent: pai}
	n.SetProp("REALNAME", advplrt.NewString(real))
	n.SetProp("TYPE", advplrt.NewString(tipo))
	n.SetProp("TEXT", advplrt.NewString(texto))
	return n
}

// l6xmlParse monta a árvore como o XmlParser do Protheus: atributos viram
// propriedades _NOME (TYPE "ATT"), elementos TYPE "NOD", nomes repetidos viram
// array, o TEXT é a concatenação crua dos trechos de texto/CDATA do nó. Em erro
// devolve a mensagem; com conteúdo depois da raiz devolve o documento e a
// mensagem.
func l6xmlParse(src string) (*advplrt.ObjectValue, string) {
	dec := xml.NewDecoder(strings.NewReader(src))
	dec.Strict = true
	dec.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	doc := advplrt.NewObject("XMLDOCUMENT", nil)
	var stack []*l6xmlQuadro
	fim := false
	const extra = "Extra content at the end of the document\n"
	const semRaiz = "Start tag expected, '<' not found\n"
	for {
		tok, err := dec.RawToken()
		if err != nil {
			switch {
			case err == io.EOF && len(stack) > 0:
				t := stack[len(stack)-1]
				return nil, "Premature end of data in tag " + t.qn + " line " + l6xmlItoa(t.line) + "\n"
			case err == io.EOF && !fim:
				return nil, semRaiz
			case err == io.EOF:
				return doc, ""
			case fim:
				return doc, extra
			}
			return nil, l6xmlErroGo(err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if fim {
				return doc, extra
			}
			qn := l6xmlQName(t.Name)
			if !l6xmlNomeValido(qn) {
				return nil, "xmlParseStartTag: invalid element name\n"
			}
			pai := doc
			if len(stack) > 0 {
				pai = stack[len(stack)-1].node
			}
			ln, _ := dec.InputPos()
			q := &l6xmlQuadro{qn: qn, line: ln, node: l6xmlNovoNo(qn, "NOD", "", pai), kids: map[string][]advplrt.Value{}}
			vistos := map[string]bool{}
			for _, a := range t.Attr {
				an := l6xmlQName(a.Name)
				if vistos[an] {
					return nil, "Attribute " + an + " redefined\n"
				}
				vistos[an] = true
				// o Protheus devolve o '&' do valor já como "&#38;"
				q.add(xmlPropName("_", an), l6xmlNovoNo(an, "ATT", strings.ReplaceAll(a.Value, "&", "&#38;"), q.node))
			}
			stack = append(stack, q)
		case xml.EndElement:
			if len(stack) == 0 {
				return nil, l6xmlErroGo(&xml.SyntaxError{Msg: "unexpected end element </" + t.Name.Local + ">"})
			}
			q := stack[len(stack)-1]
			if qn := l6xmlQName(t.Name); qn != q.qn {
				return nil, "Opening and ending tag mismatch: " + q.qn + " line 0 and " + qn + "\n"
			}
			q.fecha()
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				doc.SetProp(xmlPropName("_", q.qn), q.node)
				fim = true
			} else {
				stack[len(stack)-1].add(xmlPropName("_", q.qn), q.node)
			}
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].text.Write(t)
			} else if strings.TrimSpace(string(t)) != "" {
				if fim {
					return doc, extra
				}
				return nil, semRaiz
			}
		}
	}
}

func l6xmlItoa(n int) string { return advplrt.ToString(advplrt.NewNumber(float64(n))) }

// l6xmlArgC exige string (ou, para a posição opcional ausente, nada): o Protheus
// aborta com "argument #n error, expected C->U" para outro tipo, inclusive Nil.
func l6xmlArgC(args []advplrt.Value, i int, fn string) error {
	if i >= len(args) {
		return nil
	}
	if _, ok := args[i].(*advplrt.StringValue); !ok {
		return advplrt.NewError("argument #" + l6xmlItoa(i) + " error, expected C->U,  function " + fn)
	}
	return nil
}

func (v *VM) l6xmlParserNative(args []advplrt.Value, arquivo bool) (advplrt.Value, error) {
	fn := "XmlParser"
	if arquivo {
		fn = "XmlParserFile"
	}
	for i := 0; i < 2; i++ {
		if err := l6xmlArgC(args, i, fn); err != nil {
			return nil, err
		}
	}
	arg := getArgString(args, 0, "")
	var raw []byte
	if arquivo {
		path := strings.TrimSpace(arg)
		if path == "" {
			v.gravaRefArg(2, advplrt.NewString(""))
			return advplrt.Nil, nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			v.gravaRefArg(2, advplrt.NewString("File not found : "+path))
			return advplrt.Nil, nil
		}
		raw = data
	} else {
		if strings.TrimSpace(arg) == "" {
			v.gravaRefArg(2, advplrt.NewString(""))
			return advplrt.Nil, nil
		}
		raw = []byte(arg)
	}
	doc, msg := l6xmlParse(l6xmlEntrada(raw))
	v.gravaRefArg(2, advplrt.NewString(msg))
	if doc == nil {
		return advplrt.Nil, nil
	}
	return doc, nil
}

// l6xmlEsc: escape do XmlSaveStr (medido): & < > " e ' (&#39;); CR não é escapado.
var l6xmlEscR = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// l6xmlSerial escreve o nó. strip (padrão do XmlSaveStr) devolve só o miolo:
// os atributos, mais ">" e os filhos quando há as duas coisas; sem o nome do
// nó e sem o texto. ponytail: o Protheus escreve os atributos em ordem de hash
// do nome (não reproduzível); aqui saem na ordem do documento.
func l6xmlSerial(n *advplrt.ObjectValue, strip bool) string {
	nome := advplrt.ToString(n.Props["REALNAME"])
	var attrs, kids strings.Builder
	for _, k := range n.Keys {
		switch k {
		case "REALNAME", "TYPE", "TEXT":
			continue
		}
		var lista []advplrt.Value
		switch x := n.Props[k].(type) {
		case *advplrt.ObjectValue:
			lista = []advplrt.Value{x}
		case *advplrt.ArrayValue:
			lista = x.Elements
		}
		for _, e := range lista {
			c, ok := e.(*advplrt.ObjectValue)
			if !ok {
				continue
			}
			if advplrt.ToString(c.Props["TYPE"]) == "ATT" {
				attrs.WriteString(" " + advplrt.ToString(c.Props["REALNAME"]) + `="` + l6xmlEscR.Replace(advplrt.ToString(c.Props["TEXT"])) + `"`)
			} else {
				kids.WriteString(l6xmlSerial(c, false))
			}
		}
	}
	if strip {
		if attrs.Len() > 0 && kids.Len() > 0 {
			return attrs.String() + ">" + kids.String()
		}
		return attrs.String() + kids.String()
	}
	return "<" + nome + attrs.String() + ">" + kids.String() + l6xmlEscR.Replace(advplrt.ToString(n.Props["TEXT"])) + "</" + nome + ">"
}

func (v *VM) registerLeva6XML(n map[string]nativeFn) {
	// XmlNode2Arr(oNode, cName): troca, no nó pai, a propriedade cName (sem
	// diferenciar maiúsculas) por um array de um elemento. .T. se converteu;
	// .F. se o nó já é array, não é nó ou cName não é a propriedade dele.
	// A variável do chamador não muda (medido: só o pai).
	n["XMLNODE2ARR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := l6xmlArgC(args, 1, "XmlNode2Arr"); err != nil {
			return nil, err
		}
		if len(args) < 2 {
			return nil, advplrt.NewError("argument #1 error, expected C->U,  function XmlNode2Arr")
		}
		no, ok := getArg(args, 0).(*advplrt.ObjectValue)
		if !ok {
			return advplrt.False, nil
		}
		info, ok := no.Native.(*l6xmlNo)
		if !ok {
			return nil, advplrt.NewError("unable to add node on first level of object xml in file ../../../advpl/webfuncs.inl at line 4137\n")
		}
		key := strings.ToUpper(strings.TrimSpace(advplrt.ToString(args[1])))
		if cur, ok := info.parent.Props[key].(*advplrt.ObjectValue); !ok || cur != no {
			return advplrt.False, nil
		}
		info.parent.SetProp(key, advplrt.NewArray([]advplrt.Value{no}))
		return advplrt.True, nil
	}

	// XmlSaveStr(oNode, [lMiolo]): texto XML do nó (ou do array de nós). Por
	// padrão (.T.) devolve só o miolo, sem "<nome" nem "</nome>"; .F. devolve o
	// nó inteiro. Sem TYPE (documento do XmlParser, Nil, texto) é erro.
	n["XMLSAVESTR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		strip := true
		if len(args) > 1 {
			switch x := args[1].(type) {
			case *advplrt.BoolValue:
				strip = x.Val
			case *advplrt.NumberValue:
			default:
				return nil, advplrt.NewError("type mismatch on +")
			}
		}
		var nos []*advplrt.ObjectValue
		switch x := getArg(args, 0).(type) {
		case *advplrt.ObjectValue:
			nos = []*advplrt.ObjectValue{x}
		case *advplrt.ArrayValue:
			for _, e := range x.Elements {
				if o, ok := e.(*advplrt.ObjectValue); ok {
					nos = append(nos, o)
				}
			}
		}
		if len(nos) == 0 {
			return nil, advplrt.NewError("invalid property TYPE on XMLSAVESTR(XMLXFUN.PRW)")
		}
		var b strings.Builder
		for _, o := range nos {
			if _, ok := o.Props["TYPE"]; !ok {
				return nil, advplrt.NewError("invalid property TYPE on XMLSAVESTR(XMLXFUN.PRW)")
			}
			b.WriteString(l6xmlSerial(o, strip))
		}
		return advplrt.NewString(b.String()), nil
	}

	// FInfo(@aInfo, [cFil]): dados da filial na SM0 em 29 posições (larguras
	// medidas). Filial inexistente: array em branco e .F.
	n["FINFO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, _, _, err := v.l6uFilial("", "", args, 99, 1)
		if err != nil {
			return nil, catchable(err)
		}
		cols := [30]string{1: "M0_FILIAL", 2: "M0_NOME", 3: "M0_NOMECOM", 4: "M0_ENDCOB", 5: "M0_CIDCOB",
			6: "M0_ESTCOB", 7: "M0_CEPCOB", 8: "M0_CGC", 9: "M0_INSC", 10: "M0_TEL", 11: "M0_FAX",
			13: "M0_BAIRCOB", 14: "M0_COMPCOB"}
		larg := [30]int{1: 41, 40, 60, 60, 60, 2, 8, 14, 14, 14, 14, 1, 35, 25, -1, 7, 4, 8, 7, 4, 2, -1, 1, 1, 1, 14, 0, -1, 0}
		out := make([]advplrt.Value, 0, 29)
		for i := 1; i <= 29; i++ {
			if larg[i] < 0 {
				out = append(out, advplrt.NewNumber(0))
				continue
			}
			s := ""
			if r != nil && cols[i] != "" {
				s = strings.TrimRight(rowGet(r, cols[i]), " ")
			}
			if len(s) > larg[i] {
				s = s[:larg[i]]
			}
			out = append(out, advplrt.NewString(s+strings.Repeat(" ", larg[i]-len(s))))
		}
		v.gravaRefArg(0, advplrt.NewArray(out))
		return advplrt.NewBool(r != nil), nil
	}

	// _SetOwnerPrvt(cNome, xValor): Private no escopo de quem chamou a função
	// atual (sobrevive ao retorno dela; some quando o chamador retorna).
	n["_SETOWNERPRVT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		if nome == "" {
			return advplrt.Nil, nil
		}
		i := len(v.frames) - 2
		if i < 0 {
			i = len(v.frames) - 1
		}
		v.l6xmlPrvtFrame(i, nome, advplrt.Deref(getArg(args, 1)))
		return advplrt.Nil, nil
	}

	// _SetNamedPrvt(cNome, xValor, cFuncao): Private no escopo da função cFuncao
	// da pilha de chamadas (mais próxima). Função fora da pilha é erro.
	n["_SETNAMEDPRVT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome := strings.ToUpper(strings.TrimSpace(getArgString(args, 0, "")))
		fn := strings.ToUpper(strings.TrimSpace(getArgString(args, 2, "")))
		for i := len(v.frames) - 1; i >= 0; i-- {
			f := strings.ToUpper(v.frames[i].FuncName)
			if f == fn || f == "U_"+fn || "U_"+f == fn {
				if nome != "" {
					v.l6xmlPrvtFrame(i, nome, advplrt.Deref(getArg(args, 1)))
				}
				return advplrt.Nil, nil
			}
		}
		return nil, advplrt.NewError("_SetNamedPrvt : owner private environment not found")
	}
}

// l6xmlPrvtFrame grava a Private nome no frame de índice i: se o frame já a tem,
// só atribui; senão cria o binding nele (restaurado quando ele retornar). Um
// frame mais fundo que sombreia o mesmo nome não é afetado.
func (v *VM) l6xmlPrvtFrame(i int, nome string, x advplrt.Value) {
	f := v.frames[i]
	for _, b := range f.dynRestore {
		if b.name == nome {
			v.l6xmlAtribui(i, nome, x)
			return
		}
	}
	prev, had := v.dynEnv[nome]
	for j := i + 1; j < len(v.frames); j++ {
		for _, b := range v.frames[j].dynRestore {
			if b.name == nome {
				prev, had = b.prev, b.had
				j = len(v.frames)
				break
			}
		}
	}
	f.dynRestore = append(f.dynRestore, dynBinding{name: nome, had: had, prev: prev})
	v.l6xmlAtribui(i, nome, x)
}

// l6xmlAtribui grava o valor da Private do frame i: no dynEnv, ou, se um frame
// mais fundo a sombreia, no valor que ele restaura ao retornar.
func (v *VM) l6xmlAtribui(i int, nome string, x advplrt.Value) {
	for j := i + 1; j < len(v.frames); j++ {
		f := v.frames[j]
		for k := range f.dynRestore {
			if f.dynRestore[k].name == nome {
				f.dynRestore[k].prev = x
				f.dynRestore[k].had = true
				return
			}
		}
	}
	v.dynEnv[nome] = x
}
