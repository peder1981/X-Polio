package vm

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6 — grupo sistema.

// l6glbLock é a trava das variáveis globais (GlbLock/GlbUnlock). Uma por
// conjunto de globais (as VMs filhas compartilham o mesmo mutex de globais),
// com dono por VM: o dono pode chamar GlbLock de novo sem travar (medido: .T.).
type l6glbLock struct {
	mu    sync.Mutex
	free  chan struct{} // sinaliza liberação
	owner *VM
}

// l6glbTimeout limita a espera: no Protheus a trava some com a thread dona;
// aqui um job que termine segurando a trava não pode travar os demais.
const l6glbTimeout = 30 * time.Second

var l6glbLocks sync.Map // *sync.Mutex (globais) -> *l6glbLock

func (v *VM) l6glb() *l6glbLock {
	l, _ := l6glbLocks.LoadOrStore(v.globalVarsSingleMu, &l6glbLock{free: make(chan struct{}, 1)})
	return l.(*l6glbLock)
}

func (l *l6glbLock) lock(v *VM) bool {
	deadline := time.After(l6glbTimeout)
	for {
		l.mu.Lock()
		if l.owner == nil || l.owner == v {
			l.owner = v
			l.mu.Unlock()
			return true
		}
		l.mu.Unlock()
		select {
		case <-l.free:
		case <-time.After(50 * time.Millisecond):
		case <-deadline:
			return false
		}
	}
}

func (l *l6glbLock) unlock(v *VM) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.owner != v {
		return false
	}
	l.owner = nil
	select {
	case l.free <- struct{}{}:
	default:
	}
	return true
}

// l6glbClear apaga das globais (simples e múltiplas) os nomes que casam com o
// padrão (* e ? como curinga, diferencia maiúsculas) e devolve quantas apagou.
func (v *VM) l6glbClear(pat string) int {
	n := 0
	v.globalVarsSingleMu.Lock()
	for k := range v.globalVarsSingle {
		if ok, _ := path.Match(pat, k); ok {
			delete(v.globalVarsSingle, k)
			n++
		}
	}
	v.globalVarsSingleMu.Unlock()
	v.globalVarsMultiMu.Lock()
	for k := range v.globalVarsMulti {
		if ok, _ := path.Match(pat, k); ok {
			delete(v.globalVarsMulti, k)
			n++
		}
	}
	v.globalVarsMultiMu.Unlock()
	return n
}

// l6srvBg rastreia os programas que o WaitRunSrv(lWait=.F.) deixa rodando.
var l6srvBg sync.WaitGroup

func (v *VM) registerLeva6Sistema(n map[string]nativeFn) {
	v.registerLeva6SistemaXML(n)
	v.registerLeva6XML(n)
	n["TXMLMANAGER"] = func(args []advplrt.Value) (advplrt.Value, error) { return newL6xObject(), nil }
	n["GLBLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(v.l6glb().lock(v)), nil
	}
	n["GLBUNLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(v.l6glb().unlock(v)), nil
	}
	// ClearGlbValue(cNome): apaga a global e devolve quantas apagou; aceita
	// curinga; sem argumento ou de tipo errado é erro de execução.
	n["CLEARGLBVALUE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := getArg(args, 0).(*advplrt.StringValue)
		if !ok {
			return nil, advplrt.NewError("ClearGlbValue: esperado caractere")
		}
		return advplrt.NewNumber(float64(v.l6glbClear(advplrt.ToString(s)))), nil
	}

	// Ambiente de servidor: o X-Polio roda sem AppServer, sem Telnet, sem
	// conexão segura, sem plugin e sem Web job.
	for _, nome := range []string{"ISTELNET", "ISSECURE", "ISPLUGIN", "FWGETRUNSCHEDULE"} {
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	}
	n["GETWEBJOB"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewString(""), nil }
	n["RPCDISCONNECT"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }

	// WaitRunSrv(cCmd, lWait, cPath): executa no servidor SEM shell (mesma
	// análise de linha do WaitRun, com aspas e redirecionamentos feitos em Go,
	// logo sem injeção de comando). .T. se o programa foi iniciado, qualquer
	// que seja o código de saída (medido); .F. se não existe. cPath é ignorado
	// no Linux pelo Protheus (medido com diretório inexistente → .T.).
	n["WAITRUNSRV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) < 3 {
			return nil, advplrt.NewError("WaitRunSrv: esperados 3 parâmetros")
		}
		cmd := advplrt.ToString(args[0])
		if !advplrt.ToBool(args[1]) {
			// Sem espera: o início do programa é verificado antes de
			// devolver; o término é colhido em segundo plano.
			c, cleanup, code := buildWaitRunCmd(cmd)
			if c == nil {
				return advplrt.NewBool(code != -1), nil
			}
			if err := c.Start(); err != nil {
				cleanup()
				return advplrt.False, nil
			}
			l6srvBg.Add(1)
			go func() {
				defer l6srvBg.Done()
				defer cleanup()
				_ = c.Wait()
			}()
			return advplrt.True, nil
		}
		r, err := v.callNat("WAITRUN", advplrt.NewString(cmd))
		if err != nil {
			return nil, catchable(err)
		}
		return advplrt.NewBool(advplrt.ToFloat(r) != -1), nil
	}

	// ExtractFile(cPath): nome do arquivo (depois da última / ou \).
	n["EXTRACTFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c := getArgString(args, 0, "")
		if i := strings.LastIndexAny(c, `/\`); i >= 0 {
			c = c[i+1:]
		}
		return advplrt.NewString(c), nil
	}

	// Perfil de usuário (profile): chave usuário+programa+tarefa+tipo. Fica em
	// memória do processo (o Protheus grava em tabela de perfil).
	n["OPENPROFILE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	n["FINDPROFDEF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		_, ok := l6profLoad(args, 0)
		return advplrt.NewBool(ok), nil
	}
	n["RETPROFDEF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		val, _ := l6profLoad(args, 0)
		return advplrt.NewString(val), nil
	}
	// WriteProfDef(cUser,cProg,cTask,cType, cNewUser,cNewProg,cNewTask,cNewType, cValue)
	n["WRITEPROFDEF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		l6profMu.Lock()
		defer l6profMu.Unlock()
		delete(l6prof, l6profKey(args, 0))
		l6prof[l6profKey(args, 4)] = getArgString(args, 8, "")
		return advplrt.True, nil
	}
	n["ERASEPROFDEF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		l6profMu.Lock()
		defer l6profMu.Unlock()
		delete(l6prof, l6profKey(args, 0))
		return advplrt.True, nil
	}

	// Formula(cCodigo): executa como macro o M4_FORMULA do SM4 (filial e
	// código); sem registro ou código vazio devolve Nil (medido).
	n["FORMULA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		cod := strings.TrimSpace(getArgString(args, 0, ""))
		have := v.l4Cols("SM4")
		if cod == "" || !have["M4_CODIGO"] || !have["M4_FORMULA"] {
			return advplrt.Nil, nil
		}
		q, qa := "SELECT M4_FORMULA FROM SM4 WHERE RTRIM(M4_CODIGO) = ?"+notDel(have), []any{cod}
		if have["M4_FILIAL"] {
			fil, err := v.callNat("XFILIAL", advplrt.NewString("SM4"))
			if err != nil {
				return advplrt.Nil, catchable(err)
			}
			c, a := sqlEqTrim("M4_FILIAL", advplrt.ToString(fil))
			q += " AND " + c
			qa = append(qa, a...)
		}
		rows, err := v.l4Rows(q, qa...)
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		if len(rows) == 0 || strings.TrimSpace(rowGet(rows[0], "M4_FORMULA")) == "" {
			return advplrt.Nil, nil
		}
		return v.evalMacroString(strings.TrimSpace(rowGet(rows[0], "M4_FORMULA")))
	}

	// WsClassNew(cClasse): instancia a classe pelo nome (Classe():New());
	// nome desconhecido devolve Nil (medido).
	n["WSCLASSNEW"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome := strings.TrimSpace(getArgString(args, 0, ""))
		if _, ok := v.bcClassInfo(nome); !ok || !l6ident(nome) {
			return advplrt.Nil, nil
		}
		return v.evalMacroString(nome + "():New()")
	}

	// ExistIni(cCampo, lPad): .T. se o campo tem inicializador padrão
	// (X3_RELACAO preenchido) no SX3; sem dicionário ou campo, .F. O efeito de
	// lPad não apareceu nas medições e é ignorado.
	n["EXISTINI"] = func(args []advplrt.Value) (advplrt.Value, error) {
		campo, ok := getArg(args, 0).(*advplrt.StringValue)
		have := v.l4Cols("SX3")
		if !ok || !have["X3_CAMPO"] || !have["X3_RELACAO"] {
			return advplrt.False, nil
		}
		rows, err := v.l4Rows("SELECT X3_RELACAO FROM SX3 WHERE RTRIM(X3_CAMPO) = ?"+notDel(have), strings.TrimSpace(advplrt.ToString(campo)))
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		return advplrt.NewBool(len(rows) > 0 && strings.TrimSpace(rowGet(rows[0], "X3_RELACAO")) != ""), nil
	}

	// GetSpName(cProg, cEmp): nome da stored procedure = programa + "_" + empresa.
	n["GETSPNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString(getArgString(args, 0, "") + "_" + getArgString(args, 1, "")), nil
	}
	// KillApp(): fora de um AppServer com SmartClient não há aplicação a
	// encerrar; no job do Protheus devolve .F. e a execução segue (medido).
	n["KILLAPP"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	// Sem efeito observável fora do AppServer (medido: retorno Nil / vazio).
	for _, nome := range []string{"DELCLASSINTF", "PROCLOGINI", "PROCLOGATU"} {
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	}
	n["FMAKELOG"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewString(""), nil }
	// DisarmTransactions(): desarma a transação aberta (se houver) e devolve .T.
	n["DISARMTRANSACTIONS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, err := v.callNat("DISARMTRANSACTION"); err != nil {
			return nil, catchable(err)
		}
		return advplrt.True, nil
	}
}

// l6xmlFilhos lista os filhos de um nó do XmlParser na ordem em que o Protheus
// os enumera: cada nome distinto é UM filho (o de nome repetido é um array de
// nós). Nós repetidos que o XmlParser só guarda em ARRAYNODES entram agrupados
// por nome, depois dos demais.
func l6xmlFilhos(o *advplrt.ObjectValue) (nomes []string, vals []advplrt.Value) {
	for _, k := range o.Keys {
		switch k {
		case "REALNAME", "TYPE", "TEXT", "ARRAYNODES":
			continue
		}
		switch o.Props[k].(type) {
		case *advplrt.ObjectValue, *advplrt.ArrayValue:
			nomes = append(nomes, k)
			vals = append(vals, o.Props[k])
		}
	}
	arr, _ := o.Props["ARRAYNODES"].(*advplrt.ArrayValue)
	if arr == nil {
		return
	}
	idx := map[string]int{}
	var grupos [][]advplrt.Value
	var chaves []string
	for _, e := range arr.Elements {
		no, ok := e.(*advplrt.ObjectValue)
		if !ok {
			continue
		}
		k := "_" + strings.ToUpper(advplrt.ToString(no.Props["REALNAME"]))
		i, ok := idx[k]
		if !ok {
			i = len(grupos)
			idx[k] = i
			grupos = append(grupos, nil)
			chaves = append(chaves, k)
		}
		grupos[i] = append(grupos[i], e)
	}
	for i, k := range chaves {
		nomes = append(nomes, k)
		vals = append(vals, advplrt.NewArray(grupos[i]))
	}
	return
}

func (v *VM) registerLeva6SistemaXML(n map[string]nativeFn) {
	// XmlChildCount(oNode): quantidade de filhos (nomes distintos).
	n["XMLCHILDCOUNT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o, ok := getArg(args, 0).(*advplrt.ObjectValue)
		if !ok {
			return nil, advplrt.NewError("XmlChildCount: esperado nó XML")
		}
		nomes, _ := l6xmlFilhos(o)
		return advplrt.NewNumber(float64(len(nomes))), nil
	}
	// XmlGetChild(oNode, nChild): o filho nChild (1..n); Nil acima do total;
	// nChild < 1 é erro de execução (medido).
	n["XMLGETCHILD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o, ok := getArg(args, 0).(*advplrt.ObjectValue)
		i := int(advplrt.ToFloat(getArg(args, 1)))
		if !ok || i < 1 {
			return nil, advplrt.NewError("XmlGetChild: parâmetro inválido")
		}
		_, vals := l6xmlFilhos(o)
		if i > len(vals) {
			return advplrt.Nil, nil
		}
		return vals[i-1], nil
	}
	// XmlChildEx(oNode, cName): o filho de nome exato (diferencia maiúsculas,
	// ex. "_IT") ou Nil; Nil também quando o primeiro parâmetro não é nó.
	n["XMLCHILDEX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o, ok := getArg(args, 0).(*advplrt.ObjectValue)
		if !ok {
			return advplrt.Nil, nil
		}
		nome := advplrt.ToString(getArg(args, 1))
		nomes, vals := l6xmlFilhos(o)
		for i, k := range nomes {
			if k == nome {
				return vals[i], nil
			}
		}
		return advplrt.Nil, nil
	}
}

// ---------------------------------------------------------------------------
// TXMLManager: DOM + XPath simples sobre o XML em memória.
// Regras medidas no Protheus: Parse/ParseFile devolvem .T./.F.; as funções
// XPath* que alteram ou contam exigem caminho com UM único nó (senão .F. ou
// -1); valor de nó = conteúdo do primeiro filho; sem registrar o prefixo
// (XPathRegisterNs) um nome de elemento só casa elementos sem namespace.

type l6xNode struct {
	name   string // nome como no fonte (com prefixo)
	attrs  [][2]string
	kids   []*l6xNode
	text   string // só em nó de texto
	isText bool
	parent *l6xNode
}

func (n *l6xNode) elems() []*l6xNode {
	var out []*l6xNode
	for _, k := range n.kids {
		if !k.isText {
			out = append(out, k)
		}
	}
	return out
}

func (n *l6xNode) content() string {
	if n.isText {
		return n.text
	}
	var b strings.Builder
	for _, k := range n.kids {
		b.WriteString(k.content())
	}
	return b.String()
}

// value: conteúdo do primeiro filho (ignora texto só de espaços entre elementos).
func (n *l6xNode) value() string {
	for _, k := range n.kids {
		if k.isText && strings.TrimSpace(k.text) == "" && len(n.elems()) > 0 {
			continue
		}
		return k.content()
	}
	return ""
}

func (n *l6xNode) attr(nome string) (string, bool) {
	for _, a := range n.attrs {
		if a[0] == nome {
			return a[1], true
		}
	}
	return "", false
}

func (n *l6xNode) prefix() string {
	if i := strings.IndexByte(n.name, ':'); i >= 0 {
		return n.name[:i]
	}
	return ""
}

func (n *l6xNode) local() string {
	if i := strings.IndexByte(n.name, ':'); i >= 0 {
		return n.name[i+1:]
	}
	return n.name
}

// uri resolve o namespace do elemento pelas declarações xmlns dos ancestrais.
func (n *l6xNode) uri() string {
	decl := "xmlns"
	if p := n.prefix(); p != "" {
		decl = "xmlns:" + p
	}
	for c := n; c != nil; c = c.parent {
		if u, ok := c.attr(decl); ok {
			return u
		}
	}
	return ""
}

func (n *l6xNode) path() string {
	if n.parent == nil {
		return ""
	}
	idx, total := 0, 0
	for _, s := range n.parent.elems() {
		if s.name == n.name {
			total++
			if s == n {
				idx = total
			}
		}
	}
	p := n.parent.path() + "/" + n.name
	if total > 1 {
		p += "[" + strconv.Itoa(idx) + "]"
	}
	return p
}

func (n *l6xNode) remove() {
	p := n.parent
	for i, k := range p.kids {
		if k == n {
			p.kids = append(p.kids[:i], p.kids[i+1:]...)
			return
		}
	}
}

func l6xParse(raw string) (*l6xNode, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, fmt.Errorf("Document is empty")
	}
	dec := newXMLDecoder(strings.NewReader(raw))
	doc := &l6xNode{}
	cur := doc
	linha := func() int { return 1 + strings.Count(raw[:min(int(dec.InputOffset()), len(raw))], "\n") }
	for {
		tok, err := dec.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &l6xNode{name: l6xQName(t.Name), parent: cur}
			for _, a := range t.Attr {
				n.attrs = append(n.attrs, [2]string{l6xQName(a.Name), a.Value})
			}
			cur.kids = append(cur.kids, n)
			cur = n
		case xml.EndElement:
			if cur.parent == nil || cur.name != l6xQName(t.Name) {
				return nil, fmt.Errorf("Opening and ending tag mismatch: %s line %d and %s", cur.name, linha(), l6xQName(t.Name))
			}
			cur = cur.parent
		case xml.CharData:
			if cur.parent != nil {
				cur.kids = append(cur.kids, &l6xNode{isText: true, text: string(t), parent: cur})
			}
		}
	}
	if cur != doc {
		return nil, fmt.Errorf("Premature end of data in tag %s", cur.name)
	}
	if len(doc.elems()) == 0 {
		return nil, fmt.Errorf("Document is empty")
	}
	return doc, nil
}

func l6xQName(n xml.Name) string {
	if n.Space != "" {
		return n.Space + ":" + n.Local
	}
	return n.Local
}

func l6xEscape(s string, attr bool) string {
	s = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
	if attr {
		s = strings.ReplaceAll(s, `"`, "&quot;")
	}
	return s
}

func (n *l6xNode) write(b *strings.Builder) {
	if n.isText {
		b.WriteString(l6xEscape(n.text, false))
		return
	}
	b.WriteString("<" + n.name)
	for _, a := range n.attrs {
		b.WriteString(" " + a[0] + `="` + l6xEscape(a[1], true) + `"`)
	}
	if len(n.kids) == 0 {
		b.WriteString("/>")
		return
	}
	b.WriteString(">")
	for _, k := range n.kids {
		k.write(b)
	}
	b.WriteString("</" + n.name + ">")
}

// --- XPath mínimo: /a/b, //b, a/b, *, [n], [last()], [@a='v'], [@a], [b='v'], ., ..

type l6xStep struct {
	desc  bool // vem de "//"
	name  string
	preds []string
}

func l6xSteps(p string) (abs bool, steps []l6xStep, ok bool) {
	p = strings.TrimSpace(p)
	if p == "" {
		return false, nil, false
	}
	abs = strings.HasPrefix(p, "/")
	i := 0
	for i < len(p) {
		desc := false
		if p[i] == '/' {
			i++
			if i < len(p) && p[i] == '/' {
				desc = true
				i++
			}
		}
		j, depth := i, 0
		for j < len(p) && (p[j] != '/' || depth > 0) {
			switch p[j] {
			case '[':
				depth++
			case ']':
				depth--
			}
			j++
		}
		seg := p[i:j]
		if seg == "" {
			return abs, nil, false
		}
		st := l6xStep{desc: desc}
		if k := strings.IndexByte(seg, '['); k >= 0 {
			st.name = seg[:k]
			rest := seg[k:]
			for rest != "" {
				if rest[0] != '[' {
					return abs, nil, false
				}
				e := strings.IndexByte(rest, ']')
				if e < 0 {
					return abs, nil, false
				}
				st.preds = append(st.preds, rest[1:e])
				rest = rest[e+1:]
			}
		} else {
			st.name = seg
		}
		steps = append(steps, st)
		i = j
	}
	return abs, steps, true
}

func (m *l6xState) nameMatch(n *l6xNode, test string) bool {
	if test == "*" {
		return true
	}
	if i := strings.IndexByte(test, ':'); i >= 0 {
		uri, reg := m.ns[test[:i]]
		return reg && n.local() == test[i+1:] && n.uri() == uri
	}
	return n.local() == test && n.uri() == ""
}

func (m *l6xState) predOK(n *l6xNode, pos, total int, pr string) bool {
	pr = strings.TrimSpace(pr)
	if k, err := strconv.Atoi(pr); err == nil {
		return pos == k
	}
	if pr == "last()" {
		return pos == total
	}
	if strings.HasPrefix(pr, "@") {
		nome, val, tem := strings.Cut(pr[1:], "=")
		a, ok := n.attr(strings.TrimSpace(nome))
		if !tem {
			return ok
		}
		return ok && a == strings.Trim(strings.TrimSpace(val), `'"`)
	}
	if nome, val, tem := strings.Cut(pr, "="); tem {
		for _, k := range n.elems() {
			if m.nameMatch(k, strings.TrimSpace(nome)) && k.content() == strings.Trim(strings.TrimSpace(val), `'"`) {
				return true
			}
		}
	}
	return false
}

func (m *l6xState) selecione(path string) []*l6xNode {
	if m.doc == nil {
		return nil
	}
	abs, steps, ok := l6xSteps(path)
	if !ok {
		return nil
	}
	ctx := []*l6xNode{m.cur}
	if abs {
		ctx = []*l6xNode{m.doc}
	}
	for _, st := range steps {
		var next []*l6xNode
		seen := map[*l6xNode]bool{}
		for _, c := range ctx {
			var cand []*l6xNode
			switch {
			case st.name == ".":
				cand = []*l6xNode{c}
			case st.name == "..":
				if c.parent != nil {
					cand = []*l6xNode{c.parent}
				}
			case st.desc:
				var walk func(*l6xNode)
				walk = func(x *l6xNode) {
					for _, k := range x.elems() {
						cand = append(cand, k)
						walk(k)
					}
				}
				walk(c)
			default:
				cand = c.elems()
			}
			var m1 []*l6xNode
			for _, k := range cand {
				if st.name == "." || st.name == ".." || m.nameMatch(k, st.name) {
					m1 = append(m1, k)
				}
			}
			for _, pr := range st.preds {
				var m2 []*l6xNode
				for i, k := range m1 {
					if m.predOK(k, i+1, len(m1), pr) {
						m2 = append(m2, k)
					}
				}
				m1 = m2
			}
			for _, k := range m1 {
				if !seen[k] {
					seen[k] = true
					next = append(next, k)
				}
			}
		}
		ctx = next
	}
	return ctx
}

func (m *l6xState) unico(path string) *l6xNode {
	r := m.selecione(path)
	if len(r) != 1 {
		return nil
	}
	return r[0]
}

type l6xState struct {
	doc, cur *l6xNode
	ns       map[string]string
	err, wrn string
}

func (m *l6xState) sync(obj *advplrt.ObjectValue) {
	if m.cur == nil || m.cur.parent == nil {
		obj.SetProp("CNAME", advplrt.NewString(""))
		obj.SetProp("CPATH", advplrt.NewString(""))
		obj.SetProp("CTEXT", advplrt.NewString(""))
		return
	}
	obj.SetProp("CNAME", advplrt.NewString(m.cur.name))
	obj.SetProp("CPATH", advplrt.NewString(m.cur.path()))
	obj.SetProp("CTEXT", advplrt.NewString(m.cur.value()))
}

func (m *l6xState) carrega(raw string, obj *advplrt.ObjectValue) bool {
	doc, err := l6xParse(raw)
	if err != nil {
		m.doc, m.cur, m.err = nil, nil, err.Error()
		m.sync(obj)
		return false
	}
	m.doc, m.err, m.wrn = doc, "", ""
	m.cur = doc.elems()[0]
	m.sync(obj)
	return true
}

func (m *l6xState) irmao(d int) *l6xNode {
	if m.cur == nil || m.cur.parent == nil {
		return nil
	}
	e := m.cur.parent.elems()
	for i, k := range e {
		if k == m.cur && i+d >= 0 && i+d < len(e) {
			return e[i+d]
		}
	}
	return nil
}

func l6xPares(pares [][2]string) advplrt.Value {
	out := make([]advplrt.Value, len(pares))
	for i, p := range pares {
		out[i] = strsArr(p[0], p[1])
	}
	return advplrt.NewArray(out)
}

// NativeCallMethod: métodos do TXMLManager (nome em maiúsculas).
func (m *l6xState) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	b := advplrt.NewBool
	sArg := func(i int) string { return getArgString(args, i, "") }
	switch method {
	case "NEW":
		return obj, nil
	case "DESTROY":
		m.doc, m.cur = nil, nil
		m.sync(obj)
		return advplrt.Nil, nil
	case "PARSE":
		return b(m.carrega(sArg(0), obj)), nil
	case "PARSEFILE":
		raw, err := os.ReadFile(sArg(0))
		if err != nil {
			m.doc, m.cur, m.err = nil, nil, err.Error()
			m.sync(obj)
			return advplrt.False, nil
		}
		return b(m.carrega(string(raw), obj)), nil
	case "ERROR":
		return advplrt.NewString(m.err), nil
	case "WARNING":
		return advplrt.NewString(m.wrn), nil
	case "SAVE2STRING":
		if m.doc == nil {
			return advplrt.NewString(""), nil
		}
		var sb strings.Builder
		sb.WriteString("<?xml version=\"1.0\"?>\n")
		m.doc.elems()[0].write(&sb)
		sb.WriteString("\n")
		return advplrt.NewString(sb.String()), nil
	case "XPATHREGISTERNS":
		if m.ns == nil {
			m.ns = map[string]string{}
		}
		m.ns[sArg(0)] = sArg(1)
		return advplrt.True, nil
	case "XPATHGETROOTNSLIST":
		var ps [][2]string
		if m.doc != nil {
			for _, a := range m.doc.elems()[0].attrs {
				if a[0] == "xmlns" || strings.HasPrefix(a[0], "xmlns:") {
					ps = append(ps, a)
				}
			}
		}
		return l6xPares(ps), nil
	}
	// navegação DOM
	switch method {
	case "DOMCHILDNODE", "DOMNEXTNODE", "DOMPREVNODE", "DOMPARENTNODE":
		var alvo *l6xNode
		switch method {
		case "DOMCHILDNODE":
			if m.cur != nil {
				if e := m.cur.elems(); len(e) > 0 {
					alvo = e[0]
				}
			}
		case "DOMNEXTNODE":
			alvo = m.irmao(1)
		case "DOMPREVNODE":
			alvo = m.irmao(-1)
		default:
			if m.cur != nil && m.cur.parent != nil && m.cur.parent.parent != nil {
				alvo = m.cur.parent
			}
		}
		if alvo == nil {
			return advplrt.False, nil
		}
		m.cur = alvo
		m.sync(obj)
		return advplrt.True, nil
	case "DOMHASCHILDNODE":
		return b(m.cur != nil && len(m.cur.elems()) > 0), nil
	case "DOMHASNEXTNODE":
		return b(m.irmao(1) != nil), nil
	case "DOMHASPREVNODE":
		return b(m.irmao(-1) != nil), nil
	case "DOMCHILDCOUNT":
		if m.cur == nil {
			return advplrt.NewNumber(0), nil
		}
		return advplrt.NewNumber(float64(len(m.cur.elems()))), nil
	case "DOMHASATT":
		return b(m.cur != nil && len(m.cur.attrs) > 0), nil
	case "DOMGETATT":
		if m.cur != nil {
			a, _ := m.cur.attr(sArg(0))
			return advplrt.NewString(a), nil
		}
		return advplrt.NewString(""), nil
	case "DOMGETATTARRAY":
		if m.cur == nil {
			return advplrt.NewArray(nil), nil
		}
		return l6xPares(m.cur.attrs), nil
	case "DOMGETCHILDARRAY":
		return m.filhosArr(m.cur), nil
	}
	// XPath
	switch method {
	case "XPATHHASNODE":
		return b(m.unico(sArg(0)) != nil), nil
	case "XPATHGETNODEVALUE":
		if r := m.selecione(sArg(0)); len(r) > 0 {
			return advplrt.NewString(r[0].value()), nil
		}
		return advplrt.NewString(""), nil
	case "XPATHCHILDCOUNT":
		if n := m.unico(sArg(0)); n != nil {
			return advplrt.NewNumber(float64(len(n.elems()))), nil
		}
		return advplrt.NewNumber(-1), nil
	case "XPATHGETATT":
		if r := m.selecione(sArg(0)); len(r) > 0 {
			a, _ := r[0].attr(sArg(1))
			return advplrt.NewString(a), nil
		}
		return advplrt.NewString(""), nil
	case "XPATHGETATTARRAY":
		if n := m.unico(sArg(0)); n != nil {
			return l6xPares(n.attrs), nil
		}
		return advplrt.NewArray(nil), nil
	case "XPATHGETCHILDARRAY":
		return m.filhosArr(m.unico(sArg(0))), nil
	case "XPATHADDNODE", "XPATHSETNODE", "XPATHADDATT", "XPATHSETATT", "XPATHDELATT", "XPATHDELNODE":
		n := m.unico(sArg(0))
		if n == nil {
			return advplrt.False, nil
		}
		defer m.sync(obj)
		switch method {
		case "XPATHADDNODE":
			f := &l6xNode{name: sArg(1), parent: n}
			if t := sArg(2); t != "" {
				f.kids = []*l6xNode{{isText: true, text: t, parent: f}}
			}
			n.kids = append(n.kids, f)
		case "XPATHSETNODE":
			n.kids = nil
			if t := sArg(2); t != "" {
				n.kids = []*l6xNode{{isText: true, text: t, parent: n}}
			}
		case "XPATHADDATT", "XPATHSETATT":
			for i := range n.attrs {
				if n.attrs[i][0] == sArg(1) {
					n.attrs[i][1] = sArg(2)
					return advplrt.True, nil
				}
			}
			n.attrs = append(n.attrs, [2]string{sArg(1), sArg(2)})
		case "XPATHDELATT":
			for i := range n.attrs {
				if n.attrs[i][0] == sArg(1) {
					n.attrs = append(n.attrs[:i], n.attrs[i+1:]...)
					return advplrt.True, nil
				}
			}
			return advplrt.False, nil
		case "XPATHDELNODE":
			if n.parent == nil || n.parent.parent == nil {
				return advplrt.False, nil
			}
			if n == m.cur {
				m.cur = n.parent
			}
			n.remove()
		}
		return advplrt.True, nil
	}
	return advplrt.Nil, fmt.Errorf("TXMLManager: método desconhecido %q", method)
}

func (m *l6xState) filhosArr(n *l6xNode) advplrt.Value {
	if n == nil {
		return advplrt.NewArray(nil)
	}
	var out []advplrt.Value
	for _, k := range n.elems() {
		out = append(out, strsArr(k.name, k.path(), k.value()))
	}
	return advplrt.NewArray(out)
}

func init() {
	registerNativeBase("TXMLMANAGER", newL6xObject)
}

func newL6xObject() *advplrt.ObjectValue {
	obj := advplrt.NewObject("TXMLManager", nil)
	m := &l6xState{}
	obj.Native = m
	m.sync(obj)
	return obj
}

var (
	l6profMu sync.Mutex
	l6prof   = map[string]string{}
)

func l6profKey(args []advplrt.Value, ini int) string {
	var p [4]string
	for i := range p {
		p[i] = strings.ToUpper(strings.TrimSpace(getArgString(args, ini+i, "")))
	}
	return strings.Join(p[:], "\x00")
}

func l6profLoad(args []advplrt.Value, ini int) (string, bool) {
	l6profMu.Lock()
	defer l6profMu.Unlock()
	v, ok := l6prof[l6profKey(args, ini)]
	return v, ok
}

// l6ident: só letras, dígitos, _ e . — o nome entra em código de macro.
func l6ident(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r == '_' || r == '.' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}
