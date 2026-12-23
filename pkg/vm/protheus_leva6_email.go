package vm

// Leva 6 — grupo email: e-mail (SMTP), FTP e workflow.

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/smtp"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// ---------------------------------------------------------------- SMTP

// l6MailSess é a sessão SMTP aberta por MailSmtpOn (uma por VM, como o
// ap5mail do Protheus, que guarda a conexão em estado estático).
type l6MailSess struct {
	mu      sync.Mutex
	cl      *smtp.Client
	lastErr string
	used    bool // algum MailSmtpOn/MailPopOn já rodou: antes disso MailGetErr falha
	pop     *l6pop
	popUsed bool // algum MailPopOn já rodou: antes disso as funções POP falham
}

// l6loginAuth implementa AUTH LOGIN para servidores que não oferecem PLAIN.
type l6loginAuth struct{ user, pass string }

func (a *l6loginAuth) Start(*smtp.ServerInfo) (string, []byte, error) {
	return "LOGIN", nil, nil
}

func (a *l6loginAuth) Next(from []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(strings.TrimSpace(string(from))) {
	case "username:":
		return []byte(a.user), nil
	case "password:":
		return []byte(a.pass), nil
	}
	return nil, errors.New("AUTH LOGIN: desafio inesperado")
}

// l6plainAuth: PLAIN sem a trava do net/smtp contra canal sem TLS (o
// Protheus autentica em claro quando o servidor não oferece STARTTLS).
type l6plainAuth struct{ user, pass string }

func (a *l6plainAuth) Start(*smtp.ServerInfo) (string, []byte, error) {
	return "PLAIN", []byte("\x00" + a.user + "\x00" + a.pass), nil
}
func (a *l6plainAuth) Next(_ []byte, more bool) ([]byte, error) {
	if more {
		return nil, errors.New("AUTH PLAIN: desafio inesperado")
	}
	return nil, nil
}

// l6SplitAddr separa "host[:porta]"; porta padrão 25.
func l6SplitAddr(server string) (host, port string) {
	server = strings.TrimSpace(server)
	if h, p, err := net.SplitHostPort(server); err == nil {
		return h, p
	}
	return server, "25"
}

// l6Dial abre a conexão SMTP: porta 465 usa TLS implícito; nas demais, se o
// servidor oferece STARTTLS a sessão é promovida.
func l6Dial(server string, timeout time.Duration) (*smtp.Client, error) {
	_, port := l6SplitAddr(server)
	return l6DialOpt(server, timeout, port == "465", true)
}

// l6DialOpt abre a conexão SMTP com TLS implícito (ssl) e/ou promoção por
// STARTTLS quando o servidor a oferece (tls).
func l6DialOpt(server string, timeout time.Duration, ssl, tls_ bool) (*smtp.Client, error) {
	host, port := l6SplitAddr(server)
	if host == "" {
		return nil, errors.New("servidor SMTP não informado")
	}
	d := net.Dialer{Timeout: timeout}
	conn, err := d.Dial("tcp", net.JoinHostPort(host, port))
	if err != nil {
		return nil, err
	}
	if ssl {
		conn = tls.Client(conn, &tls.Config{ServerName: host})
	}
	_ = conn.SetDeadline(time.Now().Add(timeout))
	cl, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if err := cl.Hello("localhost"); err != nil {
		cl.Close()
		return nil, err
	}
	if ok, _ := cl.Extension("STARTTLS"); ok && !ssl && tls_ {
		if err := cl.StartTLS(&tls.Config{ServerName: host}); err != nil {
			cl.Close()
			return nil, err
		}
	}
	return cl, nil
}

// l6Auth autentica escolhendo o mecanismo anunciado pelo servidor.
func l6Auth(cl *smtp.Client, user, pass string) error {
	ok, mechs := cl.Extension("AUTH")
	if !ok {
		return errors.New("servidor SMTP não oferece autenticação")
	}
	mechs = strings.ToUpper(mechs)
	var a smtp.Auth
	switch {
	case strings.Contains(mechs, "PLAIN"):
		a = &l6plainAuth{user, pass}
	case strings.Contains(mechs, "LOGIN"):
		a = &l6loginAuth{user, pass}
	default:
		return errors.New("mecanismo de autenticação não suportado: " + mechs)
	}
	return cl.Auth(a)
}

// l6Addrs transforma o argumento (array ou texto "a;b,c") em lista de endereços.
func l6Addrs(x advplrt.Value) []string {
	var raw []string
	switch t := x.(type) {
	case *advplrt.ArrayValue:
		for _, e := range t.Elements {
			raw = append(raw, advplrt.ToString(e))
		}
	case nil:
	default:
		if !advplrt.IsNil(x) {
			raw = append(raw, advplrt.ToString(x))
		}
	}
	var out []string
	for _, r := range raw {
		for _, p := range strings.FieldsFunc(r, func(c rune) bool { return c == ';' || c == ',' }) {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}

// l6Bare extrai o endereço puro de "Nome <a@b>".
func l6Bare(a string) string {
	if i := strings.LastIndex(a, "<"); i >= 0 {
		if j := strings.Index(a[i:], ">"); j > 0 {
			return strings.TrimSpace(a[i+1 : i+j])
		}
	}
	return a
}

type l6Msg struct {
	from          string
	to, cc, bcc   []string
	subject, body string
	files         []string
	text          bool
	extraAttach   map[string][]byte // nome -> conteúdo (anexos em memória)
}

// l6SemCRLF recusa CR/LF (injeção de cabeçalho) nos campos informados.
func l6SemCRLF(campo string, vals ...string) error {
	for _, s := range vals {
		if strings.ContainsAny(s, "\r\n") {
			return fmt.Errorf("%s contém quebra de linha (CR/LF)", campo)
		}
	}
	return nil
}

// l6Valida recusa CR/LF em remetente, destinatários, assunto e nome de
// anexo: qualquer um deles abriria cabeçalhos extras (ex.: Bcc) na mensagem.
func l6Valida(m l6Msg) error {
	nomes := append([]string(nil), m.files...)
	for n := range m.extraAttach {
		nomes = append(nomes, n)
	}
	for _, c := range []struct {
		nome string
		v    []string
	}{{"remetente", []string{m.from}}, {"destinatário", m.to}, {"Cc", m.cc}, {"Bcc", m.bcc},
		{"assunto", []string{m.subject}}, {"nome de anexo", nomes}} {
		if err := l6SemCRLF(c.nome, c.v...); err != nil {
			return err
		}
	}
	return nil
}

// l6Build monta a mensagem MIME (corpo em base64, anexos em multipart/mixed).
func l6Build(m l6Msg) ([]byte, error) {
	if err := l6Valida(m); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	h := func(k, val string) { b.WriteString(k + ": " + val + "\r\n") }
	h("From", m.from)
	h("To", strings.Join(m.to, ", "))
	if len(m.cc) > 0 {
		h("Cc", strings.Join(m.cc, ", "))
	}
	h("Subject", mime.QEncoding.Encode("utf-8", m.subject))
	h("Date", time.Now().Format(time.RFC1123Z))
	h("MIME-Version", "1.0")
	ctype := "text/html"
	if m.text {
		ctype = "text/plain"
	}
	wrap := func(raw []byte) string {
		enc := base64.StdEncoding.EncodeToString(raw)
		var sb strings.Builder
		for len(enc) > 76 {
			sb.WriteString(enc[:76] + "\r\n")
			enc = enc[76:]
		}
		sb.WriteString(enc + "\r\n")
		return sb.String()
	}
	type anexo struct {
		nome string
		data []byte
	}
	var anexos []anexo
	for _, f := range m.files {
		data, err := os.ReadFile(normPath(f))
		if err != nil {
			return nil, fmt.Errorf("anexo %s: %w", f, err)
		}
		anexos = append(anexos, anexo{filepath.Base(normPath(f)), data})
	}
	for n, d := range m.extraAttach {
		anexos = append(anexos, anexo{n, d})
	}
	if len(anexos) == 0 {
		h("Content-Type", ctype+"; charset=utf-8")
		h("Content-Transfer-Encoding", "base64")
		b.WriteString("\r\n" + wrap([]byte(m.body)))
		return b.Bytes(), nil
	}
	const bd = "----=_xpolio_part_0"
	h("Content-Type", `multipart/mixed; boundary="`+bd+`"`)
	b.WriteString("\r\n--" + bd + "\r\n")
	b.WriteString("Content-Type: " + ctype + "; charset=utf-8\r\nContent-Transfer-Encoding: base64\r\n\r\n")
	b.WriteString(wrap([]byte(m.body)))
	for _, a := range anexos {
		b.WriteString("--" + bd + "\r\n")
		b.WriteString("Content-Type: application/octet-stream; name=\"" + a.nome + "\"\r\n")
		b.WriteString("Content-Transfer-Encoding: base64\r\n")
		b.WriteString("Content-Disposition: attachment; filename=\"" + a.nome + "\"\r\n\r\n")
		b.WriteString(wrap(a.data))
	}
	b.WriteString("--" + bd + "--\r\n")
	return b.Bytes(), nil
}

// l6Deliver entrega a mensagem pela sessão já aberta.
func l6Deliver(cl *smtp.Client, m l6Msg) error {
	raw, err := l6Build(m)
	if err != nil {
		return err
	}
	if err := cl.Mail(l6Bare(m.from)); err != nil {
		return err
	}
	var all []string
	all = append(all, m.to...)
	all = append(all, m.cc...)
	all = append(all, m.bcc...)
	if len(all) == 0 {
		return errors.New("nenhum destinatário")
	}
	for _, r := range all {
		if err := cl.Rcpt(l6Bare(r)); err != nil {
			return err
		}
	}
	w, err := cl.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(raw); err != nil {
		return err
	}
	return w.Close()
}

// l6mailErrText aproxima o texto que o Protheus põe em MailGetErr.
func l6mailErrText(err error) string {
	return strings.TrimSpace(err.Error())
}

// l6MailOpFailed é o texto que o Protheus devolve em MailGetErr quando a
// operação falha por falta de conexão (medido na sonda).
const l6MailOpFailed = "Operation failed."

// ------------------------------------------------------------- registro

func (v *VM) registerLeva6Email(n map[string]nativeFn) {
	sess := &l6MailSess{}
	v.registerLeva6Mail(n, sess)
	v.registerLeva6Pop(n, sess)
	for nome, fab := range map[string]func() *advplrt.ObjectValue{
		"TWFPROCESS": l6NewWFProcess, "TWFHTML": newWFHtmlObject, "TNEWPROCESS": l6NewTNewProcess,
		"TMAILMANAGER": l6NewMailMgr} {
		fab := fab
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) { return fab(), nil }
	}
	v.registerLeva6FTP(n)
	v.registerLeva6WF(n, sess)
}

func (v *VM) registerLeva6Mail(n map[string]nativeFn, s *l6MailSess) {
	fail := func(err error) (advplrt.Value, error) {
		s.lastErr = l6mailErrText(err)
		return advplrt.False, nil
	}
	n["MAILSMTPON"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.used = true
		if s.cl != nil {
			s.cl.Close()
			s.cl = nil
		}
		tmo := time.Duration(optNum(args, 3, 60)) * time.Second
		cl, err := l6Dial(getArgString(args, 0, ""), tmo)
		if err != nil {
			// medido: servidor inalcançável deixa MailGetErr = "Operation failed."
			return fail(errors.New(l6MailOpFailed))
		}
		s.cl = cl
		s.lastErr = ""
		return advplrt.True, nil
	}
	n["MAILAUTH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.cl == nil {
			return fail(errors.New(l6MailOpFailed))
		}
		if err := l6Auth(s.cl, getArgString(args, 0, ""), getArgString(args, 1, "")); err != nil {
			return fail(err)
		}
		return advplrt.True, nil
	}
	n["MAILSEND"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.cl == nil {
			return fail(errors.New(l6MailOpFailed))
		}
		m := l6Msg{
			from: getArgString(args, 0, ""), to: l6Addrs(getArg(args, 1)),
			cc: l6Addrs(getArg(args, 2)), bcc: l6Addrs(getArg(args, 3)),
			subject: getArgString(args, 4, ""), body: getArgString(args, 5, ""),
			files: l6Addrs(getArg(args, 6)), text: advplrt.ToBool(getArg(args, 7)),
		}
		if err := l6Deliver(s.cl, m); err != nil {
			return fail(err)
		}
		return advplrt.True, nil
	}
	n["MAILSMTPOFF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.cl != nil {
			_ = s.cl.Quit()
			s.cl.Close()
			s.cl = nil
		}
		return advplrt.True, nil
	}
	n["MAILGETERR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if !s.used {
			return advplrt.Nil, advplrt.NewError("variable is not an object  on MAILGETERR(AP5MAIL.PRW)")
		}
		return advplrt.NewString(s.lastErr), nil
	}
}

// ---------------------------------------------------------------- FTP

// l6ftp é a conexão FTP única das funções FTPConnect/FTPUpload/... (como no
// Protheus, uma por thread). Reaproveita ftpState da classe TFtpClient.
type l6ftp struct {
	mu sync.Mutex
	st *ftpState
}

func (v *VM) registerLeva6FTP(n map[string]nativeFn) {
	f := &l6ftp{}
	b := advplrt.NewBool
	conectado := func() bool { return f.st != nil && f.st.ctrl != nil }
	n["FTPCONNECT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if conectado() {
			f.st.ftpCmd("QUIT")
			f.st.ctrl.Close()
		}
		f.st = newFTPState()
		host := getArgString(args, 0, "")
		port := int(optNum(args, 1, 21))
		if port == 0 {
			port = 21
		}
		user := getArgString(args, 2, "anonymous")
		pass := getArgString(args, 3, "anonymous@")
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), time.Duration(f.st.connectTimeout)*time.Second)
		if err != nil {
			f.st.lastMsg = err.Error()
			return advplrt.False, nil
		}
		f.st.host = host
		f.st.ctrl = ftpNewCtrl(conn)
		if code, _, _ := f.st.ctrl.ReadResponse(220); code != 220 {
			f.st.ctrl.Close()
			f.st.ctrl = nil
			return advplrt.False, nil
		}
		code := f.st.ftpCmd("USER %s", user)
		if code == 331 {
			code = f.st.ftpCmd("PASS %s", pass)
		}
		if code != 230 {
			f.st.ctrl.Close()
			f.st.ctrl = nil
			return advplrt.False, nil
		}
		f.st.ftpCmd("TYPE I")
		return advplrt.True, nil
	}
	n["FTPDISCONNECT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if !conectado() {
			return advplrt.False, nil
		}
		f.st.ftpCmd("QUIT")
		f.st.ctrl.Close()
		f.st.ctrl = nil
		return advplrt.True, nil
	}
	n["FTPDIRCHANGE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if !conectado() {
			return advplrt.False, nil
		}
		return b(f.st.ftpCmd("CWD %s", strings.ReplaceAll(getArgString(args, 0, ""), "\\", "/")) == 250), nil
	}
	n["FTPUPLOAD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if !conectado() {
			return advplrt.False, nil
		}
		data, err := os.ReadFile(normPath(getArgString(args, 0, "")))
		if err != nil {
			return advplrt.False, nil
		}
		dc, _, derr := f.st.ftpPassiveConn()
		if derr != nil {
			return advplrt.False, nil
		}
		if f.st.ftpCmdNoResponse("STOR %s", getArgString(args, 1, "")) == 0 {
			dc.Close()
			return advplrt.False, nil
		}
		_, werr := dc.Write(data)
		dc.Close()
		code, msg, _ := f.st.ctrl.ReadResponse(226)
		f.st.lastMsg = msg
		return b(werr == nil && code == 226), nil
	}
	n["FTPDOWNLOAD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if !conectado() {
			return advplrt.False, nil
		}
		dc, _, derr := f.st.ftpPassiveConn()
		if derr != nil {
			return advplrt.False, nil
		}
		if f.st.ftpCmdNoResponse("RETR %s", getArgString(args, 1, "")) == 0 {
			dc.Close()
			return advplrt.False, nil
		}
		data, rerr := l6ReadAllClose(dc)
		code, msg, _ := f.st.ctrl.ReadResponse(226)
		f.st.lastMsg = msg
		if rerr != nil || code != 226 {
			return advplrt.False, nil
		}
		return b(os.WriteFile(normPath(getArgString(args, 0, "")), data, 0o644) == nil), nil
	}
	v.registerLeva10e3FTP(n, func() *ftpState {
		if conectado() {
			return f.st
		}
		return nil
	}, &f.mu)
}

func l6ReadAllClose(c net.Conn) ([]byte, error) {
	defer c.Close()
	return io.ReadAll(c)
}

// ------------------------------------------------------------ workflow

// l6WFPath converte o caminho do workflow (`\workflow\html\a.htm`, relativo à
// raiz do Protheus) para o disco: tenta como veio e, depois, sem a barra
// inicial (relativo ao diretório de trabalho).
func l6WFPath(p string) string {
	p = normPath(strings.TrimSpace(p))
	if _, err := os.Stat(p); err == nil {
		return p
	}
	if rel := strings.TrimLeft(p, "/"); rel != p {
		if _, err := os.Stat(rel); err == nil {
			return rel
		}
	}
	return p
}

// wfHtml é o estado de TWFHtml: o modelo HTML e os valores por nome.
type wfHtml struct {
	tpl  string
	vals map[string]advplrt.Value
}

func newWFHtmlObject() *advplrt.ObjectValue {
	obj := advplrt.NewObject("TWFHtml", nil)
	obj.Native = &wfHtml{vals: map[string]advplrt.Value{}}
	return obj
}

func wfKey(name string) string { return strings.ToLower(strings.TrimSpace(name)) }

func (h *wfHtml) load(file string) bool {
	data, err := os.ReadFile(l6WFPath(file))
	if err != nil {
		return false
	}
	h.tpl = string(data)
	return true
}

// NativeCallMethod: ValByName(cNome [, xValor]) grava (2 args) ou lê (1 arg);
// campos de tabela ("it.campo") nascem como array, para o AAdd do chamador.
func (h *wfHtml) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW", "LOADFILE":
		if f := getArgString(args, 0, ""); f != "" {
			h.load(f)
		}
		return obj, nil
	case "VALBYNAME":
		k := wfKey(getArgString(args, 0, ""))
		if len(args) > 1 {
			h.vals[k] = args[1]
			return advplrt.Nil, nil
		}
		x, ok := h.vals[k]
		if !ok {
			if strings.Contains(k, ".") {
				x = advplrt.NewArray(nil)
				h.vals[k] = x
				return x, nil
			}
			return advplrt.Nil, nil
		}
		return x, nil
	case "RETBYNAME":
		if x, ok := h.vals[wfKey(getArgString(args, 0, ""))]; ok {
			return x, nil
		}
		return advplrt.NewString(""), nil
	case "RENDER":
		return advplrt.NewString(h.render(v)), nil
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

var wfFieldRe = regexp.MustCompile(`%([A-Za-z0-9_]+(?:\.[A-Za-z0-9_]+)?)%`)
var wfRowRe = regexp.MustCompile(`(?is)<tr\b.*?</tr>`)

// render troca %campo% pelo valor; a linha <tr> com %it.campo% repete uma vez
// por elemento do maior array "it.*" dela. Campos sem valor ficam como estão.
func (h *wfHtml) render(v *VM) string {
	str := func(x advplrt.Value) string {
		r, err := v.callNat("CVALTOCHAR", x)
		if err != nil {
			return advplrt.ToString(x)
		}
		return advplrt.ToString(r)
	}
	simple := func(s string) string {
		return wfFieldRe.ReplaceAllStringFunc(s, func(m string) string {
			k := strings.ToLower(m[1 : len(m)-1])
			if x, ok := h.vals[k]; ok && !strings.Contains(k, ".") {
				return str(x)
			}
			return m
		})
	}
	out := wfRowRe.ReplaceAllStringFunc(h.tpl, func(row string) string {
		var keys []string
		count := -1
		for _, m := range wfFieldRe.FindAllStringSubmatch(row, -1) {
			k := strings.ToLower(m[1])
			if !strings.Contains(k, ".") {
				continue
			}
			if a, ok := h.vals[k].(*advplrt.ArrayValue); ok {
				keys = append(keys, k)
				if len(a.Elements) > count {
					count = len(a.Elements)
				}
			}
		}
		if len(keys) == 0 {
			return simple(row)
		}
		var sb strings.Builder
		for i := 0; i < count; i++ {
			sb.WriteString(simple(wfFieldRe.ReplaceAllStringFunc(row, func(m string) string {
				k := strings.ToLower(m[1 : len(m)-1])
				if a, ok := h.vals[k].(*advplrt.ArrayValue); ok && strings.Contains(k, ".") {
					if i < len(a.Elements) {
						return str(a.Elements[i])
					}
					return ""
				}
				return m
			})))
		}
		return sb.String()
	})
	return simple(out)
}

// wfProc é o estado de TWFProcess.
type wfProc struct {
	code, desc string
	files      []string
}

var wfSeq struct {
	sync.Mutex
	n int
}

func wfNextID() string {
	wfSeq.Lock()
	defer wfSeq.Unlock()
	wfSeq.n++
	return fmt.Sprintf("%06d", wfSeq.n)
}

func init() {
	registerNativeBase("TWFHTML", newWFHtmlObject)
	registerNativeBase("TWFPROCESS", l6NewWFProcess)
	registerNativeBase("TNEWPROCESS", l6NewTNewProcess)
}

func l6NewWFProcess() *advplrt.ObjectValue {
	obj := advplrt.NewObject("TWFProcess", nil)
	obj.Native = &wfProc{}
	for _, p := range []string{"CSUBJECT", "CTO", "CCC", "CBCC", "CBODY", "CFROMADDR", "CFROMNAME", "FDESC", "FPROCESSID", "FTASKID", "CCLIENTNAME", "CERRO", "CHTMLRESULT"} {
		obj.Props[p] = advplrt.NewString("")
	}
	obj.Props["BRETURN"] = advplrt.Nil
	obj.Props["BTIMEOUT"] = advplrt.Nil
	obj.Props["USERSIGA"] = advplrt.NewString("")
	obj.Props["NENCODEMIME"] = advplrt.NewNumber(0)
	obj.Props["OHTML"] = advplrt.Nil
	return obj
}

func l6NewTNewProcess() *advplrt.ObjectValue {
	obj := advplrt.NewObject("TNewProcess", nil)
	obj.Native = &wfNewProc{}
	obj.Props["LEND"] = advplrt.False
	return obj
}

func (p *wfProc) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	prop := func(k string) string { return advplrt.ToString(obj.Props[k]) }
	switch method {
	case "NEW":
		p.code = getArgString(args, 0, "")
		p.desc = getArgString(args, 1, "")
		return obj, nil
	case "NEWTASK":
		h := newWFHtmlObject()
		if f := getArgString(args, 1, ""); f != "" {
			if !h.Native.(*wfHtml).load(f) {
				return advplrt.Nil, advplrt.NewError("TWFProcess:NewTask: modelo HTML não encontrado: " + f)
			}
		}
		obj.SetProp("OHTML", h)
		id := wfNextID()
		obj.SetProp("FTASKID", advplrt.NewString(id))
		return advplrt.NewString(id), nil
	case "NEWVERSION", "FINISH", "FREE", "TRACK", "SAVETO":
		return advplrt.Nil, nil
	case "CLIENTNAME":
		obj.SetProp("CCLIENTNAME", advplrt.NewString(getArgString(args, 0, "")))
		return advplrt.Nil, nil
	case "ATTACHFILE":
		p.files = append(p.files, getArgString(args, 0, ""))
		return advplrt.Nil, nil
	case "START":
		h, _ := obj.Props["OHTML"].(*advplrt.ObjectValue)
		if h == nil {
			return advplrt.Nil, advplrt.NewError("TWFProcess:Start: chame NewTask() antes")
		}
		html := h.Native.(*wfHtml).render(v)
		id := wfNextID()
		obj.SetProp("FPROCESSID", advplrt.NewString(id))
		obj.SetProp("CHTMLRESULT", advplrt.NewString(html))
		if dir := getArgString(args, 0, ""); dir != "" {
			d := normPath(dir)
			if err := os.MkdirAll(d, 0o755); err == nil {
				_ = os.WriteFile(filepath.Join(d, id+".htm"), []byte(html), 0o644)
			}
		}
		if to := prop("CTO"); strings.TrimSpace(to) != "" {
			m := l6Msg{to: l6Addrs(advplrt.NewString(to)), cc: l6Addrs(advplrt.NewString(prop("CCC"))),
				bcc: l6Addrs(advplrt.NewString(prop("CBCC"))), subject: prop("CSUBJECT"), body: html, files: p.files}
			if err := l6SendConfigured(v, m, prop("CFROMADDR")); err != nil {
				obj.SetProp("CERRO", advplrt.NewString(l6mailErrText(err)))
			}
		}
		return advplrt.NewString(id), nil
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

// l6SendConfigured envia pelo servidor configurado nos parâmetros MV_RELSERV,
// MV_RELACNT, MV_RELPSW, MV_RELFROM, MV_RELAUTH e MV_RELTIME.
func l6SendConfigured(v *VM, m l6Msg, from string) error {
	par := func(nome string) string {
		x, ok, _ := v.sx6Get(nome)
		if !ok {
			return ""
		}
		return strings.TrimSpace(advplrt.ToString(x))
	}
	server := par("MV_RELSERV")
	if server == "" {
		return errors.New("parâmetro MV_RELSERV não configurado")
	}
	tmo := 60
	if t, err := strconv.Atoi(par("MV_RELTIME")); err == nil && t > 0 {
		tmo = t
	}
	if m.from = strings.TrimSpace(from); m.from == "" {
		if m.from = par("MV_RELFROM"); m.from == "" {
			m.from = par("MV_RELACNT")
		}
	}
	cl, err := l6Dial(server, time.Duration(tmo)*time.Second)
	if err != nil {
		return err
	}
	defer cl.Close()
	auth := strings.ToUpper(par("MV_RELAUTH"))
	if (auth == ".T." || auth == "T" || auth == "S") && par("MV_RELACNT") != "" {
		if err := l6Auth(cl, par("MV_RELACNT"), par("MV_RELPSW")); err != nil {
			return err
		}
	}
	if err := l6Deliver(cl, m); err != nil {
		return err
	}
	_ = cl.Quit()
	return nil
}

// wfNewProc é o estado de TNewProcess (tela de processamento com perguntas e
// régua). Sem interface, o :New já executa a ação, que é o que o botão
// "Confirmar" faria; a régua (SetRegua1/2, IncRegua1/2) e SaveLog não têm
// efeito visível.
type wfNewProc struct{}

func (p *wfNewProc) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		if b := getArg(args, 2); isBlock(b) {
			if _, err := v.callBlockSync(b, obj); err != nil {
				return advplrt.Nil, err
			}
		}
		return obj, nil
	case "ACTIVATE":
		return advplrt.Nil, nil
	}
	return semEfeitoVal(obj, method, tNewProcSemEfeito)
}

func (v *VM) registerLeva6WF(n map[string]nativeFn, s *l6MailSess) {
	n["WFLOADFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		data, err := os.ReadFile(l6WFPath(getArgString(args, 0, "")))
		if err != nil {
			return advplrt.NewString(""), nil
		}
		return advplrt.NewString(string(data)), nil
	}
	n["WFSAVEFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		// medido: .T. ao gravar; falha (ex.: pasta inexistente) devolve -1 numérico
		if err := os.WriteFile(normPath(getArgString(args, 0, "")), []byte(getArgString(args, 1, "")), 0o644); err != nil {
			return advplrt.NewNumber(-1), nil
		}
		return advplrt.True, nil
	}
	n["WFNOTIFYADMIN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m := l6Msg{to: l6Addrs(getArg(args, 0)), subject: getArgString(args, 1, ""), body: getArgString(args, 2, "")}
		if err := l6SendConfigured(v, m, ""); err != nil {
			s.mu.Lock()
			s.lastErr = l6mailErrText(err)
			s.mu.Unlock()
			return advplrt.False, nil
		}
		return advplrt.True, nil
	}
}
