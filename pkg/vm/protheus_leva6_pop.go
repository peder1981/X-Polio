package vm

// Leva 6 — grupo email: POP3 (MailPopOn, MailPopOff, PopMsgCount,
// MailReceive e as variantes _PopMsgCount/_MailReceive da forma IN SERVER).

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/htmlindex"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Textos de MailGetErr medidos no Protheus.
const (
	l6popNoConn = "There was no connection."
	l6popOK     = "Operation completed successfully."
	l6popBadAdr = "The address is not valid."
)

// l6pop é a conexão POP3 aberta por MailPopOn.
type l6pop struct {
	conn net.Conn
	tp   *textproto.Conn
	tmo  time.Duration
}

// l6popSplit separa "host[:porta]"; porta padrão 110.
func l6popSplit(server string) (host, port string) {
	server = strings.TrimSpace(server)
	if h, p, err := net.SplitHostPort(server); err == nil {
		return h, p
	}
	return server, "110"
}

// l6popDial conecta, lê a saudação e autentica. A porta 995 usa TLS direto.
func l6popDial(server, user, pass string, tmo time.Duration) (*l6pop, error) {
	host, port := l6popSplit(server)
	if host == "" {
		return nil, errors.New(l6MailOpFailed)
	}
	d := net.Dialer{Timeout: tmo}
	conn, err := d.Dial("tcp", net.JoinHostPort(host, port))
	if err != nil {
		var dns *net.DNSError
		if errors.As(err, &dns) {
			return nil, errors.New(l6popBadAdr)
		}
		return nil, errors.New(l6MailOpFailed)
	}
	if port == "995" {
		conn = tls.Client(conn, &tls.Config{ServerName: host})
	}
	p := &l6pop{conn: conn, tp: textproto.NewConn(conn), tmo: tmo}
	if _, err := p.resp(); err != nil {
		p.close()
		return nil, err
	}
	if _, err := p.cmd("USER " + user); err != nil {
		p.close()
		return nil, err
	}
	if _, err := p.cmd("PASS " + pass); err != nil {
		p.close()
		return nil, err
	}
	return p, nil
}

func (p *l6pop) close() {
	p.tp.Close()
}

// resp lê a linha de status: "+OK ..." devolve o texto; "-ERR ..." devolve
// erro com o texto do servidor; falha de rede/tempo vira "Operation failed.".
func (p *l6pop) resp() (string, error) {
	_ = p.conn.SetDeadline(time.Now().Add(p.tmo))
	l, err := p.tp.ReadLine()
	if err != nil {
		return "", errors.New(l6MailOpFailed)
	}
	if strings.HasPrefix(l, "+OK") {
		return strings.TrimSpace(l[3:]), nil
	}
	return "", errors.New(strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(l, "-ERR"), "-")))
}

func (p *l6pop) cmd(c string) (string, error) {
	_ = p.conn.SetDeadline(time.Now().Add(p.tmo))
	if err := p.tp.PrintfLine("%s", c); err != nil {
		return "", errors.New(l6MailOpFailed)
	}
	return p.resp()
}

// retr baixa a mensagem n inteira (linhas terminadas em \n, sem o ponto de
// escape do POP3).
func (p *l6pop) retr(n int) ([]byte, error) {
	if _, err := p.cmd("RETR " + strconv.Itoa(n)); err != nil {
		return nil, err
	}
	_ = p.conn.SetDeadline(time.Now().Add(p.tmo))
	raw, err := p.tp.ReadDotBytes()
	if err != nil {
		return nil, errors.New(l6MailOpFailed)
	}
	return raw, nil
}

// ---------------------------------------------------------- decodificação

// l6popCharset converte o corpo/cabeçalho de um charset MIME para UTF-8.
func l6popCharset(label string, r io.Reader) (io.Reader, error) {
	enc, err := htmlindex.Get(label)
	if err != nil {
		return nil, err
	}
	return enc.NewDecoder().Reader(r), nil
}

var l6popWD = &mime.WordDecoder{CharsetReader: l6popCharset}

func l6popHdr(h mail.Header, k string) string {
	var vs []string
	for _, v := range h[textproto.CanonicalMIMEHeaderKey(k)] {
		if d, err := l6popWD.DecodeHeader(v); err == nil {
			v = d
		}
		vs = append(vs, strings.TrimSpace(v))
	}
	return strings.Join(vs, ", ")
}

// l6popBody decodifica a transferência (QP/base64) de um corpo.
func l6popDecodeCTE(r io.Reader, cte string) io.Reader {
	switch strings.ToLower(strings.TrimSpace(cte)) {
	case "quoted-printable":
		return quotedprintable.NewReader(r)
	case "base64":
		return l6popB64(r)
	}
	return r
}

func l6popB64(r io.Reader) io.Reader {
	raw, _ := io.ReadAll(r)
	clean := bytes.Map(func(c rune) rune {
		if c == '\r' || c == '\n' || c == ' ' || c == '\t' {
			return -1
		}
		return c
	}, raw)
	out, err := base64.StdEncoding.DecodeString(string(clean))
	if err != nil {
		out, _ = base64.RawStdEncoding.DecodeString(strings.TrimRight(string(clean), "="))
	}
	return bytes.NewReader(out)
}

// l6popText converte bytes no charset declarado para UTF-8 e normaliza as
// quebras de linha para CRLF.
func l6popText(data []byte, charset string) string {
	s := string(data)
	if charset != "" && !strings.EqualFold(charset, "utf-8") && !strings.EqualFold(charset, "us-ascii") {
		if r, err := l6popCharset(charset, bytes.NewReader(data)); err == nil {
			if b, err := io.ReadAll(r); err == nil {
				s = string(b)
			}
		}
	} else if !utf8.ValidString(s) {
		// charset ausente com bytes de 8 bits: o Protheus é Windows-1252
		if r, err := l6popCharset("windows-1252", bytes.NewReader(data)); err == nil {
			if b, err := io.ReadAll(r); err == nil {
				s = string(b)
			}
		}
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\n", "\r\n")
}

// l6popNomeAnexo devolve um nome de arquivo seguro: só o último componente
// (sem diretórios nem ".."), sem caracteres inválidos em sistemas de arquivos.
func l6popNomeAnexo(nome string, seq int) string {
	nome = strings.ReplaceAll(nome, `\`, "/")
	if i := strings.LastIndex(nome, "/"); i >= 0 {
		nome = nome[i+1:]
	}
	nome = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"|?*`, r) || !unicode.IsPrint(r) {
			return '_'
		}
		return r
	}, nome)
	nome = strings.Trim(nome, " .")
	if nome == "" {
		return "anexo_" + strconv.Itoa(seq)
	}
	return nome
}

type l6popAnexo struct {
	nome string
	data []byte
}

// l6popMsg é o conteúdo extraído de uma mensagem.
type l6popMsg struct {
	from, to, cc, bcc, subject string
	plain, html                string
	hasPlain, hasHTML          bool
	anexos                     []l6popAnexo
}

func l6popParse(raw []byte) (*l6popMsg, error) {
	m, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	out := &l6popMsg{
		from: l6popHdr(m.Header, "From"), to: l6popHdr(m.Header, "To"), cc: l6popHdr(m.Header, "Cc"),
		bcc: l6popHdr(m.Header, "Bcc"), subject: l6popHdr(m.Header, "Subject"),
	}
	out.walk(textproto.MIMEHeader(m.Header), m.Body)
	return out, nil
}

// walk percorre uma parte MIME: texto vira corpo (plain tem preferência
// sobre html), o resto vira anexo.
func (o *l6popMsg) walk(h textproto.MIMEHeader, body io.Reader) {
	ct, params, err := mime.ParseMediaType(h.Get("Content-Type"))
	if err != nil || ct == "" {
		ct, params = "text/plain", map[string]string{}
	}
	if strings.HasPrefix(ct, "multipart/") && params["boundary"] != "" {
		mr := multipart.NewReader(body, params["boundary"])
		for {
			p, err := mr.NextRawPart()
			if err != nil {
				return
			}
			o.walk(p.Header, p)
		}
	}
	disp, dp, _ := mime.ParseMediaType(h.Get("Content-Disposition"))
	nome := dp["filename"]
	if nome == "" {
		nome = params["name"]
	}
	if d, err := l6popWD.DecodeHeader(nome); err == nil {
		nome = d
	}
	data, _ := io.ReadAll(l6popDecodeCTE(body, h.Get("Content-Transfer-Encoding")))
	texto := ct == "text/plain" || ct == "text/html"
	if texto && !strings.EqualFold(disp, "attachment") && nome == "" {
		s := l6popText(data, params["charset"])
		if ct == "text/plain" && !o.hasPlain {
			o.plain, o.hasPlain = s, true
		} else if ct == "text/html" && !o.hasHTML {
			o.html, o.hasHTML = s, true
		}
		return
	}
	o.anexos = append(o.anexos, l6popAnexo{nome: nome, data: data})
}

func (o *l6popMsg) corpo() string {
	if o.hasPlain {
		return o.plain
	}
	return o.html
}

// l6popSalva grava os anexos em dir e devolve os elementos de aFiles
// ({caminho, tamanho}).
func (o *l6popMsg) salva(dir string) ([]advplrt.Value, error) {
	var res []advplrt.Value
	if dir == "" || len(o.anexos) == 0 {
		return res, nil
	}
	dir = normPath(dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	for i, a := range o.anexos {
		p := filepath.Join(dir, l6popNomeAnexo(a.nome, i+1))
		if err := os.WriteFile(p, a.data, 0o644); err != nil {
			return nil, err
		}
		res = append(res, advplrt.NewArray([]advplrt.Value{advplrt.NewString(p), advplrt.NewNumber(float64(len(a.data)))}))
	}
	return res, nil
}

// ------------------------------------------------------------- registro

func (v *VM) registerLeva6Pop(n map[string]nativeFn, s *l6MailSess) {
	naoObjeto := func(fn string) error {
		return advplrt.NewError("variable is not an object  on " + fn + "(AP5MAIL.PRW)")
	}
	setRef := func(_ []advplrt.Value, i int, val advplrt.Value) { v.gravaRefArg(i, val) }
	// conta devolve (n, ok); sem conexão deixa n=0 e o erro medido.
	conta := func() (int, bool) {
		if s.pop == nil {
			s.lastErr = l6popNoConn
			return 0, false
		}
		txt, err := s.pop.cmd("STAT")
		if err != nil {
			s.lastErr = l6mailErrText(err)
			return 0, false
		}
		f := strings.Fields(txt)
		if len(f) == 0 {
			s.lastErr = l6MailOpFailed
			return 0, false
		}
		c, err := strconv.Atoi(f[0])
		if err != nil {
			s.lastErr = l6MailOpFailed
			return 0, false
		}
		return c, true
	}
	// recebe devolve a mensagem nNum já extraída; erros ficam em lastErr.
	recebe := func(num int, path string, del bool) (*l6popMsg, []advplrt.Value, bool) {
		if s.pop == nil {
			s.lastErr = l6popNoConn
			return nil, nil, false
		}
		raw, err := s.pop.retr(num)
		if err != nil {
			s.lastErr = l6mailErrText(err)
			return nil, nil, false
		}
		m, err := l6popParse(raw)
		if err != nil {
			s.lastErr = l6mailErrText(err)
			return nil, nil, false
		}
		files, err := m.salva(strings.TrimSpace(path))
		if err != nil {
			s.lastErr = l6mailErrText(err)
			return nil, nil, false
		}
		if del {
			if _, err := s.pop.cmd("DELE " + strconv.Itoa(num)); err != nil {
				s.lastErr = l6mailErrText(err)
			}
		}
		s.lastErr = ""
		return m, files, true
	}

	n["MAILPOPON"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.used, s.popUsed = true, true
		if s.pop != nil {
			_, _ = s.pop.cmd("QUIT")
			s.pop.close()
			s.pop = nil
		}
		user, pass := advplrt.Deref(getArg(args, 1)), advplrt.Deref(getArg(args, 2))
		if _, ok := user.(*advplrt.StringValue); !ok {
			return advplrt.Nil, advplrt.NewError("argument #2 error, expected C->U,  function INIT")
		}
		if _, ok := pass.(*advplrt.StringValue); !ok {
			return advplrt.Nil, advplrt.NewError("argument #3 error, expected C->U,  function INIT")
		}
		tmo := 60.0
		if t := advplrt.Deref(getArg(args, 3)); t != nil && t != advplrt.Nil {
			if _, ok := t.(*advplrt.NumberValue); !ok {
				return advplrt.Nil, advplrt.NewError("argument #0 error, expected N->C,  function SETPOPTIMEOUT")
			}
			if f := optNum(args, 3, 60); f > 0 {
				tmo = f
			}
		}
		p, err := l6popDial(getArgString(args, 0, ""), advplrt.ToString(user), advplrt.ToString(pass),
			time.Duration(tmo*float64(time.Second)))
		if err != nil {
			s.lastErr = l6mailErrText(err)
			return advplrt.False, nil
		}
		s.pop = p
		s.lastErr = ""
		return advplrt.True, nil
	}
	n["MAILPOPOFF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if !s.popUsed {
			return advplrt.Nil, naoObjeto("MAILPOPOFF")
		}
		if s.pop != nil {
			_, _ = s.pop.cmd("QUIT") // o QUIT efetiva os DELE
			s.pop.close()
			s.pop = nil
		}
		s.lastErr = l6popOK
		return advplrt.True, nil
	}
	n["POPMSGCOUNT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if !s.popUsed {
			return advplrt.Nil, naoObjeto("POPMSGCOUNT")
		}
		c, ok := conta()
		setRef(args, 0, advplrt.NewNumber(float64(c)))
		return advplrt.NewBool(ok), nil
	}
	n["_POPMSGCOUNT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		c, ok := conta()
		return advplrt.NewArray([]advplrt.Value{advplrt.NewNumber(float64(c)), advplrt.NewBool(ok)}), nil
	}
	n["MAILRECEIVE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if !s.popUsed {
			return advplrt.Nil, advplrt.NewError("argument #0 error, expected O->U,  function RECEIVE")
		}
		m, files, ok := recebe(int(optNum(args, 0, 0)), getArgString(args, 8, ""), advplrt.ToBool(getArg(args, 9)))
		if !ok {
			return advplrt.False, nil
		}
		for i, val := range []string{m.from, m.to, m.cc, m.bcc, m.subject, m.corpo()} {
			setRef(args, i+1, advplrt.NewString(val))
		}
		if arr, ok := advplrt.Deref(getArg(args, 7)).(*advplrt.ArrayValue); ok {
			arr.Elements = append(arr.Elements, files...)
		}
		return advplrt.True, nil
	}
	n["_MAILRECEIVE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		// _MailReceive(nNum, cPath, lDelete): argumentos deslocados em relação a MailReceive.
		m, files, ok := recebe(int(optNum(args, 0, 0)), getArgString(args, 1, ""), advplrt.ToBool(getArg(args, 2)))
		str := func(x string) advplrt.Value { return advplrt.NewString(x) }
		if !ok {
			e := str("")
			return advplrt.NewArray([]advplrt.Value{e, e, e, e, e, e, advplrt.NewArray([]advplrt.Value{}), advplrt.False}), nil
		}
		return advplrt.NewArray([]advplrt.Value{str(m.from), str(m.to), str(m.cc), str(m.bcc), str(m.subject),
			str(m.corpo()), advplrt.NewArray(files), advplrt.True}), nil
	}
}
