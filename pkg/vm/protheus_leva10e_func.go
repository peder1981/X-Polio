package vm

// Leva 10 (frente E) — funções de framework e linguagem que existem no RPO do
// Protheus e faltavam aqui. Comportamento medido no AppServer 7.00.210324P
// (base P12 do Docker, 23/12/2026). Regras de módulo do ERP não entram: vão
// pela ponte XPOLIOPONTE (classificação em docs/ do relatório da frente).

import (
	"crypto/rand"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l10eErr monta o erro capturável com o GenCode medido.
func l10eErr(desc string, gen int) error {
	return &advplrt.ErrorValue{Description: desc, GenCode: gen, Severity: "ERROR", ClassName: "ErrorClass"}
}

// l10eArgErr: "argument #N error, expected C->X,  function f" (GenCode 1),
// formato das funções internas do Protheus.
func l10eArgErr(n int, want string, got advplrt.Value, fn string) error {
	return l10eErr(fmt.Sprintf("argument #%d error, expected %s->%s,  function %s", n, want, l10eType(got), fn), 1)
}

func l10eType(x advplrt.Value) string {
	switch advplrt.Deref(x).(type) {
	case *advplrt.StringValue:
		return "C"
	case *advplrt.NumberValue:
		return "N"
	case *advplrt.DateValue:
		return "D"
	case *advplrt.BoolValue:
		return "L"
	case *advplrt.ArrayValue:
		return "A"
	case *advplrt.ObjectValue:
		return "O"
	case *advplrt.CodeBlockValue:
		return "B"
	}
	return "U"
}

// l10eFrameErr: erro das funções escritas em AdvPL do framework (GenCode 56).
func l10eFrameErr(n int, param, want string, got advplrt.Value) error {
	return l10eErr(fmt.Sprintf("argumento #%d , parâmetro %s erro, previsto %s->%s", n, param, want, l10eType(got)), 56)
}

// l10eHexAleat devolve n dígitos hexadecimais aleatórios.
func l10eHexAleat(n int) string {
	b := make([]byte, (n+1)/2)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x", b)[:n]
}

// l10ePosLast: guarda a última consulta (GetLastQuery).
type l10eLast struct {
	alias, query string
	secs         float64
}

func (v *VM) registerLeva10eNatives(n map[string]nativeFn) {
	str := advplrt.NewString
	num := advplrt.NewNumber

	// Replace(cTexto, cBusca, [cNovo]): é o StrTran com 3 parâmetros; os
	// demais são ignorados (medido: Replace("aaaa","a","b",2) = "bbbb").
	n["REPLACE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a0, a1, a2 := l10eDeref(args, 0), l10eDeref(args, 1), l10eDeref(args, 2)
		if !l6IsStr(a0) {
			return advplrt.Nil, l10eArgErr(0, "C", a0, "strtran")
		}
		if !l6IsStr(a1) {
			return advplrt.Nil, l10eArgErr(1, "C", a1, "strtran")
		}
		busca, novo := advplrt.ToString(a1), ""
		if !advplrt.IsNil(a2) {
			if !l6IsStr(a2) {
				return advplrt.Nil, l10eArgErr(2, "C", a2, "strtran")
			}
			novo = advplrt.ToString(a2)
		}
		if busca == "" {
			return a0, nil
		}
		return str(strings.ReplaceAll(advplrt.ToString(a0), busca, novo)), nil
	}

	// SubString(cTexto, nInicio, nTamanho): é o SubStr, mas o tamanho é
	// obrigatório (medido: sem ele "argument #2 error, expected N->U").
	n["SUBSTRING"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a0, a1, a2 := l10eDeref(args, 0), l10eDeref(args, 1), l10eDeref(args, 2)
		if !l6IsStr(a0) {
			return advplrt.Nil, l10eArgErr(0, "C", a0, "substr")
		}
		if !l6IsNum(a1) {
			return advplrt.Nil, l10eArgErr(1, "N", a1, "substr")
		}
		if !l6IsNum(a2) {
			return advplrt.Nil, l10eArgErr(2, "N", a2, "substr")
		}
		return v.callNat("SUBSTR", a0, a1, a2)
	}

	// Char(nCodigo): é o Chr; fora de 0..255 devolve "" (medido: 300 e -1).
	n["CHAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a0 := l10eDeref(args, 0)
		if !l6IsNum(a0) {
			return advplrt.Nil, l10eArgErr(0, "N", a0, "chr")
		}
		c := int(advplrt.ToFloat(a0))
		if c < 0 || c > 255 {
			return str(""), nil
		}
		return v.callNat("CHR", num(float64(c)))
	}

	// Length(cTexto): tamanho depois de tirar os espaços à esquerda (é o
	// Len(LTrim(x)); medido "  abc" = 3, "abc  " = 5). Só aceita texto.
	n["LENGTH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a0 := l10eDeref(args, 0)
		if !l6IsStr(a0) {
			return advplrt.Nil, l10eArgErr(0, "C", a0, "ltrim")
		}
		return num(float64(len(strings.TrimLeft(advplrt.ToString(a0), " ")))), nil
	}

	// StripTags(cTexto, lConteudo): tira as marcações. Medido com lConteudo
	// .T.: o elemento sai com o conteúdo ("<b>oi</b>" some inteiro), a marca
	// sem fechamento (br, "< b >") sai sozinha e "<" sem ">" zera o resultado.
	// ponytail: com .F. o Protheus devolve "tag=texto " por elemento (medido
	// "b=oi a=l "), regra que não foi decifrada; aqui .F. só tira as marcas e
	// mantém o texto.
	n["STRIPTAGS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a0, a1 := l10eDeref(args, 0), l10eDeref(args, 1)
		if !l6IsStr(a0) {
			return advplrt.Nil, l10eFrameErr(0, "cString", "C", a0)
		}
		if !l6IsBool(a1) {
			return advplrt.Nil, l10eFrameErr(1, "lConteudo", "L", a1)
		}
		return str(l10eStripTags(advplrt.ToString(a0), advplrt.ToBool(a1))), nil
	}

	// Escape(cTexto): codifica a URL só nos caracteres abaixo (medido); letras,
	// dígitos, "-_.!*/@%", controles, TAB e bytes acima de 127 ficam.
	n["ESCAPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a0 := l10eDeref(args, 0)
		if !l6IsStr(a0) {
			return advplrt.Nil, l10eArgErr(0, "C", a0, "strtran")
		}
		const cod = ` "#$&'()+,:;<=>?[\]^` + "`" + `{|}~`
		var b strings.Builder
		for _, c := range []byte(advplrt.ToString(a0)) {
			if strings.IndexByte(cod, c) >= 0 {
				fmt.Fprintf(&b, "%%%02X", c)
			} else {
				b.WriteByte(c)
			}
		}
		return str(b.String()), nil
	}

	// NToH(nHoras): "hh:mm", minutos truncados (10.99 = "10:59"); o 2º
	// parâmetro não muda nada. Texto no lugar do número dá erro.
	n["NTOH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a0 := l10eDeref(args, 0)
		if !l6IsNum(a0) {
			return advplrt.Nil, l10eErr("type mismatch on compare", 33)
		}
		f := advplrt.ToFloat(a0)
		sinal := ""
		if f < 0 {
			sinal, f = "-", -f
		}
		h := math.Floor(f + 1e-9)
		m := math.Floor((f-h)*60 + 1e-6)
		return str(fmt.Sprintf("%s%02d:%02d", sinal, int(h), int(m))), nil
	}

	// HToN(cHora): "hh:mm[:ss]" em horas decimais com 2 casas; os segundos
	// não contam (medido "01:20:30" = 1.33). Número volta como veio.
	n["HTON"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a0 := l10eDeref(args, 0)
		if l6IsNum(a0) {
			return a0, nil
		}
		return num(l10eHoraDec(advplrt.ToString(a0), 2)), nil
	}

	// SubtHoras(dIni, cHoraIni, dFim, cHoraFim): horas decimais entre
	// os dois instantes; os segundos não contam. Aceita "." no lugar de ":".
	n["SUBTHORAS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d1, ok1 := l10eDeref(args, 0).(*advplrt.DateValue)
		d2, ok2 := l10eDeref(args, 2).(*advplrt.DateValue)
		if !ok1 || !ok2 {
			return advplrt.Nil, l10eArgErr(0, "D", l10eDeref(args, 0), "dtos")
		}
		dias := math.Round(d2.Val.Sub(d1.Val).Hours() / 24)
		h1 := l10eMinutos(advplrt.ToString(l10eDeref(args, 1)))
		h2 := l10eMinutos(advplrt.ToString(l10eDeref(args, 3)))
		return num((dias*1440 + h2 - h1) / 60), nil
	}

	// FormDate(dData, [lBarras]): "dd/mm/aaaa"; .F. tira as barras; data
	// vazia dá "00/00/0000".
	n["FORMDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d, ok := l10eDeref(args, 0).(*advplrt.DateValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "D", l10eDeref(args, 0), "day")
		}
		sep := "/"
		if x := l10eDeref(args, 1); l6IsBool(x) && !advplrt.ToBool(x) {
			sep = ""
		}
		if d.Val.IsZero() || d.Val.Year() < 1 {
			return str("00" + sep + "00" + sep + "0000"), nil
		}
		return str(d.Val.Format("02" + sep + "01" + sep + "2006")), nil
	}

	// FormataData(dData, [nFormato]): 1 = ddmmaa, 3 = "dd/mm/", 4 =
	// dd/mm/aaaa, 5 = aaaammdd; 0, vazio e os demais medidos (6 a 11) =
	// dd/mm/aa. Formato 2 dá erro no Protheus (variable does not exist SDATA).
	// ponytail: data vazia só foi medida no formato 1 (6 espaços); nos
	// demais o tamanho do formato em espaços é suposição.
	n["FORMATADATA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d, ok := l10eDeref(args, 0).(*advplrt.DateValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "D", l10eDeref(args, 0), "day")
		}
		f := 0
		if x := l10eDeref(args, 1); l6IsNum(x) {
			f = int(advplrt.ToFloat(x))
		}
		if f == 2 {
			return advplrt.Nil, l10eErr("variable does not exist SDATA", 14)
		}
		lay := map[int]string{1: "020106", 3: "02/01/", 4: "02/01/2006", 5: "20060102"}[f]
		if lay == "" {
			lay = "02/01/06"
		}
		if d.Val.IsZero() || d.Val.Year() < 1 {
			return str(strings.Repeat(" ", len(lay))), nil
		}
		return str(d.Val.Format(lay)), nil
	}

	// ChangDate(cData, nTipo): reordena os três pares de dois dígitos do
	// início da data: 1 e 4 ficam, 2 = 2º 1º 3º, 3 = 3º 2º 1º, 5 = 3º 1º 2º.
	// Devolve só 6 caracteres. nTipo em texto ou ausente dá erro.
	n["CHANGDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t := l10eDeref(args, 1)
		if !l6IsNum(t) {
			return advplrt.Nil, l10eErr("type mismatch on compare", 33)
		}
		s := advplrt.ToString(l10eDeref(args, 0))
		if len(s) < 6 {
			return str(s), nil
		}
		p := [3]string{s[0:2], s[2:4], s[4:6]}
		ord := map[int][3]int{2: {1, 0, 2}, 3: {2, 1, 0}, 5: {2, 0, 1}}[int(advplrt.ToFloat(t))]
		if ord == [3]int{} {
			ord = [3]int{0, 1, 2}
		}
		return str(p[ord[0]] + p[ord[1]] + p[ord[2]]), nil
	}

	// RetSem(dData): número da semana ISO 8601 em texto, sem zeros à esquerda
	// (medido: 01/01/2027 = "53", 30/12/2024 = "1").
	n["RETSEM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d, ok := l10eDeref(args, 0).(*advplrt.DateValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "D", l10eDeref(args, 0), "dtos")
		}
		_, w := d.Val.ISOWeek()
		return str(strconv.Itoa(w)), nil
	}

	// FWUUID(cPrefixo): 36 caracteres hexadecimais aleatórios no desenho
	// 8-4-4-4-12; muda a cada chamada, o parâmetro não entra (medido).
	n["FWUUID"] = func(args []advplrt.Value) (advplrt.Value, error) {
		h := l10eHexAleat(32)
		return str(h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]), nil
	}
	// FWUUIDV1(): 20 caracteres, 8 de tempo, 8 fixos do nó e 4 do processo.
	// ponytail: a origem exata de cada trecho não foi decifrada (medido: os 8
	// primeiros crescem, os demais ficam por processo).
	node := l10eHexAleat(12)
	n["FWUUIDV1"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return str(fmt.Sprintf("%08x", l10eTempoV1(uint32(time.Now().UnixMicro()))) + node), nil
	}

	n["GETSRVVERSION"] = func(args []advplrt.Value) (advplrt.Value, error) { return str("20.3.2.14"), nil }
	n["ISSRV64"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }

	// Terminal de coletor (VT*): fora do terminal o Protheus derruba o
	// processo (sinal 11, medido com VTClear), então aqui ficam sem efeito.
	// ponytail: o retorno de VTSave/VTRead em terminal real não foi medido.
	for _, nome := range []string{"VTCLEAR", "VTREAD", "VTRESTORE", "VTSAY"} {
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.Nil, nil }
	}
	n["VTSAVE"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.NewArray(nil), nil }

	n["FWQRCODE"] = func(args []advplrt.Value) (advplrt.Value, error) { return l10eNewQR(), nil }

	v.registerLeva10eDic(n)
	v.registerLeva10eX31(n)
	v.registerLeva10eMisc(n)
	v.registerLeva10eLastQuery(n)
}

// l10eUltimoV1: último tempo entregue pelo FWUUIDV1 no processo.
var l10eUltimoV1 atomic.Uint32

// l10eTempoV1 devolve agora, ou o último + 1 quando o relógio não avançou
// (resolução grossa no Windows) ou voltou: o FWUUIDV1 nunca se repete.
// ponytail: o tempo é uint32 de microssegundos e dá a volta a cada ~71 min;
// depois da volta segue último+1 (único, mas não acompanha o relógio).
func l10eTempoV1(agora uint32) uint32 {
	for {
		ult := l10eUltimoV1.Load()
		t := agora
		if t <= ult {
			t = ult + 1
		}
		if l10eUltimoV1.CompareAndSwap(ult, t) {
			return t
		}
	}
}

func l10eDeref(args []advplrt.Value, i int) advplrt.Value { return advplrt.Deref(getArg(args, i)) }

func l6IsBool(x advplrt.Value) bool { _, ok := x.(*advplrt.BoolValue); return ok }

func l10eRound(f float64, dec int) float64 {
	p := math.Pow(10, float64(dec))
	return math.Round(f*p) / p
}

// l10eMinutos lê "hh:mm[:ss]" (ou "hh.mm") em minutos; os segundos não contam.
func l10eMinutos(s string) float64 {
	s = strings.ReplaceAll(strings.TrimSpace(s), ".", ":")
	p := strings.Split(s, ":")
	h, _ := strconv.Atoi(strings.TrimSpace(p[0]))
	m := 0
	if len(p) > 1 {
		m, _ = strconv.Atoi(strings.TrimSpace(p[1]))
	}
	if strings.HasPrefix(strings.TrimSpace(s), "-") {
		return float64(h*60 - m)
	}
	return float64(h*60 + m)
}

func l10eHoraDec(s string, dec int) float64 {
	if !strings.Contains(s, ":") {
		return l10eRound(valPrefixo(s), dec)
	}
	return l10eRound(l10eMinutos(s)/60, dec)
}

// l10eStripTags: ver a nota em STRIPTAGS.
func l10eStripTags(s string, conteudo bool) string {
	var out strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '<' {
			out.WriteByte(s[i])
			i++
			continue
		}
		fim := strings.IndexByte(s[i:], '>')
		if fim < 0 {
			return ""
		}
		marca := s[i+1 : i+fim]
		i += fim + 1
		nome := strings.ToLower(strings.TrimSpace(marca))
		if nome == "" || nome[0] == '/' || strings.HasSuffix(nome, "/") || !conteudo {
			continue
		}
		if sp := strings.IndexAny(nome, " \t\r\n"); sp > 0 {
			nome = nome[:sp]
		}
		if f := strings.Index(l10eLowerASCII(s[i:]), "</"+nome); f >= 0 {
			if g := strings.IndexByte(s[i+f:], '>'); g >= 0 {
				i += f + g + 1
			}
		}
	}
	return out.String()
}

// l10eLowerASCII mantém o tamanho em bytes (strings.ToLower muda o de UTF-8).
func l10eLowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}
