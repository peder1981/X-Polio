package vm

import (
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/textproto"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// l6fakeSMTP é um servidor SMTP mínimo em loopback: anuncia AUTH PLAIN,
// aceita tudo e guarda as mensagens recebidas.
type l6fakeSMTP struct {
	ln   net.Listener
	mu   sync.Mutex
	msgs []string
	rcpt []string
	auth []string
}

func newL6FakeSMTP(t *testing.T) *l6fakeSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &l6fakeSMTP{ln: ln}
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

func (s *l6fakeSMTP) addr() string { return s.ln.Addr().String() }

func (s *l6fakeSMTP) serve(c net.Conn) {
	defer c.Close()
	tp := textproto.NewConn(c)
	tp.PrintfLine("220 fake ESMTP")
	for {
		line, err := tp.ReadLine()
		if err != nil {
			return
		}
		up := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(up, "EHLO"):
			c.Write([]byte("250-fake\r\n250 AUTH PLAIN\r\n"))
		case strings.HasPrefix(up, "HELO"):
			tp.PrintfLine("250 fake")
		case strings.HasPrefix(up, "AUTH PLAIN"):
			raw, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(line[len("AUTH PLAIN"):]))
			s.mu.Lock()
			s.auth = append(s.auth, strings.ReplaceAll(string(raw), "\x00", "|"))
			s.mu.Unlock()
			tp.PrintfLine("235 ok")
		case strings.HasPrefix(up, "MAIL"):
			tp.PrintfLine("250 ok")
		case strings.HasPrefix(up, "RCPT"):
			s.mu.Lock()
			s.rcpt = append(s.rcpt, strings.Trim(line[len("RCPT TO:"):], "<> "))
			s.mu.Unlock()
			tp.PrintfLine("250 ok")
		case up == "DATA":
			tp.PrintfLine("354 go")
			b, _ := io.ReadAll(tp.DotReader())
			s.mu.Lock()
			s.msgs = append(s.msgs, string(b))
			s.mu.Unlock()
			tp.PrintfLine("250 queued")
		case up == "QUIT":
			tp.PrintfLine("221 bye")
			return
		default:
			tp.PrintfLine("250 ok")
		}
	}
}

// corpo decodifica a parte base64 do corpo da primeira mensagem.
func l6bodyOf(msg string) string {
	msg = strings.ReplaceAll(msg, "\r\n", "\n")
	i := strings.Index(msg, "\n\n")
	if i < 0 {
		return ""
	}
	raw, _ := base64.StdEncoding.DecodeString(strings.ReplaceAll(strings.TrimSpace(msg[i+2:]), "\n", ""))
	return string(raw)
}

func TestLeva6MailSequenciaClassica(t *testing.T) {
	srv := newL6FakeSMTP(t)
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    ConOut(cValToChar(MailSmtpOn("%s", "", "", 5)))
    ConOut(cValToChar(MailAuth("usr", "pwd")))
    ConOut(cValToChar(MailSend("de@x.com", {"a@y.com", "b@y.com"}, {"c@y.com"}, {"d@y.com"}, "Assunto", "<b>oi</b>")))
    ConOut("<" + MailGetErr() + ">")
    ConOut(cValToChar(MailSmtpOff()))
Return
`, srv.addr()))
	if out != ".T.\n.T.\n.T.\n<>\n.T." {
		t.Fatalf("saída %q", out)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.auth) != 1 || srv.auth[0] != "|usr|pwd" {
		t.Errorf("auth %q", srv.auth)
	}
	if strings.Join(srv.rcpt, ",") != "a@y.com,b@y.com,c@y.com,d@y.com" {
		t.Errorf("rcpt %q", srv.rcpt)
	}
	if len(srv.msgs) != 1 || l6bodyOf(srv.msgs[0]) != "<b>oi</b>" ||
		!strings.Contains(srv.msgs[0], "Subject: Assunto") || !strings.Contains(srv.msgs[0], "text/html") ||
		strings.Contains(srv.msgs[0], "d@y.com") {
		t.Errorf("mensagem %q", srv.msgs)
	}
}

func TestLeva6MailFalhas(t *testing.T) {
	// porta fechada: o servidor nasce e morre para a porta ficar livre
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	morta := ln.Addr().String()
	ln.Close()
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    ConOut(cValToChar(MailSmtpOn("%s", "", "", 2)))
    ConOut(MailGetErr())
    ConOut(cValToChar(MailAuth("u", "p")))
    ConOut(MailGetErr())
    ConOut(cValToChar(MailSend("a@b.c", {"d@e.f"}, {}, {}, "x", "y")))
    ConOut(cValToChar(MailSmtpOff()))
Return
`, morta))
	if out != ".F.\nOperation failed.\n.F.\nOperation failed.\n.F.\n.T." {
		t.Fatalf("saída %q", out)
	}
}

func TestLeva6MailGetErrSemConexaoPrevia(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local cE := ""
    Try
        MailGetErr()
    Catch oE
        cE := oE:Description
    EndTry
    ConOut(cE)
Return
`)
	if !strings.Contains(out, "variable is not an object") {
		t.Fatalf("saída %q", out)
	}
}

func TestLeva6MailAnexo(t *testing.T) {
	srv := newL6FakeSMTP(t)
	dir := t.TempDir()
	arq := filepath.Join(dir, "dados.txt")
	os.WriteFile(arq, []byte("conteudo anexo"), 0o644)
	rodaComBanco(t, fmt.Sprintf(`
User Function T()
    MailSmtpOn("%s", "", "", 5)
    MailSend("de@x.com", "a@y.com", Nil, Nil, "S", "corpo", {"%s"}, .T.)
    MailSmtpOff()
Return
`, srv.addr(), filepath.ToSlash(arq)))
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.msgs) != 1 || !strings.Contains(srv.msgs[0], "multipart/mixed") ||
		!strings.Contains(srv.msgs[0], `filename="dados.txt"`) || !strings.Contains(srv.msgs[0], "text/plain") ||
		!strings.Contains(srv.msgs[0], base64.StdEncoding.EncodeToString([]byte("conteudo anexo"))) {
		t.Errorf("mensagem %q", srv.msgs)
	}
}

// l6fakeFTP: servidor FTP mínimo (USER/PASS/CWD/TYPE/PASV/STOR/RETR/QUIT).
func newL6FakeFTP(t *testing.T) (addr string, files *sync.Map, cwd *string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	files = &sync.Map{}
	cwd = new(string)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				tp := textproto.NewConn(c)
				tp.PrintfLine("220 fake ftp")
				var dl net.Listener
				for {
					line, err := tp.ReadLine()
					if err != nil {
						return
					}
					cmd, arg, _ := strings.Cut(line, " ")
					switch strings.ToUpper(cmd) {
					case "USER":
						tp.PrintfLine("331 senha")
					case "PASS":
						if arg == "ruim" {
							tp.PrintfLine("530 negado")
						} else {
							tp.PrintfLine("230 ok")
						}
					case "TYPE":
						tp.PrintfLine("200 ok")
					case "CWD":
						if arg == "/nao" {
							tp.PrintfLine("550 sem dir")
						} else {
							*cwd = arg
							tp.PrintfLine("250 ok")
						}
					case "PASV":
						dl, _ = net.Listen("tcp", "127.0.0.1:0")
						p := dl.Addr().(*net.TCPAddr).Port
						tp.PrintfLine("227 Entering Passive Mode (127,0,0,1,%d,%d)", p/256, p%256)
					case "STOR":
						tp.PrintfLine("150 abrindo")
						dc, _ := dl.Accept()
						b, _ := io.ReadAll(dc)
						dc.Close()
						dl.Close()
						files.Store(arg, string(b))
						tp.PrintfLine("226 ok")
					case "RETR":
						v, ok := files.Load(arg)
						if !ok {
							dl.Close()
							tp.PrintfLine("550 nao existe")
							continue
						}
						tp.PrintfLine("150 abrindo")
						dc, _ := dl.Accept()
						io.WriteString(dc, v.(string))
						dc.Close()
						dl.Close()
						tp.PrintfLine("226 ok")
					case "QUIT":
						tp.PrintfLine("221 tchau")
						return
					default:
						tp.PrintfLine("200 ok")
					}
				}
			}()
		}
	}()
	return ln.Addr().String(), files, cwd
}

func TestLeva6FTPFuncoes(t *testing.T) {
	addr, files, cwd := newL6FakeFTP(t)
	host, port, _ := net.SplitHostPort(addr)
	dir := t.TempDir()
	envio := filepath.ToSlash(filepath.Join(dir, "envio.txt"))
	volta := filepath.ToSlash(filepath.Join(dir, "volta.txt"))
	os.WriteFile(envio, []byte("dados ftp"), 0o644)
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    ConOut(cValToChar(FTPUpload("%s", "x.txt")))
    ConOut(cValToChar(FTPConnect("%s", %s, "u", "ruim")))
    ConOut(cValToChar(FTPConnect("%s", %s, "u", "p")))
    ConOut(cValToChar(FTPDirChange("/nao")))
    ConOut(cValToChar(FTPDirChange("\pasta")))
    ConOut(cValToChar(FTPUpload("%s", "x.txt")))
    ConOut(cValToChar(FTPUpload("/nao/existe", "y.txt")))
    ConOut(cValToChar(FTPDownload("%s", "x.txt")))
    ConOut(cValToChar(FTPDownload("%s", "nada.txt")))
    ConOut(cValToChar(FTPDisconnect()))
    ConOut(cValToChar(FTPDisconnect()))
    ConOut(cValToChar(FTPDirChange("/")))
Return
`, envio, host, port, host, port, envio, volta, volta))
	if out != ".F.\n.F.\n.T.\n.F.\n.T.\n.T.\n.F.\n.T.\n.F.\n.T.\n.F.\n.F." {
		t.Fatalf("saída %q", out)
	}
	if v, _ := files.Load("x.txt"); v != "dados ftp" {
		t.Errorf("servidor recebeu %v", v)
	}
	if *cwd != "/pasta" {
		t.Errorf("cwd %q", *cwd)
	}
	if b, _ := os.ReadFile(volta); string(b) != "dados ftp" {
		t.Errorf("download %q", b)
	}
}

func TestLeva6WFArquivos(t *testing.T) {
	dir := filepath.ToSlash(t.TempDir())
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    ConOut(cValToChar(WFSaveFile("%s/a.htm", "<p>ola</p>")))
    ConOut(WFLoadFile("%s/a.htm"))
    ConOut("<" + WFLoadFile("%s/nao.htm") + ">")
    ConOut(cValToChar(WFSaveFile("%s/naoexiste/a.htm", "x")))
Return
`, dir, dir, dir, dir))
	if out != ".T.\n<p>ola</p>\n<>\n-1" {
		t.Fatalf("saída %q", out)
	}
}

func TestLeva6WFProcessMontaHTMLEEnvia(t *testing.T) {
	srv := newL6FakeSMTP(t)
	dir := filepath.ToSlash(t.TempDir())
	os.WriteFile(filepath.Join(dir, "m.htm"), []byte(
		"<p>Ola %nome%, total %total%</p><table><tr><td>Item</td></tr>"+
			"<tr><td>%it.cod%</td><td>%it.desc%</td></tr></table>"), 0o644)
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local oP
    Local oH
    Local cId
    TCSqlExec("CREATE TABLE SX6 (X6_FIL TEXT, X6_VAR TEXT, X6_TIPO TEXT, X6_CONTEUD TEXT, D_E_L_E_T_ TEXT)")
    TCSqlExec("INSERT INTO SX6 VALUES ('  ','MV_RELSERV','C','%s',' ')")
    TCSqlExec("INSERT INTO SX6 VALUES ('  ','MV_RELFROM','C','wf@x.com',' ')")
    oP := TWFProcess():New("T001", "Teste")
    oP:NewTask("Aprovacao", "%s/m.htm")
    oP:cSubject := "Pedido 1"
    oP:cTo := "dest@y.com"
    oH := oP:oHtml
    oH:ValByName("nome", "Maria")
    oH:ValByName("total", 12.5)
    AAdd(oH:ValByName("it.cod"), "A1")
    AAdd(oH:ValByName("it.desc"), "Caneta")
    AAdd(oH:ValByName("it.cod"), "B2")
    AAdd(oH:ValByName("it.desc"), "Lapis")
    ConOut(cValToChar(oH:ValByName("nome")))
    cId := oP:Start()
    ConOut(cValToChar(Len(cId)))
    ConOut(oP:cHtmlResult)
    oP:Finish()
    oP:Free()
Return
`, srv.addr(), dir))
	esperado := "Maria\n" + strconv.Itoa(10+len(l6bWFToken(time.Now()))) + "\n<p>Ola Maria, total 12.5</p><table><tr><td>Item</td></tr>" +
		"<tr><td>A1</td><td>Caneta</td></tr><tr><td>B2</td><td>Lapis</td></tr></table>"
	if out != esperado {
		t.Fatalf("saída %q\nesperado %q", out, esperado)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.msgs) != 1 || !strings.Contains(srv.msgs[0], "Subject: Pedido 1") ||
		!strings.Contains(l6bodyOf(srv.msgs[0]), "A1") || strings.Join(srv.rcpt, ",") != "dest@y.com" ||
		!strings.Contains(srv.msgs[0], "From: wf@x.com") {
		t.Errorf("mensagem %q rcpt %q", srv.msgs, srv.rcpt)
	}
}

func TestLeva6WFNotifyAdmin(t *testing.T) {
	srv := newL6FakeSMTP(t)
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    TCSqlExec("CREATE TABLE SX6 (X6_FIL TEXT, X6_VAR TEXT, X6_TIPO TEXT, X6_CONTEUD TEXT, D_E_L_E_T_ TEXT)")
    TCSqlExec("INSERT INTO SX6 VALUES ('  ','MV_RELSERV','C','%s',' ')")
    TCSqlExec("INSERT INTO SX6 VALUES ('  ','MV_RELFROM','C','wf@x.com',' ')")
    ConOut(cValToChar(WFNotifyAdmin("adm@y.com", "Alerta", "<p>falhou</p>")))
Return
`, srv.addr()))
	if out != ".T." {
		t.Fatalf("saída %q", out)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.msgs) != 1 || l6bodyOf(srv.msgs[0]) != "<p>falhou</p>" {
		t.Errorf("mensagem %q", srv.msgs)
	}
}

func TestLeva6TNewProcessExecutaAcao(t *testing.T) {
	out := rodaComBanco(t, `
User Function T()
    Local oP := TNewProcess():New("XPTO", "Titulo", {|oSelf| Acao(oSelf)}, "desc", "")
Return
Static Function Acao(oSelf)
    oSelf:SetRegua1(3)
    oSelf:IncRegua1("passo")
    ConOut("acao " + ValType(oSelf))
Return
`)
	if out != "acao O" {
		t.Fatalf("saída %q", out)
	}
}

// CR/LF em remetente, destinatário ou nome de anexo é injeção de
// cabeçalho (mesmo com o endereço puro entre <> válido): MailSend devolve
// .F., MailGetErr explica e nada é enviado.
func TestLeva6MailRejeitaInjecaoDeCabecalho(t *testing.T) {
	srv := newL6FakeSMTP(t)
	dir := t.TempDir()
	anexo := filepath.Join(dir, "a\r\nX-Evil: 1.txt")
	if err := os.WriteFile(anexo, []byte("x"), 0o600); err != nil {
		t.Skip("sistema de arquivos não aceita CR/LF em nome")
	}
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local cNL := Chr(13) + Chr(10)
    MailSmtpOn("%s", "", "", 5)
    ConOut(cValToChar(MailSend("x <de@x.com>" + cNL + "Bcc: v@z.com", {"a@y.com"}, {}, {}, "S", "b")))
    ConOut(cValToChar(Empty(MailGetErr())))
    ConOut(cValToChar(MailSend("de@x.com", {"a <a@y.com>" + cNL + "Bcc: v@z.com"}, {}, {}, "S", "b")))
    ConOut(cValToChar(MailSend("de@x.com", {"a@y.com"}, {"c <c@y.com>" + cNL + "Bcc: v@z.com"}, {}, "S", "b")))
    ConOut(cValToChar(MailSend("de@x.com", {"a@y.com"}, {}, {"d <d@y.com>" + cNL + "Bcc: v@z.com"}, "S", "b")))
    ConOut(cValToChar(MailSend("de@x.com", {"a@y.com"}, {}, {}, "S", "b", {"%s/a" + cNL + "X-Evil: 1.txt"})))
    ConOut(cValToChar(MailSend("de@x.com", {"a@y.com"}, {}, {}, "S", "b")))
Return
`, srv.addr(), dir))
	if want := ".F.\n.F.\n.F.\n.F.\n.F.\n.F.\n.T."; out != want {
		t.Fatalf("saída %q", out)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.msgs) != 1 || strings.Contains(srv.msgs[0], "v@z.com") || strings.Contains(srv.msgs[0], "X-Evil") {
		t.Errorf("mensagens %q", srv.msgs)
	}
}

// TMailMessage:Send pelo gerente devolve código de erro (1) com CR/LF no
// remetente/destinatário; o caminho direto (SetServer) falha com erro.
func TestLeva6TMailMessageRejeitaInjecao(t *testing.T) {
	srv := newL6FakeSMTP(t)
	host, port, _ := net.SplitHostPort(srv.addr())
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local cNL := Chr(13) + Chr(10)
    Local oS := TMailManager():New()
    Local oM := TMailMessage():New()
    oS:Init("", "%s", "usr", "pwd", 0, %s)
    oS:SetUseSSL(.F.)
    oS:SetUseTLS(.F.)
    oS:SMTPConnect()
    oM:Clear()
    oM:cFrom := "de@x.com"
    oM:cTo := "a <a@y.com>" + cNL + "Bcc: v@z.com"
    oM:cBody := "b"
    ConOut(cValToChar(oM:Send(oS)))
    oM:cTo := "a@y.com"
    oM:cFrom := "x <de@x.com>" + cNL + "Bcc: v@z.com"
    ConOut(cValToChar(oM:Send(oS)))
Return
`, host, port))
	if out != "1\n1" {
		t.Fatalf("saída %q", out)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.msgs) != 0 {
		t.Errorf("mensagens %q", srv.msgs)
	}
}

// Caminho direto do TMailMessage (SetServer/Send): assunto com CR/LF é erro.
func TestLeva6TMailMessageDiretoRejeitaAssuntoComCRLF(t *testing.T) {
	srv := newL6FakeSMTP(t)
	host, port, _ := net.SplitHostPort(srv.addr())
	_, _, err := rodaPrg(t, fmt.Sprintf(`
User Function T()
    Local oM := TMailMessage():New()
    oM:SetServer("%s", "%s")
    oM:SetFrom("de@x.com")
    oM:AddTo("a@y.com")
    oM:SetSubject("S" + Chr(13) + Chr(10) + "Bcc: v@z.com")
    oM:SetBody("b")
    oM:Send()
Return
`, host, port))
	if err == nil || !strings.Contains(err.Error(), "CR/LF") {
		t.Fatalf("erro %v", err)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.msgs) != 0 {
		t.Errorf("mensagens %q", srv.msgs)
	}
}

// CR/LF em argumento de comando FTP é injeção de comando: recusado sem
// chegar ao servidor.
func TestLeva6FTPRejeitaCRLFNoComando(t *testing.T) {
	addr, _, cwd := newL6FakeFTP(t)
	host, port, _ := net.SplitHostPort(addr)
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    ConOut(cValToChar(FTPConnect("%s", %s, "u", "p")))
    ConOut(cValToChar(FTPDirChange("/ok" + Chr(13) + Chr(10) + "DELE x")))
    ConOut(cValToChar(FTPDirChange("/bom")))
Return
`, host, port))
	if out != ".T.\n.F.\n.T." {
		t.Fatalf("saída %q", out)
	}
	if *cwd != "/bom" {
		t.Errorf("cwd %q", *cwd)
	}
}

// Servidor que não responde no canal de controle: a leitura expira (o
// FTPConnect devolve .F. em vez de pendurar a VM).
func TestLeva6FTPControleTemDeadlineDeLeitura(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() { // aceita e fica mudo
				buf := make([]byte, 64)
				for {
					if _, err := c.Read(buf); err != nil {
						return
					}
				}
			}()
		}
	}()
	old := ftpCtrlReadTimeout
	ftpCtrlReadTimeout = 300 * time.Millisecond
	defer func() { ftpCtrlReadTimeout = old }()
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	feito := make(chan string, 1)
	go func() {
		feito <- rodaComBanco(t, fmt.Sprintf(`
User Function T()
    ConOut(cValToChar(FTPConnect("%s", %s, "u", "p")))
Return
`, host, port))
	}()
	select {
	case out := <-feito:
		if out != ".F." {
			t.Fatalf("saída %q", out)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("FTPConnect pendurou: sem deadline de leitura no canal de controle")
	}
}
