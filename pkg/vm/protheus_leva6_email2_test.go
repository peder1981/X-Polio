package vm

import (
	"fmt"
	"net"
	"strings"
	"testing"
)

// Comandos do ap5mail.ch: CONNECT SMTP / SEND MAIL / GET MAIL ERROR /
// DISCONNECT SMTP viram MailSmtpOn / MailSend / MailGetErr / MailSmtpOff.
func TestLeva6EmailComandos(t *testing.T) {
	srv := newL6FakeSMTP(t)
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local cServer := "%s"
    Local cConta  := "usr"
    Local cSenha  := "pwd"
    Local cMsg    := ""
    Local lOk     := .F.
    CONNECT SMTP SERVER cServer ACCOUNT cConta PASSWORD cSenha TIMEOUT 5 RESULT lOk
    ConOut("conn " + cValToChar(lOk))
    If !MailAuth(cConta, cSenha)
        ConOut("auth falhou")
    EndIf
    SEND MAIL FROM "de@x.com" TO "a@y.com;b@y.com" CC "c@y.com" BCC "d@y.com" SUBJECT "Ass" + "unto" BODY "<b>oi</b>" RESULT lOk
    ConOut("send " + cValToChar(lOk))
    SEND MAIL FROM "de@x.com" TO "a@y.com" SUBJECT "Sem resultado" BODY "corpo"
    GET MAIL ERROR cMsg
    ConOut("err <" + cMsg + ">")
    DISCONNECT SMTP SERVER RESULT lOk
    ConOut("off " + cValToChar(lOk))
    DISCONNECT SMTP SERVER
Return
`, srv.addr()))
	if out != "conn .T.\nsend .T.\nerr <>\noff .T." {
		t.Fatalf("saída %q", out)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.msgs) != 2 || !strings.Contains(srv.msgs[0], "Subject: Assunto") ||
		l6bodyOf(srv.msgs[0]) != "<b>oi</b>" {
		t.Fatalf("mensagens %q", srv.msgs)
	}
	if strings.Join(srv.rcpt, ",") != "a@y.com,b@y.com,c@y.com,d@y.com,a@y.com" {
		t.Errorf("rcpt %q", srv.rcpt)
	}
}

func TestLeva6EmailComandosFalha(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	morta := ln.Addr().String()
	ln.Close()
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local cMsg := ""
    Local lOk  := .T.
    CONNECT SMTP SERVER "%s" ACCOUNT "u" PASSWORD "p" TIMEOUT 2 RESULT lOk
    ConOut(cValToChar(lOk))
    GET MAIL ERROR cMsg
    ConOut(cMsg)
    SEND MAIL FROM "a@b.com" TO "c@d.com" ATTACHMENT "/nao/existe" SUBJECT "x" BODY "y" FORMAT TEXT RESULT lOk
    ConOut(cValToChar(lOk))
Return
`, morta))
	if out != ".F.\nOperation failed.\n.F." {
		t.Fatalf("saída %q", out)
	}
}

// TMailManager + TMailMessage:Send(oServer) contra SMTP falso em loopback.
func TestLeva6TMailManagerEnvia(t *testing.T) {
	srv := newL6FakeSMTP(t)
	host, port, _ := net.SplitHostPort(srv.addr())
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local oS := TMailManager():New()
    Local oM := TMailMessage():New()
    Local nR := 0
    ConOut(cValToChar(oS:Init("", "%s", "usr", "pwd", 0, %s)))
    ConOut(cValToChar(oS:SetSMTPTimeout(5)))
    oS:SetUseSSL(.F.)
    oS:SetUseTLS(.F.)
    ConOut(cValToChar(oS:SMTPAuth("usr", "pwd")))
    ConOut(cValToChar(oS:SMTPConnect()))
    ConOut(cValToChar(oS:SMTPAuth("usr", "pwd")))
    oM:Clear()
    oM:cFrom := "de@x.com"
    oM:cTo := "a@y.com"
    oM:cSubject := "Assunto"
    oM:cBody := "<b>oi</b>"
    nR := oM:Send(oS)
    ConOut(cValToChar(nR) + " " + oS:GetErrorString(nR))
    ConOut(cValToChar(oS:SMTPDisconnect()))
    nR := oM:Send(oS)
    ConOut(cValToChar(nR) + " " + oS:GetErrorString(nR))
    ConOut(oS:GetErrorString(2))
    ConOut(oS:GetErrorString(150))
    ConOut(cValToChar(oM:AttachFile("/nao/existe.txt")))
Return
`, host, port))
	want := "0\n0\n1\n0\n0\n0 Operation completed successfully.\n0\n12 There was no response from the server.\nThe connection failed.\nError code (150) is unexpected.\n-1"
	if out != want {
		t.Fatalf("saída %q", out)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if len(srv.msgs) != 1 || l6bodyOf(srv.msgs[0]) != "<b>oi</b>" || strings.Join(srv.auth, ",") != "|usr|pwd" {
		t.Errorf("msgs %q auth %q", srv.msgs, srv.auth)
	}
}

func TestLeva6TMailManagerFalhaConexao(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	ln.Close()
	out := rodaComBanco(t, fmt.Sprintf(`
User Function T()
    Local oS := TMailManager():New()
    oS:Init("", "127.0.0.1", "", "", 0, %s)
    oS:SetSMTPTimeout(2)
    ConOut(cValToChar(oS:SMTPConnect()))
    oS:Init("", "", "", "", 0, 25)
    ConOut(cValToChar(oS:SMTPConnect()))
Return
`, port))
	if out != "1\n1" {
		t.Fatalf("saída %q", out)
	}
}
