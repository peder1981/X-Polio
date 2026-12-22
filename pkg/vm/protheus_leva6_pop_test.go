package vm

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// l6fakePOP é um servidor POP3 mínimo em loopback.
type l6fakePOP struct {
	ln      net.Listener
	mu      sync.Mutex
	msgs    []string
	cmds    []string
	deleted map[int]bool
	mudo    bool // aceita e cumprimenta, mas nunca responde aos comandos
}

func newL6FakePOP(t *testing.T, msgs ...string) *l6fakePOP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &l6fakePOP{ln: ln, msgs: msgs, deleted: map[int]bool{}}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return s
}

func (s *l6fakePOP) addr() string { return s.ln.Addr().String() }

func (s *l6fakePOP) comandos() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Join(s.cmds, "|")
}

func (s *l6fakePOP) serve(c net.Conn) {
	defer c.Close()
	w := func(l string) { c.Write([]byte(l + "\r\n")) }
	w("+OK fake pronto")
	r := bufio.NewReader(c)
	user := ""
	var marcadas []int
	for {
		l, err := r.ReadString('\n')
		if err != nil {
			return
		}
		l = strings.TrimRight(l, "\r\n")
		f := strings.Fields(l)
		if len(f) == 0 {
			w("-ERR vazio")
			continue
		}
		cmd := strings.ToUpper(f[0])
		s.mu.Lock()
		if cmd == "PASS" {
			s.cmds = append(s.cmds, "PASS")
		} else {
			s.cmds = append(s.cmds, l)
		}
		s.mu.Unlock()
		if s.mudo {
			continue
		}
		switch cmd {
		case "USER":
			user = f[1]
			w("+OK")
		case "PASS":
			if user == "ok" && len(f) > 1 && f[1] == "senha" {
				w("+OK logado")
			} else {
				w("-ERR senha invalida")
			}
		case "STAT":
			w(fmt.Sprintf("+OK %d 999", len(s.msgs)))
		case "RETR":
			n, _ := strconv.Atoi(f[1])
			if n < 1 || n > len(s.msgs) {
				w("-ERR sem mensagem")
				continue
			}
			w("+OK")
			for _, ln := range strings.Split(strings.TrimSuffix(s.msgs[n-1], "\r\n"), "\r\n") {
				if strings.HasPrefix(ln, ".") {
					ln = "." + ln
				}
				w(ln)
			}
			w(".")
		case "DELE":
			n, _ := strconv.Atoi(f[1])
			marcadas = append(marcadas, n)
			w("+OK marcada")
		case "QUIT":
			s.mu.Lock()
			for _, n := range marcadas {
				s.deleted[n] = true
			}
			s.mu.Unlock()
			w("+OK tchau")
			return
		default:
			w("-ERR comando")
		}
	}
}

const l6popMsgMulti = "From: =?iso-8859-1?Q?Jos=E9_Silva?= <jose@exemplo.com>\r\n" +
	"To: Maria <maria@exemplo.com>, outro@exemplo.com\r\n" +
	"Cc: copia@exemplo.com\r\n" +
	"Subject: =?iso-8859-1?Q?A=E7=E3o_urgente?=\r\n" +
	"MIME-Version: 1.0\r\n" +
	"Content-Type: multipart/mixed; boundary=\"BB\"\r\n\r\n" +
	"--BB\r\nContent-Type: text/plain; charset=iso-8859-1\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n" +
	"Ol=E1 mundo=\r\n continua\r\nlinha2\r\n" +
	"--BB\r\nContent-Type: text/plain; name=\"../dados.txt\"\r\nContent-Disposition: attachment; filename=\"../dados.txt\"\r\nContent-Transfer-Encoding: base64\r\n\r\n" +
	"aGVsbG8gYW5leG8=\r\n--BB--\r\n"

const l6popMsgHTML = "From: sem@nome.com\r\nTo: a@b.com\r\nSubject: so html\r\nContent-Type: text/html; charset=utf-8\r\n\r\n<p>oi</p>\r\n"

const l6popMsgPonto = "From: x@y.com\r\nSubject: simples\r\n\r\ncorpo simples\r\n.ponto\r\n"

func TestLeva6PopContagem(t *testing.T) {
	srv := newL6FakePOP(t, l6popMsgMulti, l6popMsgHTML, l6popMsgPonto)
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local nC := -1
    ConOut(cValToChar(MailPopOn("%s", "ok", "senha", 5)))
    ConOut(cValToChar(PopMsgCount(@nC)))
    ConOut(cValToChar(nC))
    ConOut(cValToChar(MailPopOff()))
    ConOut("<" + MailGetErr() + ">")
Return
`, srv.addr()))
	if out != ".T.\n.T.\n3\n.T.\n<Operation completed successfully.>" {
		t.Fatalf("saída %q", out)
	}
	if c := srv.comandos(); c != "USER ok|PASS|STAT|QUIT" {
		t.Errorf("comandos %q", c)
	}
}

func TestLeva6PopLoginRuim(t *testing.T) {
	srv := newL6FakePOP(t, l6popMsgHTML)
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local nC := -1
    ConOut(cValToChar(MailPopOn("%s", "ok", "errada", 5)))
    ConOut(MailGetErr())
    ConOut(cValToChar(PopMsgCount(@nC)))
    ConOut(cValToChar(nC))
Return
`, srv.addr()))
	if out != ".F.\nsenha invalida\n.F.\n0" {
		t.Fatalf("saída %q", out)
	}
}

func TestLeva6PopReceberMultipart(t *testing.T) {
	srv := newL6FakePOP(t, l6popMsgMulti, l6popMsgHTML, l6popMsgPonto)
	dir := filepath.Join(t.TempDir(), "recebidos")
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local cF := "", cT := "", cCc := "", cB := "", cS := "", cBd := ""
    Local aF := {}
    ConOut(cValToChar(MailPopOn("%s", "ok", "senha", 5)))
    ConOut(cValToChar(MailReceive(1, @cF, @cT, @cCc, @cB, @cS, @cBd, aF, "%s/", .F.)))
    ConOut(cF)
    ConOut(cT)
    ConOut(cCc)
    ConOut("<" + cB + ">")
    ConOut(cS)
    ConOut(StrTran(StrTran(cBd, Chr(13), "|"), Chr(10), "#"))
    ConOut(cValToChar(Len(aF)))
    ConOut(aF[1][1])
    ConOut(cValToChar(MailReceive(2,,,,,, @cBd, aF, "%s", .F.)))
    ConOut(cBd)
    ConOut(cValToChar(Len(aF)))
    ConOut(cValToChar(MailReceive(3,,,,,, @cBd)))
    ConOut(StrTran(StrTran(cBd, Chr(13), "|"), Chr(10), "#"))
    ConOut(cValToChar(MailReceive(9,,,,,, @cBd)))
    ConOut(MailGetErr())
    MailPopOff()
Return
`, srv.addr(), filepath.ToSlash(dir), filepath.ToSlash(dir)))
	dados := filepath.Join(dir, "dados.txt")
	esperado := strings.Join([]string{
		".T.", ".T.",
		"José Silva <jose@exemplo.com>",
		"Maria <maria@exemplo.com>, outro@exemplo.com",
		"copia@exemplo.com",
		"<>",
		"Ação urgente",
		"Olá mundo continua|#linha2",
		"1",
		filepath.ToSlash(dados),
		".T.",
		"<p>oi</p>\r\n",
		"1",
		".T.",
		"corpo simples|#.ponto|#",
		".F.",
		"sem mensagem",
	}, "\n")
	if got := out; filepath.ToSlash(got) != esperado {
		t.Fatalf("saída\n%q\nesperado\n%q", out, esperado)
	}
	b, err := os.ReadFile(dados)
	if err != nil || string(b) != "hello anexo" {
		t.Fatalf("anexo %q %v", b, err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "dados.txt")); err == nil {
		t.Fatal("anexo escapou do diretório")
	}
}

func TestLeva6PopApagaNoQuit(t *testing.T) {
	srv := newL6FakePOP(t, l6popMsgHTML, l6popMsgPonto)
	rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local cBd := ""
    MailPopOn("%s", "ok", "senha", 5)
    MailReceive(2,,,,,, @cBd, , , .T.)
    MailReceive(1,,,,,, @cBd, , , .F.)
    MailPopOff()
Return
`, srv.addr()))
	if c := srv.comandos(); c != "USER ok|PASS|RETR 2|DELE 2|RETR 1|QUIT" {
		t.Errorf("comandos %q", c)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if !srv.deleted[2] || srv.deleted[1] {
		t.Errorf("apagadas %v", srv.deleted)
	}
}

func TestLeva6PopTimeout(t *testing.T) {
	srv := newL6FakePOP(t)
	srv.mudo = true
	ini := time.Now()
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    ConOut(cValToChar(MailPopOn("%s", "ok", "senha", 1)))
    ConOut(MailGetErr())
Return
`, srv.addr()))
	if out != ".F.\nOperation failed." {
		t.Fatalf("saída %q", out)
	}
	if d := time.Since(ini); d > 5*time.Second {
		t.Errorf("demorou %v", d)
	}
}

func TestLeva6PopSemConexao(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	morta := ln.Addr().String()
	ln.Close()
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local nC := -9
    Local cF := "f"
    Local aF := {}
    Local aR
    Local cE := ""
    Try
        PopMsgCount(@nC)
    Catch oE
        cE := oE:Description
    EndTry
    ConOut(cE)
    cE := ""
    Try
        MailPopOff()
    Catch oE
        cE := oE:Description
    EndTry
    ConOut(cE)
    ConOut(cValToChar(MailPopOn("%s", "u", "p", 2)))
    ConOut(MailGetErr())
    ConOut(cValToChar(MailPopOn("", "u", "p", 2)))
    ConOut(MailGetErr())
    ConOut(cValToChar(PopMsgCount(@nC)) + " " + cValToChar(nC))
    ConOut(MailGetErr())
    ConOut(cValToChar(MailReceive(1, @cF,,,,,, aF, "/tmp/", .F.)) + " " + cF + " " + cValToChar(Len(aF)))
    ConOut(MailGetErr())
    aR := _PopMsgCount()
    ConOut(cValToChar(aR[1]) + " " + cValToChar(aR[2]))
    aR := _MailReceive(1, "/tmp/", .F.)
    ConOut(cValToChar(Len(aR)) + " " + ValType(aR[1]) + ValType(aR[7]) + cValToChar(Len(aR[7])) + " " + cValToChar(aR[8]))
    ConOut(cValToChar(MailPopOff()))
    ConOut(MailGetErr())
    ConOut(cValToChar(MailPopOff()))
Return
`, morta))
	esperado := "variable is not an object  on POPMSGCOUNT(AP5MAIL.PRW)\nvariable is not an object  on MAILPOPOFF(AP5MAIL.PRW)\n.F.\nOperation failed.\n.F.\nOperation failed.\n" +
		".F. 0\nThere was no connection.\n.F. f 0\nThere was no connection.\n0 .F.\n8 CA0 .F.\n.T.\nOperation completed successfully.\n.T."
	if out != esperado {
		t.Fatalf("saída %q\nesperado %q", out, esperado)
	}
}

func TestLeva6PopInServer(t *testing.T) {
	srv := newL6FakePOP(t, l6popMsgHTML, l6popMsgPonto)
	dir := t.TempDir()
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local aR
    MailPopOn("%s", "ok", "senha", 5)
    aR := _PopMsgCount()
    ConOut(cValToChar(aR[1]) + " " + cValToChar(aR[2]))
    aR := _MailReceive(1, "%s", .F.)
    ConOut(cValToChar(Len(aR)) + " " + aR[1] + " " + aR[2] + " " + aR[5] + " " + aR[6] + " " + cValToChar(Len(aR[7])) + " " + cValToChar(aR[8]))
    MailPopOff()
Return
`, srv.addr(), filepath.ToSlash(dir)))
	if out != "2 .T.\n8 sem@nome.com a@b.com so html <p>oi</p>\r\n 0 .T." {
		t.Fatalf("saída %q", out)
	}
}

func TestL6popNomeAnexo(t *testing.T) {
	for in, want := range map[string]string{
		"../dados.txt": "dados.txt", `..\..\x.xml`: "x.xml", "a/b/c.pdf": "c.pdf",
		"..": "anexo_7", "": "anexo_7", `a<b>:c?.txt`: "a_b__c_.txt", "  nota .": "nota",
	} {
		if got := l6popNomeAnexo(in, 7); got != want {
			t.Errorf("%q -> %q, esperado %q", in, got, want)
		}
	}
}

func TestLeva6PopComandosAp5mail(t *testing.T) {
	srv := newL6FakePOP(t, l6popMsgMulti)
	dir := filepath.ToSlash(t.TempDir())
	out := rodaComBanco(t, fmt.Sprintf(`
#include "ap5mail.ch"
User Function T()
    Local nMsgs := 0
    Local cFrom := "", cSub := "", cBody := ""
    Local aFiles := {}
    Local lOk := .F.
    CONNECT POP SERVER "%s" ACCOUNT "ok" PASSWORD "senha" TIMEOUT 5 RESULT lOk
    ConOut(cValToChar(lOk))
    POP MESSAGE COUNT nMsgs
    ConOut(cValToChar(nMsgs))
    RECEIVE MAIL MESSAGE 1 FROM cFrom SUBJECT cSub BODY cBody ATTACHMENT aFiles SAVE IN "%s" DELETE RESULT lOk
    ConOut(cValToChar(lOk) + " " + cFrom + " " + cSub + " " + cValToChar(Len(aFiles)))
    DISCONNECT POP SERVER
Return
`, srv.addr(), dir))
	if out != ".T.\n1\n.T. José Silva <jose@exemplo.com> Ação urgente 1" {
		t.Fatalf("saída %q", out)
	}
	if c := srv.comandos(); c != "USER ok|PASS|STAT|RETR 1|DELE 1|QUIT" {
		t.Errorf("comandos %q", c)
	}
}
