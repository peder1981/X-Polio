package vm

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 6b, grupo web: workflow (WF*), portal APWEB (ExecInPage, HTMLDefault...)
// e diversos (FWMarkTimer, GPProcRegua, EventInsert). Fontes de framework do
// RPO sem código à mão: o comportamento vem de sondas no Protheus (fora de
// requisição HTTP e fora de menu), nunca de suposição. O que não foi medido
// está dito no comentário da função.

// l6bTipo é a letra de tipo de ValType, usada nas mensagens de erro do AppServer.
func l6bTipo(x advplrt.Value) string {
	switch x.(type) {
	case *advplrt.StringValue:
		return "C"
	case *advplrt.NumberValue:
		return "N"
	case *advplrt.BoolValue:
		return "L"
	case *advplrt.DateValue:
		return "D"
	case *advplrt.ArrayValue:
		return "A"
	case *advplrt.CodeBlockValue:
		return "B"
	case *advplrt.ObjectValue:
		return "O"
	}
	return "U"
}

func l6bIsNil(x advplrt.Value) bool { _, ok := x.(*advplrt.NilValue); return ok || x == nil }

// l6bVazio é o Empty() do Protheus para os tipos que a sonda cobriu.
func l6bVazio(x advplrt.Value) bool {
	switch t := x.(type) {
	case nil:
		return true
	case *advplrt.NilValue:
		return true
	case *advplrt.StringValue:
		return strings.TrimSpace(t.Val) == ""
	case *advplrt.NumberValue:
		return t.Val == 0
	case *advplrt.BoolValue:
		return !t.Val
	case *advplrt.DateValue:
		return t.Val.IsZero()
	case *advplrt.ArrayValue:
		return len(t.Elements) == 0
	}
	return false
}

// l6bTipoArg é o erro "argument #n error, expected C->X, function f" (duas
// espaços antes de "function", como o AppServer escreve).
func l6bTipoArg(n int, esperado string, x advplrt.Value, fn string) error {
	return advplrt.NewError(fmt.Sprintf("argument #%d error, expected %s->%s,  function %s", n, esperado, l6bTipo(x), fn))
}

func l6bNaoArray(x advplrt.Value) error {
	return advplrt.NewError("variable is not array - Type [" + l6bTipo(x) + "]")
}

// ---------------------------------------------------------------- workflow

// wfIDSeq guarda o contador de processos do workflow. O Protheus mantém uma
// sequência persistente (medido: duas execuções do AppServer seguiram 1,2 e
// depois 3,4; impressa em 8 dígitos hexadecimais minúsculos). Aqui o contador
// vive num arquivo (XPOLIO_WF_SEQ, ou o cache do usuário), com o mesmo efeito
// em qualquer SO; sem permissão de escrita cai para a memória do processo.
var l6bWFSeq struct {
	sync.Mutex
	mem map[string]uint64 // por arquivo: sustenta a sequência se a gravação falhar
}

func l6bWFSeqFile() string {
	if f := strings.TrimSpace(os.Getenv("XPOLIO_WF_SEQ")); f != "" {
		return f
	}
	d, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "x-polio", "wfseq")
}

func l6bWFNextProc() uint64 {
	l6bWFSeq.Lock()
	defer l6bWFSeq.Unlock()
	f := l6bWFSeqFile()
	if l6bWFSeq.mem == nil {
		l6bWFSeq.mem = map[string]uint64{}
	}
	cur := l6bWFSeq.mem[f]
	if f != "" {
		if b, err := os.ReadFile(f); err == nil {
			if n, err := strconv.ParseUint(strings.TrimSpace(string(b)), 16, 64); err == nil && n > cur {
				cur = n
			}
		}
	}
	cur++
	l6bWFSeq.mem[f] = cur
	if f != "" {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err == nil {
			tmp := f + ".tmp"
			if os.WriteFile(tmp, []byte(strconv.FormatUint(cur, 16)), 0o644) == nil {
				_ = os.Rename(tmp, f)
			}
		}
	}
	return cur
}

// l6bWFToken é o sufixo do ID devolvido por Start: ano em 3 dígitos
// hexadecimais, mês em 1, o par fixo "10" e os segundos do dia em
// hexadecimal (medido: 41783 s = "a337"). O par "10" não é o dia: o
// Protheus devolveu "7eac10" nos dias 22 e 23/12/2026 (dia 23 daria "17").
// ponytail: só dezembro de 2026 foi medido; se o par variar com outra coisa
// (mês, ano), só uma nova medição em outra data mostra.
func l6bWFToken(t time.Time) string {
	sec := t.Hour()*3600 + t.Minute()*60 + t.Second()
	return fmt.Sprintf("%03x%x10%04x", t.Year(), int(t.Month()), sec)
}

// l6bWFProc é o TWFProcess com o ID no formato do Protheus: o processo ganha
// o número na criação (New), cada NewTask soma 1 ao número da tarefa e Start
// devolve processo(8) + tarefa(2) + sufixo. Medido: NewTask devolve .F. mesmo
// com o modelo carregado; modelo inexistente não dá erro, e o Start seguinte
// falha com "variable is not array - Type [U]".
type l6bWFProc struct {
	wfProc
	tasks int
}

func l6bNewWFProcess() *advplrt.ObjectValue {
	obj := l6NewWFProcess()
	obj.Native = &l6bWFProc{}
	obj.Props["CHTMLFILE"] = advplrt.NewString("")
	return obj
}

func (p *l6bWFProc) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	prop := func(k string) string { return advplrt.ToString(obj.Props[k]) }
	switch method {
	case "NEW":
		if _, err := p.wfProc.NativeCallMethod(v, obj, method, args); err != nil {
			return advplrt.Nil, err
		}
		obj.SetProp("FPROCESSID", advplrt.NewString(fmt.Sprintf("%08x", l6bWFNextProc())))
		obj.SetProp("FTASKID", advplrt.NewString("00"))
		return obj, nil
	case "NEWTASK":
		p.tasks++
		obj.SetProp("FTASKID", advplrt.NewString(fmt.Sprintf("%02x", p.tasks)))
		file := getArgString(args, 1, "")
		obj.SetProp("CHTMLFILE", advplrt.NewString(file))
		obj.SetProp("OHTML", advplrt.Nil)
		h := newWFHtmlObject()
		if file != "" && !h.Native.(*wfHtml).load(file) {
			return advplrt.False, nil
		}
		obj.SetProp("OHTML", h)
		return advplrt.False, nil
	case "START":
		h, _ := obj.Props["OHTML"].(*advplrt.ObjectValue)
		if h == nil {
			return advplrt.Nil, advplrt.NewError("variable is not array - Type [U]")
		}
		html := h.Native.(*wfHtml).render(v)
		id := prop("FPROCESSID") + prop("FTASKID") + l6bWFToken(time.Now())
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
	return p.wfProc.NativeCallMethod(v, obj, method, args)
}

// l6bWFTokenChar: WFTokenChar(cTexto [, cSep]) parte o texto em pedaços.
// Medido: separador padrão ";"; o pedaço vazio do meio e do começo fica, o do
// fim não; o separador é procurado inteiro, mas a busca seguinte recomeça um
// caractere depois do início dele ("a::b::c" com "::" dá {a, :b, :c}); o
// terceiro argumento não faz nada; texto vazio ou Nil dá vetor vazio.
func l6bWFTokenChar(args []advplrt.Value) (advplrt.Value, error) {
	sep := ";"
	if len(args) > 1 && !l6bIsNil(args[1]) {
		s, ok := args[1].(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, l6bTipoArg(0, "C", args[1], "at")
		}
		sep = s.Val
	}
	var txt string
	switch t := getArg(args, 0).(type) {
	case *advplrt.NilValue:
		return advplrt.NewArray(nil), nil
	case *advplrt.StringValue:
		txt = t.Val
	default:
		return advplrt.Nil, l6bTipoArg(1, "C", t, "at")
	}
	var out []advplrt.Value
	for txt != "" {
		i := -1
		if sep != "" {
			i = strings.Index(txt, sep)
		}
		if i < 0 {
			out = append(out, advplrt.NewString(txt))
			break
		}
		out = append(out, advplrt.NewString(txt[:i]))
		txt = txt[i+1:]
		if strings.TrimSpace(txt) == "" {
			break
		}
	}
	return advplrt.NewArray(out), nil
}

func (v *VM) registerLeva6bWFNativos(n map[string]nativeFn) {
	// WFSendMail(aEmpFil): despacha a fila de e-mails do workflow. O X-Polio
	// envia na hora, em TWFProcess:Start, e não tem fila: medido devolver NIL.
	n["WFSENDMAIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		switch getArg(args, 0).(type) {
		case *advplrt.StringValue:
			return advplrt.Nil, l6bTipoArg(0, "A", getArg(args, 0), "aadd")
		case *advplrt.NumberValue:
			return advplrt.Nil, advplrt.NewError("argument error in function Len()")
		}
		return advplrt.Nil, nil
	}

	// WFPrepEnv(cEmpresa [, cFilial]): prepara o ambiente do workflow. Medido:
	// sem empresa devolve .F.; com empresa devolve .T. e deixa cEmpAnt/cFilAnt
	// nos valores dados. O Protheus recusa empresa inexistente no SM0 (e trava
	// com empresa "XX"); o X-Polio não valida empresa.
	n["WFPREPENV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		emp, ok := getArg(args, 0).(*advplrt.StringValue)
		if !ok || strings.TrimSpace(emp.Val) == "" {
			return advplrt.False, nil
		}
		v.dynEnv["CEMPANT"] = advplrt.NewString(emp.Val)
		if fil, ok := getArg(args, 1).(*advplrt.StringValue); ok && strings.TrimSpace(fil.Val) != "" {
			v.dynEnv["CFILANT"] = advplrt.NewString(fil.Val)
		}
		return advplrt.True, nil
	}

	// WFSalvaID(cAlias, cCampo, xValor): grava xValor em cCampo do registro
	// corrente de cAlias, travando e liberando o registro. Medido só o erro
	// (sem argumento: "type mismatch on +"; alias inexistente: " Alias does not
	// exist: A "); a gravação é o contrato do nome e de como o código dos
	// clientes a chama, sem sonda de escrita.
	n["WFSALVAID"] = func(args []advplrt.Value) (advplrt.Value, error) {
		alias, ok := getArg(args, 0).(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, advplrt.NewError("type mismatch on + ")
		}
		a := strings.ToUpper(strings.TrimSpace(alias.Val))
		campo := strings.ToUpper(strings.TrimSpace(getArgString(args, 1, "")))
		entrou := false
		err := v.withArea(a, func() error {
			entrou = true
			if _, err := v.callNat("RECLOCK", advplrt.NewString(a), advplrt.False); err != nil {
				return err
			}
			if campo != "" && v.dbEngine != nil {
				if err := v.dbEngine.FieldPut(campo, getArg(args, 2)); err != nil {
					_, _ = v.callNat("MSUNLOCK")
					return err
				}
			}
			_, err := v.callNat("MSUNLOCK")
			return err
		})
		if !entrou {
			return advplrt.Nil, advplrt.NewError(" Alias does not exist: " + alias.Val + " ")
		}
		if err != nil {
			return advplrt.Nil, catchable(err)
		}
		return advplrt.True, nil
	}

	// WFForceDir(cPasta): cria a pasta e as de cima. Medido: .T. também quando
	// já existe e quando o caminho termina em "arquivo.txt" (vira pasta); Nil
	// devolve .F.; número ou vetor dá erro de STRTRAN. Texto vazio trava o
	// Protheus (laço sem fim); aqui devolve .F..
	n["WFFORCEDIR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		switch t := getArg(args, 0).(type) {
		case *advplrt.NilValue:
			return advplrt.False, nil
		case *advplrt.StringValue:
			p := normPath(strings.TrimSpace(t.Val))
			if p == "" {
				return advplrt.False, nil
			}
			return advplrt.NewBool(os.MkdirAll(p, 0o755) == nil), nil
		default:
			return advplrt.Nil, l6bTipoArg(0, "C", t, "strtran")
		}
	}

	n["WFTOKENCHAR"] = func(args []advplrt.Value) (advplrt.Value, error) { return l6bWFTokenChar(args) }

	// WFReturn(aParam [, lX [, lY]]): trata a devolução de um e-mail de
	// workflow. Medido só o caminho sem resposta pendente: devolve "" (vazio)
	// para vetor cujo primeiro item é texto; os erros seguem a ordem do fonte
	// (3o argumento, depois o vetor, depois o 2o).
	n["WFRETURN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x := getArg(args, 2); !l6bIsNil(x) {
			if _, ok := x.(*advplrt.BoolValue); !ok {
				return advplrt.Nil, advplrt.NewError("type mismatch on .NOT. ")
			}
		}
		a, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, l6bNaoArray(getArg(args, 0))
		}
		if len(a.Elements) == 0 {
			return advplrt.Nil, advplrt.NewError("array out of bounds [1] of [0] ")
		}
		if x := getArg(args, 1); !l6bIsNil(x) {
			b, ok := x.(*advplrt.BoolValue)
			if !ok {
				return advplrt.Nil, advplrt.NewError("type mismatch on .OR. ")
			}
			if b.Val && len(a.Elements) < 2 {
				return advplrt.Nil, advplrt.NewError(fmt.Sprintf("array out of bounds [2] of [%d] ", len(a.Elements)))
			}
		}
		if _, ok := a.Elements[0].(*advplrt.StringValue); !ok {
			return advplrt.Nil, advplrt.NewError("type mismatch on + ")
		}
		return advplrt.NewString(""), nil
	}

	// WFMessenger: mensageiro do workflow. Medido: .F. (sem mensageiro ativo).
	n["WFMESSENGER"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	// WFKillProcess(cID): cancela o processo. Medido: .T. para qualquer ID
	// (inclusive inexistente); o X-Polio não guarda processos pendentes.
	n["WFKILLPROCESS"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	// FWWFFluig(): .T. se o workflow usa o Fluig. Medido: .F. sem integração
	// configurada.
	n["FWWFFLUIG"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
}

// ---------------------------------------------------------------- APWEB

const l6bHTMLDefaultCab = "<?xml version=\"1.0\" encoding=\"iso-8859-1\"?>\r\n" +
	"<!doctype html public \"-//W3C//DTD XHTML 1.0 Transitional//EN\" \"http://www.w3.org/TR/xhtml1/DTD/xhtml1-transitional.dtd\">\r\n" +
	"<html xmlns=\"http://www.w3.org/1999/xhtml\">\r\n<head>\r\n<title>Protheus - RH Online</title>\r\n" +
	"<meta http-equiv=\"Content-Type\" content=\"text/html; charset=iso-8859-1\">\r\n" +
	"<link rel=\"stylesheet\" href=\"css/rhonline.css\" type=\"text/css\">\r\n" +
	"<meta http-equiv=\"Expires\" content=\"Tue, 15 Dec 1970 00:00:00 GMT\">\r\n" +
	"<script>\r\nhistory.forward();\r\n</script>\r\n</head>\r\n" +
	"<body style=\"background-color: transparent;\">\r\n" +
	"<table width=\"515\" border=\"0\" cellspacing=\"0\" cellpadding=\"0\" align=\"center\">\r\n<tr>\r\n<td class=\"titulo\">\r\n" +
	"<p><img src=\"imagens-rh/icone_titulo.gif\" width=\"7\" height=\"9\"> <span class=\"titulo_opcao\">"

const l6bHTMLDefaultMeio = "</span><br>\r\n<br>\r\n</p>\r\n</td>\r\n</tr>\r\n<tr>\r\n<td>\r\n" +
	"<img src=\"imagens-rh/tabela_conteudo.gif\" width=\"515\" height=\"12\">\r\n</td>\r\n</tr>\r\n<tr>\r\n<td>\r\n" +
	"<table width=\"515\" border=\"0\" cellspacing=\"0\" cellpadding=\"0\">\r\n<tr>\r\n" +
	"<td background=\"imagens-rh/tabela_conteudo_1.gif\" width=\"10\">&nbsp;</td>\r\n" +
	"<td class=\"alerta\" width=\"498\" align=\"center\">\r\n<p>&nbsp;</p>\r\n<p>"

const l6bHTMLDefaultMsgFim = "!</p>\r\n<p>&nbsp;</p>\r\n</td>\r\n" +
	"<td background=\"imagens-rh/tabela_conteudo_2.gif\" width=\"7\">&nbsp;</td>\r\n</tr>\r\n</table>\r\n</td>\r\n</tr>\r\n<tr>\r\n" +
	"<td><img src=\"imagens-rh/tabela_conteudo_3.gif\" width=\"515\" height=\"14\"></td>\r\n</tr>\r\n<tr>\r\n<td>\r\n"

const l6bHTMLDefaultRod = "\r\n</td>\r\n</tr>\r\n</table>\r\n<br>\r\n</body>\r\n</html>\r\n"

const (
	l6bLinkOK     = "<p align=\"right\"><a href=\"W_TCFW006.APW\" target=\"divPrincipal\"><img src=\"imagens-rh/confirmar.gif\" border=\"0\"></a></p>"
	l6bLinkVoltar = "<p align=\"right\"><a href=\"W_TCFWRETURN.APW\" ><img src=\"imagens-rh/confirmar.gif\" border=\"0\"></a></p>"
)

const l6bTypecast = "invalid typecast in file ../../../advpl/instrvar.inl at line 970 "

// l6bHTMLDefault: HTMLDefault(cTitulo, cMensagem, cHtml, lVoltar). Texto
// vazio ou Nil nos dois primeiros; cHtml (padrão: botão de confirmar) troca o
// bloco final, e lVoltar (lógico ou número; texto dá erro de tipo) troca o
// botão por um que volta e ignora cHtml.
func l6bHTMLDefault(args []advplrt.Value) (advplrt.Value, error) {
	txt := func(i int) (string, error) {
		switch t := getArg(args, i).(type) {
		case *advplrt.NilValue:
			return "", nil
		case *advplrt.StringValue:
			return t.Val, nil
		}
		return "", advplrt.NewError("type mismatch on + ")
	}
	titulo, err := txt(0)
	if err != nil {
		return advplrt.Nil, err
	}
	msg, err := txt(1)
	if err != nil {
		return advplrt.Nil, err
	}
	voltar := false
	switch t := getArg(args, 3).(type) {
	case *advplrt.NilValue:
	case *advplrt.BoolValue:
		voltar = t.Val
	case *advplrt.NumberValue:
		voltar = t.Val != 0
	default:
		return advplrt.Nil, advplrt.NewError(l6bTypecast)
	}
	if _, ok := getArg(args, 4).(*advplrt.StringValue); ok {
		return advplrt.Nil, advplrt.NewError(l6bTypecast)
	}
	bloco := l6bLinkOK
	switch {
	case voltar:
		bloco = l6bLinkVoltar
	case !l6bIsNil(getArg(args, 2)):
		h, ok := getArg(args, 2).(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, advplrt.NewError("type mismatch on + ")
		}
		bloco = h.Val
	}
	return advplrt.NewString(l6bHTMLDefaultCab + titulo + l6bHTMLDefaultMeio + msg + l6bHTMLDefaultMsgFim + bloco + l6bHTMLDefaultRod), nil
}

const l6bRedirCab = "<HTML><HEAD><META HTTP-EQUIV=\"Content-Type\" content=\"text/html\"<META HTTP-EQUIV=\"pragma\" content=\"no-cache\"><META HTTP-EQUIV=\"Expires\" content=\"-1\">"

// l6bRedirPage: RedirPage(cURL [, cAlvo [, nSegundos]]). Sem alvo, um META de
// refresh; com alvo, um script que troca a location do alvo, na hora ou
// depois de nSegundos (> 0). Os erros são os do AppServer: URL ou alvo que
// não é texto dá "type mismatch on +", e o 3o argumento que não é número dá
// "type mismatch on compare".
func l6bRedirPage(args []advplrt.Value) (advplrt.Value, error) {
	url, ok := getArg(args, 0).(*advplrt.StringValue)
	if !ok {
		return advplrt.Nil, advplrt.NewError("type mismatch on + ")
	}
	var alvo string
	switch t := getArg(args, 1).(type) {
	case *advplrt.NilValue:
	case *advplrt.StringValue:
		alvo = t.Val
	default:
		return advplrt.Nil, advplrt.NewError("type mismatch on + ")
	}
	if alvo == "" {
		return advplrt.NewString(l6bRedirCab + "<META HTTP-EQUIV=\"Refresh\" content=\"0; url=" + url.Val + "\"></HEAD></HEAD></HTML>"), nil
	}
	seg := 0.0
	switch t := getArg(args, 2).(type) {
	case *advplrt.NilValue:
	case *advplrt.NumberValue:
		seg = t.Val
	default:
		return advplrt.Nil, advplrt.NewError("type mismatch on compare ")
	}
	if seg <= 0 {
		return advplrt.NewString(l6bRedirCab + "<script>" + alvo + ".window.location=\"" + url.Val + "\"</script></HEAD></HEAD></HTML>"), nil
	}
	ms := fmt.Sprintf("%8.0f", math.Round(seg*1000))
	if len(ms) > 8 {
		ms = "********"
	}
	return advplrt.NewString(l6bRedirCab + "<script>\r\nsetTimeout(\"autoredir()\"," + ms + ");\r\nfunction autoredir() { " +
		alvo + ".window.location=\"" + url.Val + "\"; }\r\n</script>\r\n</HEAD></HEAD></HTML>"), nil
}

func (v *VM) registerLeva6bWebNativos(n map[string]nativeFn) {
	// ExecInPage(cPagina): executa a página APH H_<cPagina> e devolve o HTML.
	// Fora de uma requisição o Protheus acha a página (maiúsculas, sem
	// espaços nas pontas) e falha na consulta de THREADSTATUS ("type mismatch
	// on +"); página que não existe dá o erro APWEXERR_0007.
	n["EXECINPAGE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := getArg(args, 0).(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, l6bTipoArg(0, "C", getArg(args, 0), "upper")
		}
		if nome := strings.ToUpper(strings.TrimSpace(s.Val)); nome != "" {
			if _, ok := v.bc.ResolveFunc("H_" + nome); ok {
				return advplrt.Nil, advplrt.NewError("type mismatch on + ")
			}
		}
		return advplrt.Nil, advplrt.NewError("[APWEXERR_0007] APH page [" + s.Val + "] not found in .RPO")
	}

	n["REDIRPAGE"] = func(args []advplrt.Value) (advplrt.Value, error) { return l6bRedirPage(args) }
	n["HTMLDEFAULT"] = func(args []advplrt.Value) (advplrt.Value, error) { return l6bHTMLDefault(args) }

	// TCFRetDirImg(): pasta das imagens do portal RH. Medido: "imagens-rh",
	// com qualquer argumento.
	n["TCFRETDIRIMG"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewString("imagens-rh"), nil
	}

	// RetLogoEmp(): caminho do logotipo do portal. Medido: "imagens-rh/LGRO.JPG"
	// para qualquer empresa/filial (a pasta vem de TCFRetDirImg); qualquer
	// argumento dá erro de typecast.
	n["RETLOGOEMP"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if !l6bIsNil(getArg(args, 0)) {
			return advplrt.Nil, advplrt.NewError(l6bTypecast)
		}
		return advplrt.NewString("imagens-rh/LGRO.JPG"), nil
	}

	// HTMLProcID(nID): metas HTML que gravam o cookie ap5ProcId. Nil vale 0; o
	// número é arredondado; não número dá erro de STR.
	n["HTMLPROCID"] = func(args []advplrt.Value) (advplrt.Value, error) {
		id := 0.0
		switch t := getArg(args, 0).(type) {
		case *advplrt.NilValue:
		case *advplrt.NumberValue:
			id = t.Val
		default:
			return advplrt.Nil, l6bTipoArg(0, "N", t, "str")
		}
		return advplrt.NewString(fmt.Sprintf("<meta HTTP-EQUIV=\"Set-cookie\" Content=\"ap5ProcId=%d\">\r\n<meta HTTP-EQUIV=\"Expires\" Content=\"-1\">", int64(math.Round(id)))), nil
	}

	// PWSHTMLAlert: monta o aviso do portal; só funciona dentro de uma página
	// APWEBEX. Fora dela o Protheus dá este erro, qualquer que seja o argumento.
	n["PWSHTMLALERT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, advplrt.NewError("[APWEXERR_0005] Function PWSHTMLALERT requires APWEBEX Routines.")
	}

	// W_PWSF130Cpy: página do portal; usa a sessão HTTP, que não existe fora de
	// uma requisição.
	n["W_PWSF130CPY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, advplrt.NewError("invalid use of httpSession in file ../../../advpl/globallst.cpp at line 357 ")
	}

	// GridHeader(aCab, aCampos [, aExtra]): monta o cabeçalho de grade do
	// portal. Medido só o que não precisa de requisição: com a lista de campos
	// vazia devolve NIL; com campos o MntWebCols exige o objeto da página.
	n["GRIDHEADER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		switch t := getArg(args, 1).(type) {
		case *advplrt.StringValue:
			return advplrt.Nil, l6bNaoArray(t)
		case *advplrt.ArrayValue:
			if len(t.Elements) > 0 {
				return advplrt.Nil, advplrt.NewError("variable is not an object ")
			}
		default:
			return advplrt.Nil, advplrt.NewError("argument error in function Len()")
		}
		if len(args) > 2 {
			if _, ok := args[2].(*advplrt.ArrayValue); !ok {
				return advplrt.Nil, l6bNaoArray(args[2])
			}
			if _, ok := args[0].(*advplrt.ArrayValue); !ok {
				return advplrt.Nil, l6bTipoArg(0, "A", args[0], "aadd")
			}
		}
		return advplrt.Nil, nil
	}

	// GridLinesEx(aDados, ...): linhas da grade do portal. Medido só o acesso
	// ao 5o e ao 8o item do primeiro argumento, que falha com vetor curto; com
	// 8 itens o resto depende da requisição e não foi medido.
	n["GRIDLINESEX"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, l6bNaoArray(getArg(args, 0))
		}
		for _, pos := range []int{5, 8} {
			if len(a.Elements) < pos {
				return advplrt.Nil, advplrt.NewError(fmt.Sprintf("array out of bounds [%d] of [%d] ", pos, len(a.Elements)))
			}
		}
		return advplrt.Nil, advplrt.NewError("GridLinesEx: depende da requisição APWEB (sem medida fora dela)")
	}

	// UserFields / PutUserFields: campos de usuário nas páginas do portal;
	// medido .T. fora de requisição para qualquer argumento. PutUserFields com
	// 2o argumento que não é vetor falha no ASCAN.
	n["USERFIELDS"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	n["PUTUSERFIELDS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x := getArg(args, 1); !l6bIsNil(x) {
			if _, ok := x.(*advplrt.ArrayValue); !ok {
				return advplrt.Nil, advplrt.NewError("type mismatch on ascan")
			}
		}
		return advplrt.True, nil
	}

	// WSAutoOpc(aAuto [, xOpc]): copia o vetor {{campo, valor [, ...]}} sem as
	// linhas de valor Nil. xOpc só pode ser Nil, lógico ou número (outro tipo
	// dá "type mismatch on .NOT.").
	n["WSAUTOOPC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			if s, isStr := getArg(args, 0).(*advplrt.StringValue); isStr {
				return advplrt.Nil, l6bNaoArray(s)
			}
			return advplrt.Nil, advplrt.NewError("argument error in function Len()")
		}
		out := make([]advplrt.Value, 0, len(a.Elements))
		for _, el := range a.Elements {
			switch getArg(args, 1).(type) {
			case *advplrt.NilValue, *advplrt.BoolValue, *advplrt.NumberValue:
			default:
				return advplrt.Nil, advplrt.NewError("type mismatch on .NOT. ")
			}
			row, ok := el.(*advplrt.ArrayValue)
			if !ok {
				return advplrt.Nil, l6bNaoArray(el)
			}
			if len(row.Elements) < 2 {
				return advplrt.Nil, advplrt.NewError(fmt.Sprintf("array out of bounds ( 2 of %d ) ", len(row.Elements)))
			}
			if l6bIsNil(row.Elements[1]) {
				continue
			}
			out = append(out, row)
		}
		return advplrt.NewArray(out), nil
	}

	// WSProcH(aCampos, cAlias): cabeçalho de processo do portal. Medido: devolve
	// "" para qualquer vetor de linhas válidas; linha que não é vetor, ou vazia,
	// e cAlias que não é texto dão os erros do AppServer.
	n["WSPROCH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, advplrt.NewError("type mismatch on ascan")
		}
		for _, el := range a.Elements {
			row, ok := el.(*advplrt.ArrayValue)
			if !ok {
				return advplrt.Nil, l6bNaoArray(el)
			}
			if len(row.Elements) == 0 {
				return advplrt.Nil, advplrt.NewError("array out of bounds [1] of [0] ")
			}
		}
		if _, ok := getArg(args, 1).(*advplrt.StringValue); !ok {
			return advplrt.Nil, l6bTipoArg(1, "C", getArg(args, 1), "at")
		}
		return advplrt.NewString(""), nil
	}

	// WSChangeModule(cModulo) e WSChgURL(cURL, ...): trocam o módulo/URL da
	// sessão do portal; medido .T. fora de requisição. O módulo precisa ser
	// texto ou Nil ("type mismatch on compare"); em WSChgURL o 3o argumento
	// não pode ser vetor.
	n["WSCHANGEMODULE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		switch getArg(args, 0).(type) {
		case *advplrt.NilValue, *advplrt.StringValue:
			return advplrt.True, nil
		}
		return advplrt.Nil, advplrt.NewError("type mismatch on compare ")
	}
	n["WSCHGURL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := getArg(args, 2).(*advplrt.ArrayValue); ok {
			return advplrt.Nil, advplrt.NewError("type mismatch on compare ")
		}
		return advplrt.True, nil
	}

	// WSQueryAdd(cWhere, cAcrescimo): junta condições com " AND ". Acréscimo
	// Nil ou vazio devolve cWhere como veio; cWhere que não é texto volta
	// sem mudança quando não há acréscimo, e dá erro quando há.
	n["WSQUERYADD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ad := getArg(args, 1)
		if l6bIsNil(ad) {
			return getArg(args, 0), nil
		}
		if _, ok := ad.(*advplrt.StringValue); !ok {
			return advplrt.Nil, advplrt.NewError("type mismatch on $ ")
		}
		w, ok := getArg(args, 0).(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, advplrt.NewError("type mismatch on += ")
		}
		if ad.(*advplrt.StringValue).Val == "" {
			return w, nil
		}
		return advplrt.NewString(w.Val + " AND " + ad.(*advplrt.StringValue).Val), nil
	}

	// WSCTimeOut(xNovo): lê e grava o tempo limite da sessão (guardado por
	// sessão, inicia em 120). Valor novo vazio (Nil, "", 0, .F., {}, data em
	// branco) só devolve o guardado.
	atual := advplrt.Value(advplrt.NewNumber(120))
	n["WSCTIMEOUT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if x := getArg(args, 0); !l6bVazio(x) {
			atual = x
		}
		return atual, nil
	}
}

// ---------------------------------------------------------------- diversos

// l6bTimer é o FWMarkTimer: cronômetro em segundos. Medido: StartTimer marca
// Seconds() e a data; ElapseTime devolve a diferença arredondada em 3 casas e
// 0 sem StartTimer; o argumento lógico de ElapseTime não reinicia nada
// (ElapseTime(.T.) seguido de ElapseTime() continua contando do início);
// ResetTimer e Destroy zeram; argumento de texto dá erro de typecast.
type l6bTimer struct{}

func l6bSeconds(t time.Time) float64 {
	return float64(t.Hour()*3600+t.Minute()*60+t.Second()) + float64(t.Nanosecond())/1e9
}

func l6bNewTimer() *advplrt.ObjectValue {
	obj := advplrt.NewObject("FWMARKTIMER", nil)
	obj.Native = &l6bTimer{}
	obj.Props["DDATE"] = advplrt.NewDate(time.Time{})
	obj.Props["NTIMER"] = advplrt.NewNumber(0)
	obj.Props["BVALIDATRIB"] = advplrt.Nil
	return obj
}

func (*l6bTimer) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	zera := func() {
		obj.SetProp("NTIMER", advplrt.NewNumber(0))
		obj.SetProp("DDATE", advplrt.NewDate(time.Time{}))
	}
	switch method {
	case "NEW":
		return obj, nil
	case "STARTTIMER":
		now := time.Now()
		obj.SetProp("NTIMER", advplrt.NewNumber(l6bSeconds(now)))
		obj.SetProp("DDATE", advplrt.NewDate(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)))
		return advplrt.Nil, nil
	case "RESETTIMER", "DESTROY":
		zera()
		return advplrt.Nil, nil
	case "ELAPSETIME":
		if _, ok := getArg(args, 0).(*advplrt.StringValue); ok {
			return advplrt.Nil, advplrt.NewError(l6bTypecast)
		}
		ini, _ := obj.Props["NTIMER"].(*advplrt.NumberValue)
		dia, _ := obj.Props["DDATE"].(*advplrt.DateValue)
		if ini == nil || ini.Val == 0 || dia == nil {
			return advplrt.NewNumber(0), nil
		}
		now := time.Now()
		hoje := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
		dias := math.Round(hoje.Sub(dia.Val).Hours() / 24)
		dif := dias*86400 + l6bSeconds(now) - ini.Val
		return advplrt.NewNumber(math.Round(dif*1000) / 1000), nil
	}
	return advplrt.Nil, fmt.Errorf("FWMarkTimer: método desconhecido %q", method)
}

// l6bEvento é um registro do Event Viewer.
type l6bEvento struct {
	Canal, Categoria, ID, Cargo, Titulo, Mensagem string
	Nivel                                         float64
	Publico                                       bool
}

var l6bEventos struct {
	sync.Mutex
	lista []l6bEvento
}

const l6bEventosMax = 1000

func init() {
	registerNativeBase("TWFPROCESS", l6bNewWFProcess)
	registerNativeBase("FWMARKTIMER", l6bNewTimer)
}

func (v *VM) registerLeva6bDiversos(n map[string]nativeFn) {
	n["FWMARKTIMER"] = func(args []advplrt.Value) (advplrt.Value, error) { return l6bNewTimer(), nil }

	// EventInsert(cCanal, cCategoria, cID, nNivel, cCargo, cTitulo, cMensagem,
	// lPublico): grava no Event Viewer. O Protheus exige o objeto oApp do menu
	// (fora dele: "variable does not exist OAPP") e devolveu "" nas sondas com
	// argumentos válidos; o X-Polio não tem Event Viewer: guarda os últimos
	// eventos na memória do processo e devolve "". Erros medidos: canal ou
	// categoria que não é texto dá "type mismatch on compare"; faltando os
	// textos, "type mismatch on +".
	n["EVENTINSERT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		for _, i := range []int{0, 1} {
			if x := getArg(args, i); !l6bIsNil(x) {
				if _, ok := x.(*advplrt.StringValue); !ok {
					return advplrt.Nil, advplrt.NewError("type mismatch on compare ")
				}
			}
		}
		for _, i := range []int{0, 1, 2, 5, 6} {
			if _, ok := getArg(args, i).(*advplrt.StringValue); !ok {
				return advplrt.Nil, advplrt.NewError("type mismatch on + ")
			}
		}
		nivel, _ := getArg(args, 3).(*advplrt.NumberValue)
		ev := l6bEvento{Canal: getArgString(args, 0, ""), Categoria: getArgString(args, 1, ""), ID: getArgString(args, 2, ""),
			Cargo: getArgString(args, 4, ""), Titulo: getArgString(args, 5, ""), Mensagem: getArgString(args, 6, ""),
			Publico: advplrt.ToBool(getArg(args, 7))}
		if nivel != nil {
			ev.Nivel = nivel.Val
		}
		l6bEventos.Lock()
		if len(l6bEventos.lista) >= l6bEventosMax {
			l6bEventos.lista = l6bEventos.lista[1:]
		}
		l6bEventos.lista = append(l6bEventos.lista, ev)
		l6bEventos.Unlock()
		return advplrt.NewString(""), nil
	}

	// GPProcRegua(nTotal) / GPIncProc(cTexto): régua do processamento do GPE.
	// A régua só existe na tela do GPE (o Protheus falha com "variable is not
	// an object" fora dela); no X-Polio, sem essa tela, são no-ops, como
	// IncProc e SetRegua.
	nada := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	n["GPPROCREGUA"] = nada
	n["GPINCPROC"] = nada
}

func (v *VM) registerLeva6bWeb(n map[string]nativeFn) {
	n["TWFPROCESS"] = func(args []advplrt.Value) (advplrt.Value, error) { return l6bNewWFProcess(), nil }
	v.registerLeva6bWFNativos(n)
	v.registerLeva6bWebNativos(n)
	v.registerLeva6bDiversos(n)
}
