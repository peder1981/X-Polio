package vm

// Leva 6 — grupo email2: classe TMailManager (SMTP) e envio de TMailMessage
// por ela. Códigos de retorno e textos medidos no Protheus real.

import (
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l6MailErrTexts: GetErrorString(n) medido para 0..30 e 100..101; fora disso
// o texto é "Error code (n) is unexpected.".
var l6MailErrTexts = map[int]string{
	0: "Operation completed successfully.", 1: "Operation failed.",
	2: "The connection failed.", 3: "The connection was rejected.",
	4: "The connection was terminated.", 5: "The connection timed-out.",
	6: "There was no connection.", 7: "Name lookup failed.",
	8: "Data port could not be opened.", 9: "Accept failed.",
	10: "The request was denied by the server.",
	11: "The request is not supported by the server.",
	12: "There was no response from the server.",
	13: "Permission denied by the server.",
	14: "The Server failed to connect on the data port.",
	15: "The socket is not opened.", 16: "The socket is already opened or in use.",
	17: "The socket creation failed.", 18: "The socket binding to local port failed.",
	19: "The socket connection failed.", 20: "A timeout occurred.",
	21: "A receive socket error occurred.", 22: "Winsock send command failed.",
	23: "The listen process failed.", 24: "A client socket closure  caused a failure.",
	25: "A server socket closure caused failure.",
	26: "An error occurred as a result of an invalid file type.",
	27: "An error occurred as a result of not being able to open a file.",
	28: "An error occurred as a result of not being able to create a file.",
	29: "A file read error occurred.", 30: "A file write error occurred.",
	100: "The address is not valid.", 101: "The address format is not valid.",
}

// l6MailMgr é o estado de TMailManager.
type l6MailMgr struct {
	smtpHost, user, pass string
	smtpPort             int
	timeout              int
	ssl, tls             bool
	cl                   *smtp.Client
}

func init() {
	registerNativeBase("TMAILMANAGER", l6NewMailMgr)
}

func l6NewMailMgr() *advplrt.ObjectValue {
	obj := advplrt.NewObject("TMailManager", nil)
	obj.Native = &l6MailMgr{timeout: 60}
	return obj
}

// l6mgrNum valida argumento numérico (o Protheus dá erro de tipo senão).
func l6mgrNum(fn string, args []advplrt.Value, i int) (int, error) {
	n, ok := getArg(args, i).(*advplrt.NumberValue)
	if !ok {
		return 0, advplrt.NewError(fmt.Sprintf("argument #%d error, expected N->C,  function %s", i+1, fn))
	}
	return int(n.Val), nil
}

func (m *l6MailMgr) close() {
	if m.cl != nil {
		_ = m.cl.Quit()
		m.cl.Close()
		m.cl = nil
	}
}

func (m *l6MailMgr) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	num := advplrt.NewNumber
	switch method {
	case "NEW":
		return obj, nil
	case "INIT":
		if len(args) == 0 {
			return nil, advplrt.NewError("argument #0 error, expected C->U,  function INIT")
		}
		m.smtpHost = getArgString(args, 1, "")
		m.user = getArgString(args, 2, "")
		m.pass = getArgString(args, 3, "")
		m.smtpPort = 25
		if len(args) > 5 && !advplrt.IsNil(args[5]) {
			p, err := l6mgrNum("INIT", args, 5)
			if err != nil {
				return nil, err
			}
			m.smtpPort = p
		}
		return num(0), nil
	case "SETSMTPTIMEOUT":
		m.timeout = int(optNum(args, 0, 60))
		return num(0), nil
	case "SETUSESSL":
		m.ssl = advplrt.ToBool(getArg(args, 0))
		return advplrt.Nil, nil
	case "SETUSETLS":
		m.tls = advplrt.ToBool(getArg(args, 0))
		return advplrt.Nil, nil
	case "SMTPCONNECT":
		m.close()
		if m.smtpHost == "" {
			return num(1), nil
		}
		port := m.smtpPort
		if port == 0 {
			port = 25
		}
		cl, err := l6DialOpt(net.JoinHostPort(m.smtpHost, fmt.Sprint(port)),
			time.Duration(max(m.timeout, 1))*time.Second, m.ssl, m.tls)
		if err != nil {
			var dns *net.DNSError
			if errors.As(err, &dns) {
				return num(100), nil
			}
			return num(1), nil
		}
		m.cl = cl
		return num(0), nil
	case "SMTPAUTH":
		if m.cl == nil {
			return num(1), nil
		}
		if err := l6Auth(m.cl, getArgString(args, 0, m.user), getArgString(args, 1, m.pass)); err != nil {
			return num(1), nil
		}
		return num(0), nil
	case "SMTPDISCONNECT":
		m.close()
		return num(0), nil
	case "GETERRORSTRING":
		x, ok := getArg(args, 0).(*advplrt.NumberValue)
		if !ok {
			return nil, advplrt.NewError("argument #0 error, expected N->U,  function GETERRORSTRING")
		}
		n := int(x.Val)
		if s, ok := l6MailErrTexts[n]; ok {
			return advplrt.NewString(s), nil
		}
		return advplrt.NewString(fmt.Sprintf("Error code (%d) is unexpected.", n)), nil
	}
	return nil, fmt.Errorf("método %s não existe em TMailManager", method)
}

// l6SendMessage envia o TMailMessage pela sessão do gerente: 0 ok; 12 sem
// conexão (medido); 1 falha na entrega.
func l6SendMessage(obj *advplrt.ObjectValue, st *mailState, m *l6MailMgr) int {
	if m.cl == nil {
		return 12
	}
	p := func(k string) string { return advplrt.ToString(obj.Props[k]) }
	msg := l6Msg{from: p("CFROM"), to: l6Addrs(advplrt.NewString(p("CTO"))),
		cc: l6Addrs(advplrt.NewString(p("CCC"))), bcc: l6Addrs(advplrt.NewString(p("CBCC"))),
		subject: p("CSUBJECT"), body: p("CBODY"), files: st.files,
		text: strings.EqualFold(p("MSGBODYTYPE"), "text/plain")}
	if l6Deliver(m.cl, msg) != nil {
		return 1
	}
	return 0
}

// l6AttachFile: 0 se o arquivo existe e foi anexado; -1 caso contrário.
func l6AttachFile(st *mailState, path string) int {
	if _, err := os.Stat(normPath(path)); err != nil {
		return -1
	}
	st.files = append(st.files, path)
	return 0
}
