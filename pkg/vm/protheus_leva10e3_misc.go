package vm

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 10, frente E3: data/hora, arquivos, ambiente, impressão, workflow,
// HTTP/FTP/XML. Medido no AppServer 7.00.210324P (Docker P12, 23/12/2026),
// em job (sem SmartClient).

type l10e3MiscEstado struct {
	varNameLen int
	spf        string // GetSPFTxt: arquivo aberto
}

func (v *VM) l10e3Misc() *l10e3MiscEstado {
	e := v.l10e3E()
	if e.misc == nil {
		e.misc = &l10e3MiscEstado{varNameLen: 10}
	}
	return e.misc
}

// l10e3SomaDiaHor: soma horas decimais à hora "hh:mm" em base sexagesimal
// (1.5 = 1:30), com a mesma conta do Protheus: hh.mm + horas convertidas,
// minutos arredondados no fim (por isso 23:59 + 0.01 dá "23:60", medido).
func l10e3SomaDiaHor(d time.Time, h string, horas float64) (time.Time, string) {
	h = strings.TrimSpace(h)
	var hh, mm float64
	if p := strings.Split(h, ":"); len(p) >= 2 {
		hh, mm = valPrefixo(p[0]), valPrefixo(p[1])
	} else if len(h) >= 4 {
		hh, mm = valPrefixo(h[:2]), valPrefixo(h[2:4])
	} else {
		hh = valPrefixo(h)
	}
	ih := math.Trunc(horas)
	tot := hh + mm/100 + ih + (horas-ih)*0.6
	tot = math.Round(tot*1e6) / 1e6
	H := math.Floor(tot)
	M := (tot - H) * 100
	if M >= 60 {
		H++
		M -= 60
	}
	dias := math.Floor(H / 24)
	H -= dias * 24
	if !d.IsZero() {
		d = d.AddDate(0, 0, int(dias))
	}
	return d, fmt.Sprintf("%02d:%02d", int(H), int(math.Round(M)))
}

// l10e3XmlStr: XmlSaveFile; com lQuebra cada marca e texto vão numa linha.
func l10e3XmlStr(n *advplrt.ObjectValue, quebra bool) string {
	sep := ""
	if quebra {
		sep = "\r\n"
	}
	var b strings.Builder
	var esc func(*advplrt.ObjectValue)
	esc = func(n *advplrt.ObjectValue) {
		nome := advplrt.ToString(n.Props["REALNAME"])
		var attrs strings.Builder
		var kids []*advplrt.ObjectValue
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
				if c, ok := e.(*advplrt.ObjectValue); ok {
					if advplrt.ToString(c.Props["TYPE"]) == "ATT" {
						attrs.WriteString(" " + advplrt.ToString(c.Props["REALNAME"]) + `="` + l6xmlEscR.Replace(advplrt.ToString(c.Props["TEXT"])) + `"`)
					} else {
						kids = append(kids, c)
					}
				}
			}
		}
		b.WriteString("<" + nome + attrs.String() + ">" + sep)
		for _, c := range kids {
			esc(c)
		}
		if t := advplrt.ToString(n.Props["TEXT"]); t != "" {
			b.WriteString(l6xmlEscR.Replace(t) + sep)
		}
		b.WriteString("</" + nome + ">" + sep)
	}
	if n.ClassName == "XMLDOCUMENT" {
		for _, k := range n.Keys {
			if c, ok := n.Props[k].(*advplrt.ObjectValue); ok && advplrt.ToString(c.Props["TYPE"]) != "ATT" {
				esc(c)
			}
		}
	} else {
		esc(n)
	}
	return b.String()
}

func (v *VM) registerLeva10e3Misc(n map[string]nativeFn) {
	str := func(s string) (advplrt.Value, error) { return advplrt.NewString(s), nil }
	nada := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	falso := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	vazio := func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewArray([]advplrt.Value{}), nil }
	exigeC := func(args []advplrt.Value, i int, fn string) error {
		if _, ok := l10e3Str(args, i); !ok {
			return l10eArgErr(i, "C", l10eDeref(args, i), fn)
		}
		return nil
	}

	// --- data/hora ---
	n["SOMADIAHOR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		hs, ok := l10eDeref(args, 2).(*advplrt.NumberValue)
		if !ok {
			return advplrt.Nil, l10e3Mismatch("+=")
		}
		d, _ := l10eDeref(args, 0).(*advplrt.DateValue)
		var dt time.Time
		if d != nil {
			dt = d.Val
		}
		nd, nh := l10e3SomaDiaHor(dt, getArgString(args, 1, ""), hs.Val)
		v.gravaRefArg(0, advplrt.NewDate(nd))
		v.gravaRefArg(1, advplrt.NewString(nh))
		return advplrt.True, nil
	}
	n["HORA"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewNumber(1), nil }
	// DataInicio()/DataFinal(): 5 cópias de MV_DATADE/MV_DATAATE (medido;
	// os argumentos não mudam nada).
	datas := func(par string) (advplrt.Value, error) {
		x, ok, err := v.sx6Get(par)
		if err != nil {
			return advplrt.Nil, err
		}
		var d advplrt.Value = advplrt.NewDate(time.Time{})
		if ok {
			switch y := x.(type) {
			case *advplrt.DateValue:
				d = y
			default:
				s := strings.TrimSpace(advplrt.ToString(y))
				fn := "CTOD"
				if len(s) == 8 && !strings.Contains(s, "/") {
					fn = "STOD"
				}
				if d, err = v.callNat(fn, advplrt.NewString(s)); err != nil {
					return advplrt.Nil, err
				}
			}
		}
		return advplrt.NewArray([]advplrt.Value{d, d, d, d, d}), nil
	}
	n["DATAINICIO"] = func(args []advplrt.Value) (advplrt.Value, error) { return datas("MV_DATADE") }
	n["DATAFINAL"] = func(args []advplrt.Value) (advplrt.Value, error) { return datas("MV_DATAATE") }

	// --- arquivos ---
	n["CLOSESPFTXT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.l10e3Misc().spf = ""
		return advplrt.Nil, nil
	}
	// GetSPFTxt(cArq[, n]): .T. abrindo o arquivo; com n, .F. (medido).
	n["GETSPFTXT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := exigeC(args, 0, "fopen"); err != nil {
			return advplrt.Nil, err
		}
		arq := getArgString(args, 0, "")
		if ex, _ := v.callNat("FILE", advplrt.NewString(arq)); !advplrt.ToBool(ex) {
			return advplrt.Nil, l10eErr("Probs On GetSPFTxt In File "+arq, 56)
		}
		if !advplrt.IsNil(l10eDeref(args, 1)) {
			return advplrt.False, nil
		}
		v.l10e3Misc().spf = arq
		return advplrt.True, nil
	}
	// GetAllTxtFile(nHandle): o conteúdo restante num elemento; vazio ou
	// handle inválido {} (medido até 2003 bytes num só elemento).
	n["GETALLTXTFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		h, ok := l10eDeref(args, 0).(*advplrt.NumberValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "N", l10eDeref(args, 0), "fread")
		}
		f, ok := v.fileHandles[int(h.Val)]
		if !ok {
			return advplrt.NewArray([]advplrt.Value{}), nil
		}
		var b strings.Builder
		buf := make([]byte, 64*1024)
		for {
			k, err := f.Read(buf)
			b.Write(buf[:k])
			if err != nil || k == 0 {
				break
			}
		}
		if b.Len() == 0 {
			return advplrt.NewArray([]advplrt.Value{}), nil
		}
		return advplrt.NewArray([]advplrt.Value{advplrt.NewString(b.String())}), nil
	}
	// RDbLine(oBrw, aDados, aCampos, aPict): a linha oBrw:nAt; com aPict os
	// números passam por Transform (os textos ficam, medido).
	n["RDBLINE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if len(args) == 0 {
			return advplrt.Nil, l10e3ErrLen()
		}
		o, ok := l10eDeref(args, 0).(*advplrt.ObjectValue)
		if !ok {
			return advplrt.Nil, l10eErr("variable is not an object ", 57)
		}
		dados, _ := l10eDeref(args, 1).(*advplrt.ArrayValue)
		if dados == nil {
			return advplrt.Nil, l10e3ErrLen()
		}
		at := int(advplrt.ToFloat(o.Props["NAT"]))
		if at < 1 || at > len(dados.Elements) {
			return advplrt.Nil, l10eErr(fmt.Sprintf("array out of bounds ( %d of %d ) ", at, len(dados.Elements)), 2)
		}
		lin, _ := advplrt.Deref(dados.Elements[at-1]).(*advplrt.ArrayValue)
		if lin == nil {
			return advplrt.NewArray([]advplrt.Value{}), nil
		}
		pic, _ := l10eDeref(args, 3).(*advplrt.ArrayValue)
		out := make([]advplrt.Value, len(lin.Elements))
		for i, e := range lin.Elements {
			out[i] = e
			if _, isN := advplrt.Deref(e).(*advplrt.NumberValue); isN && pic != nil && i < len(pic.Elements) {
				r, err := v.callNat("TRANSFORM", e, pic.Elements[i])
				if err != nil {
					return advplrt.Nil, err
				}
				out[i] = r
			}
		}
		return advplrt.NewArray(out), nil
	}
	n["FILE2PRINTER"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := exigeC(args, 0, "file2Printer"); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.NewNumber(1), nil
	}

	// --- ambiente ---
	for _, nome := range []string{"ERRORSYS", "GETSYSCOLOR", "UPDATEREMOTE"} {
		n[nome] = nada
	}
	n["GETENVHOST"] = func(args []advplrt.Value) (advplrt.Value, error) { return str("") }
	n["PTGETTHEME"] = func(args []advplrt.Value) (advplrt.Value, error) { return str("") }
	n["ISLOGIX"] = falso
	n["ISTOTVS"] = falso
	n["SIGAWSSTART"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	// PlayWave(cArq): som no SmartClient. Em job o Protheus aborta a thread
	// com esta mensagem; aqui vira erro capturável. Com tela, não toca nada.
	n["PLAYWAVE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if v.uiProvider == nil {
			return advplrt.Nil, l10eErr("Function PlayWave() isn't available for this AP Remote version.", 0)
		}
		return advplrt.Nil, nil
	}
	n["ISPROTHEUS"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	n["RPCGETTYPE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewNumber(1), nil }
	// RemoteType(): -1 em job (medido); no advplc serve, 5 (SmartClient HTML).
	n["REMOTETYPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, web := v.uiProvider.(DialogUI); web {
			return advplrt.NewNumber(5), nil
		}
		return advplrt.NewNumber(-1), nil
	}
	n["FWALLCOMPANY"] = vazio
	n["FWALLUNITBUSINESS"] = vazio
	n["EXECINCLIENT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10eDeref(args, 0).(*advplrt.NumberValue); !ok {
			return advplrt.Nil, l10eArgErr(0, "N", l10eDeref(args, 0), "ExecInClient")
		}
		return advplrt.NewArray([]advplrt.Value{}), nil
	}
	n["FWADAPTERINFO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		for i, p := range []string{"cRotina", "cModel"} {
			if _, ok := l10e3Str(args, i); !ok {
				return advplrt.Nil, l10eFrameErr(i, p, "C", l10eDeref(args, i))
			}
		}
		return advplrt.NewArray([]advplrt.Value{}), nil
	}
	n["PTSETACENTO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10eDeref(args, 0).(*advplrt.BoolValue); !ok {
			return advplrt.Nil, l10eArgErr(0, "L", l10eDeref(args, 0), "PtsetAcento")
		}
		return advplrt.Nil, nil
	}
	// WebSetEnv: só existe dentro do APW; fora dele o Protheus falha assim.
	n["WEBSETENV"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.Nil, l10eArgErr(0, "C", advplrt.Nil, "rtrim")
	}

	// --- impressão ---
	n["PRINTERDISK"] = nada
	n["PRINTERWIN"] = nada
	n["PRNFLUSH"] = nada
	// IsPrinter2(cPorta, , nLado): no servidor (2) não há impressora: .F.
	n["ISPRINTER2"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.False, nil }
	n["GFLUSHPRN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := v.dynEnv["MV_LJPORIM"]; !ok {
			return advplrt.Nil, l10eErr("variable does not exist MV_LJPORIM", 14)
		}
		return advplrt.Nil, nil
	}
	n["PREPAREPRINT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10eDeref(args, 0).(*advplrt.BoolValue); !ok {
			return advplrt.Nil, l10eArgErr(0, "L", l10eDeref(args, 0), "PreparePrint")
		}
		return advplrt.Nil, nil
	}
	n["PRINTINWIN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := exigeC(args, 0, "SndToPrnWin"); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.False, nil
	}
	// SetRepName(cNome): só "SIGAADV" é aceito (medido).
	n["SETREPNAME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if s, _ := l10e3Str(args, 0); s == "SIGAADV" {
			return str(s)
		}
		return advplrt.Nil, l10eErr("Nome inválido para o repositório das imagens", 56)
	}
	// SetVarNameLen(n): devolve o anterior; Nil, 0 ou negativo voltam a 10.
	n["SETVARNAMELEN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		e := v.l10e3Misc()
		ant := e.varNameLen
		e.varNameLen = 10
		if x, ok := l10eDeref(args, 0).(*advplrt.NumberValue); ok && x.Val > 0 {
			e.varNameLen = int(x.Val)
		}
		return advplrt.NewNumber(float64(ant)), nil
	}
	// InitPrint(nLado, cCabec, cTipo, l): sem spool de impressora no X-Polio,
	// devolve -1 (o mesmo que o fonte trata como falha).
	n["INITPRINT"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewNumber(-1), nil }
	// MSCBSayMemo(nX, nY, nLarg, nLinhas, cTexto, cRot, cFonte, cTam, lRev, cAlinha):
	// texto em bloco (^FB) na etiqueta aberta; sem etiqueta o Protheus falha assim.
	n["MSCBSAYMEMO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m, err := v.mscbAberta()
		if err != nil {
			return advplrt.Nil, l10eErr("variable is not an object ", 57)
		}
		fonte := strings.ToUpper(strings.TrimSpace(getArgString(args, 6, "0")))
		if fonte == "" {
			fonte = "0"
		}
		tam := 1.0
		if p := strings.Split(getArgString(args, 7, ""), ","); p[0] != "" {
			tam, _ = strconv.ParseFloat(strings.TrimSpace(p[0]), 64)
		}
		al := strings.ToUpper(strings.TrimSpace(getArgString(args, 9, "L")))
		if al == "" {
			al = "L"
		}
		fmt.Fprintf(m.lbl, "^FO%d,%d\n", m.dots(advplrt.ToFloat(getArg(args, 0))), m.dots(advplrt.ToFloat(getArg(args, 1))))
		fmt.Fprintf(m.lbl, "^A%s%s,%d,%d\n", fonte[:1], zplRot(getArgString(args, 5, "N")), int(math.Max(tam, 1)*10), int(math.Max(tam, 1)*10))
		fmt.Fprintf(m.lbl, "^FB%d,%d,0,%s\n", m.dots(advplrt.ToFloat(getArg(args, 2))), max(int(advplrt.ToFloat(getArg(args, 3))), 1), al[:1])
		if advplrt.ToBool(l10eDeref(args, 8)) {
			m.lbl.WriteString("^FR\n")
		}
		fmt.Fprintf(m.lbl, "^FD%s^FS\n", zplTexto(getArgString(args, 4, "")))
		return advplrt.Nil, nil
	}

	// --- workflow / EAI ---
	n["WFSTART"] = falso
	n["WFONSTART"] = falso
	n["FWHASEAI"] = falso
	n["WFEXECTASK"] = nada
	n["WFSCHEDULER"] = nada
	n["FWWFCOLLEAGUEID"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10eFrameErr(0, "cUserId", "C", l10eDeref(args, 0))
		}
		return str("")
	}
	// FWWFUserId(nInstanceId): sem Fluig não há usuário da instância.
	n["FWWFUSERID"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10eDeref(args, 0).(*advplrt.NumberValue); !ok {
			return advplrt.Nil, l10eFrameErr(0, "nInstanceId", "N", l10eDeref(args, 0))
		}
		return str("")
	}
	n["FWEAI"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("FWEAI", nil)
		o.Native = &l10e3EAI{}
		return o, nil
	}

	// --- HTTP (funções do APW; fora de uma requisição APW) ---
	n["HTTPISAPW"] = falso
	n["HTTPGETHEADER"] = nada
	for _, nome := range []string{"HTTPOTHERCONTENT", "HTTPRCTTYPE", "HTTPRCTDISP", "SOAPRACTION"} {
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) { return str("") }
	}
	n["HTTPRCTLEN"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewNumber(0), nil }
	// HttpCTType/HttpCTDisp/HttpCTLen: fora de requisição APW não guardam
	// nada; devolvem "" / 0 mesmo depois de chamados com valor (medido).
	for nome, zero := range map[string]advplrt.Value{"HTTPCTTYPE": advplrt.NewString(""), "HTTPCTDISP": advplrt.NewString(""), "HTTPCTLEN": advplrt.NewNumber(0)} {
		zero := zero
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) { return zero, nil }
	}
	n["HTTPCACHE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := exigeC(args, 0, "HttpCache"); err != nil {
			return advplrt.Nil, err
		}
		return str("")
	}
	n["HTTPSEND"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := exigeC(args, 0, "HttpSend"); err != nil {
			return advplrt.Nil, err
		}
		return l10eDeref(args, 0), nil
	}
	n["HTTPSETPART"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10eDeref(args, 0).(*advplrt.BoolValue); !ok {
			return advplrt.Nil, l10eArgErr(0, "L", l10eDeref(args, 0), "HttpSetPart")
		}
		return advplrt.Nil, nil
	}
	// MQSeries: o AppServer Linux não tem a integração (medido).
	for _, nome := range []string{"MQCONNECT", "MQDISCONNECT", "MQOPEN", "MQCLOSE", "MQGET", "MQPUT"} {
		nome := nome
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) {
			if nome == "MQCONNECT" {
				if err := exigeC(args, 0, "mqconnect"); err != nil {
					return advplrt.Nil, err
				}
			}
			return advplrt.Nil, l10eErr("The MQSeries Integration is not available to the Unix plataform", 1)
		}
	}
	// SetMail(cPara, cAssunto, cCorpo, aArquivos, ...): envia pelo SMTP do
	// SX6 (MV_RELSERV...). No Protheus fica preso tentando o servidor.
	n["SETMAIL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m := l6Msg{to: l6Addrs(getArg(args, 0)), subject: getArgString(args, 1, ""), body: getArgString(args, 2, ""), files: l6Addrs(getArg(args, 3))}
		return advplrt.NewBool(l6SendConfigured(v, m, "") == nil), nil
	}

	// --- XML ---
	// XmlNewNode(oPai, cNome, cReal, cTipo): cria oPai:cNome; o REALNAME é o
	// próprio cNome (medido).
	n["XMLNEWNODE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome, ok := l10e3Str(args, 1)
		if !ok {
			return advplrt.Nil, l10eArgErr(1, "C", l10eDeref(args, 1), "XmlNewNode")
		}
		pai, ok := l10eDeref(args, 0).(*advplrt.ObjectValue)
		if !ok {
			return advplrt.Nil, l10eErr("variable is not an object ", 57)
		}
		no := l6xmlNovoNo(nome, getArgString(args, 3, "NOD"), "", pai)
		pai.SetProp(strings.ToUpper(nome), no)
		return advplrt.Nil, nil
	}
	n["XMLSAVEFILE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if err := exigeC(args, 1, "fcreate"); err != nil {
			return advplrt.Nil, l10eArgErr(0, "C", l10eDeref(args, 1), "fcreate")
		}
		o, ok := l10eDeref(args, 0).(*advplrt.ObjectValue)
		if !ok {
			return advplrt.False, nil
		}
		s := l10e3XmlStr(o, advplrt.ToBool(l10eDeref(args, 2)))
		return v.callNat("MEMOWRITE", l10eDeref(args, 1), advplrt.NewString(s))
	}
	n["TBIXMLNODE"] = func(args []advplrt.Value) (advplrt.Value, error) { return l10e3NovoTBI(), nil }
	n["TBIXMLATTRIB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		o := advplrt.NewObject("TBIXMLATTRIB", nil)
		o.Native = &l10e3TBIAttr{}
		return o, nil
	}
}

// l10e3EAI: FWEAI sem adaptadores EAI configurados.
type l10e3EAI struct{}

func (*l10e3EAI) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		return obj, nil
	case "CLASSNAME":
		return advplrt.NewString("FWEAI"), nil
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

// --- TBIXMLNode / TBIXMLAttrib ---

type l10e3TBIAttr struct {
	nomes []string
	vals  map[string]string
}

func (a *l10e3TBIAttr) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW":
		return obj, nil
	case "LSET":
		if a.vals == nil {
			a.vals = map[string]string{}
		}
		k := getArgString(args, 0, "")
		if _, ok := a.vals[k]; !ok {
			a.nomes = append(a.nomes, k)
		}
		a.vals[k] = advplrt.ToString(getArg(args, 1))
		return advplrt.True, nil
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

type l10e3TBI struct {
	tag    advplrt.Value
	valor  advplrt.Value
	attr   *l10e3TBIAttr
	filhos []*advplrt.ObjectValue
}

func l10e3NovoTBI() *advplrt.ObjectValue {
	o := advplrt.NewObject("TBIXMLNODE", nil)
	o.Native = &l10e3TBI{tag: advplrt.Nil, valor: advplrt.Nil}
	return o
}

// texto do valor: número cValToChar, lógico "T"/"F", data DToC (medido).
func (t *l10e3TBI) texto(v *VM) string {
	switch y := advplrt.Deref(t.valor).(type) {
	case *advplrt.StringValue:
		return y.Val
	case *advplrt.NumberValue:
		r, _ := v.callNat("CVALTOCHAR", y)
		return advplrt.ToString(r)
	case *advplrt.BoolValue:
		if y.Val {
			return "T"
		}
		return "F"
	case *advplrt.DateValue:
		r, _ := v.callNat("DTOC", y)
		return advplrt.ToString(r)
	}
	return ""
}

func (t *l10e3TBI) xml(v *VM) (string, error) {
	tag, ok := advplrt.Deref(t.tag).(*advplrt.StringValue)
	if !ok {
		return "", l10e3Mismatch("+=")
	}
	attrs := ""
	if t.attr != nil {
		for _, k := range t.attr.nomes {
			attrs += " " + k + `="` + l6xmlEscR.Replace(t.attr.vals[k]) + `"`
		}
	}
	s := "\r\n<" + tag.Val + attrs + ">"
	if len(t.filhos) == 0 {
		return s + l6xmlEscR.Replace(t.texto(v)) + "</" + tag.Val + ">", nil
	}
	for _, f := range t.filhos {
		x, err := f.Native.(*l10e3TBI).xml(v)
		if err != nil {
			return "", err
		}
		s += x
	}
	return s + "\r\n</" + tag.Val + ">", nil
}

func (t *l10e3TBI) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	switch method {
	case "NEW", "NEWXMLNODE":
		t.tag, t.valor, t.attr, t.filhos = getArg(args, 0), getArg(args, 1), nil, nil
		if o, ok := getArg(args, 2).(*advplrt.ObjectValue); ok {
			t.attr, _ = o.Native.(*l10e3TBIAttr)
		}
		return obj, nil
	case "CXMLSTRING":
		s, err := t.xml(v)
		if err != nil {
			return advplrt.Nil, err
		}
		if advplrt.ToBool(getArg(args, 0)) {
			if enc := getArgString(args, 1, ""); enc != "" {
				s = `<?xml version="1.0" encoding="` + enc + `" ?>` + s
			} else {
				s = `<?xml version="1.0"?>` + s
			}
		}
		return advplrt.NewString(s), nil
	case "OADDCHILD":
		f, ok := getArg(args, 0).(*advplrt.ObjectValue)
		if !ok || f.Native == nil {
			return advplrt.Nil, l10eErr("variable is not an object ", 57)
		}
		if _, ok := f.Native.(*l10e3TBI); !ok {
			return advplrt.Nil, l10eErr("variable is not an object ", 57)
		}
		t.filhos = append(t.filhos, f)
		return f, nil
	case "OREMOVECHILD":
		f, _ := getArg(args, 0).(*advplrt.ObjectValue)
		for i, x := range t.filhos {
			if x == f {
				t.filhos = append(t.filhos[:i], t.filhos[i+1:]...)
				return f, nil
			}
		}
		return advplrt.Nil, nil
	case "NCHILDCOUNT":
		return advplrt.NewNumber(float64(len(t.filhos))), nil
	case "OCHILDBYPOS":
		i := int(advplrt.ToFloat(getArg(args, 0)))
		if i < 1 || i > len(t.filhos) {
			return advplrt.Nil, nil
		}
		return t.filhos[i-1], nil
	case "OCHILDBYNAME":
		nome := getArgString(args, 0, "")
		for _, f := range t.filhos {
			if advplrt.ToString(f.Native.(*l10e3TBI).tag) == nome {
				return f, nil
			}
		}
		return advplrt.Nil, nil
	case "CTAGNAME":
		return advplrt.NewString(advplrt.ToString(t.tag)), nil
	case "CGETVALUE":
		return advplrt.NewString(t.texto(v)), nil
	case "NGETVALUE":
		return advplrt.NewNumber(valPrefixo(t.texto(v))), nil
	case "LGETVALUE":
		s := strings.ToUpper(strings.TrimSpace(t.texto(v)))
		return advplrt.NewBool(s == "T" || s == ".T." || s == "TRUE"), nil
	case "DGETVALUE":
		if d, ok := advplrt.Deref(t.valor).(*advplrt.DateValue); ok {
			return d, nil
		}
		return v.callNat("CTOD", advplrt.NewString(t.texto(v)))
	case "OATTRIB":
		if t.attr == nil {
			return advplrt.Nil, nil
		}
		o := advplrt.NewObject("TBIXMLATTRIB", nil)
		o.Native = t.attr
		return o, nil
	case "OGETXMLOBJECT":
		s, err := t.xml(v)
		if err != nil {
			return advplrt.Nil, err
		}
		doc, _ := l6xmlParse(strings.TrimSpace(s))
		return doc, nil
	case "CLEARALLNODES": // medido: o Protheus falha com erro de Len()
		return advplrt.Nil, l10e3ErrLen()
	}
	return advplrt.Nil, errSemMetodo(obj, method)
}

// registerLeva10e3FTP: FTPDirectory/FTPErase/FTPSetType na conexão única do
// FTPConnect. Sem conexão: .F. / .F. / erro de objeto (medido).
func (v *VM) registerLeva10e3FTP(n map[string]nativeFn, con func() *ftpState, mu interface {
	Lock()
	Unlock()
}) {
	n["FTPERASE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		mu.Lock()
		defer mu.Unlock()
		st := con()
		if st == nil {
			return advplrt.False, nil
		}
		return advplrt.NewBool(st.ftpCmd("DELE %s", getArgString(args, 0, "")) == 250), nil
	}
	n["FTPSETTYPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		mu.Lock()
		defer mu.Unlock()
		st := con()
		if st == nil {
			return advplrt.Nil, l10eErr("variable is not an object ", 57)
		}
		t := "A"
		if advplrt.ToFloat(getArg(args, 0)) != 0 {
			t = "I"
		}
		return advplrt.NewBool(st.ftpCmd("TYPE %s", t) == 200), nil
	}
	// FTPDirectory(cMascara): {{nome, tamanho, data, hora, atributo}} como
	// Directory(); pasta (sem SIZE) leva "D".
	n["FTPDIRECTORY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		mu.Lock()
		defer mu.Unlock()
		st := con()
		if st == nil {
			return advplrt.False, nil
		}
		dc, _, err := st.ftpPassiveConn()
		if err != nil {
			return advplrt.NewArray([]advplrt.Value{}), nil
		}
		mask := getArgString(args, 0, "")
		cmd := "NLST"
		if mask != "" && mask != "*" && mask != "*.*" {
			cmd = "NLST " + mask
		}
		if st.ftpCmdNoResponse("%s", cmd) == 0 {
			dc.Close()
			return advplrt.NewArray([]advplrt.Value{}), nil
		}
		data, _ := l6ReadAllClose(dc)
		_, _, _ = st.ctrl.ReadResponse(226)
		out := []advplrt.Value{}
		for _, nome := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
			if nome = strings.TrimSpace(nome); nome == "" {
				continue
			}
			tam, attr := 0.0, ""
			if st.ftpCmd("SIZE %s", nome) == 213 {
				tam = valPrefixo(strings.TrimSpace(st.lastMsg))
			} else {
				attr = "D"
			}
			dt, hr := time.Time{}, ""
			if st.ftpCmd("MDTM %s", nome) == 213 {
				if m := strings.TrimSpace(st.lastMsg); len(m) >= 14 {
					m = m[:14]
					if t, err := time.Parse("20060102150405", m); err == nil {
						dt, hr = t, t.Format("15:04:05")
					}
				}
			}
			out = append(out, advplrt.NewArray([]advplrt.Value{advplrt.NewString(nome), advplrt.NewNumber(tam), advplrt.NewDate(dt), advplrt.NewString(hr), advplrt.NewString(attr)}))
		}
		return advplrt.NewArray(out), nil
	}
}
