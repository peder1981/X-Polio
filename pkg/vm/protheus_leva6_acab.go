package vm

// Leva 6 — grupo acabamento: pendências do núcleo que os outros grupos
// deixaram. Estado de datas (SET CENTURY, Set(_SET_DATEFORMAT),
// Set(_SET_EPOCH)) por VM, comandos SET do stdwin.ch e o FreeObj sem @.
// Medido no Protheus (sondas XP6DAT1..XP6DAT6, XP6SET3, XP6FR1..XP6FR3,
// build 7.00.210324P).

import (
	"fmt"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l6acFmtPadrao: formato de data sem ambiente. O Protheus sem RpcSetEnv dá
// "mm/dd/yy" (século desligado, época 1900); o X-Polio mantém "dd/mm/yyyy"
// (século ligado, época 1950) porque os projetos usam DToC esperando o ano
// com 4 dígitos. Com RpcSetEnv(cEmp, cFil) vale o medido (l6acAmbiente).
const l6acFmtPadrao = "dd/mm/yyyy"

func (v *VM) l6acFmt() string {
	if v.dataFmt == "" {
		return l6acFmtPadrao
	}
	return v.dataFmt
}

func (v *VM) l6acEpoca() int {
	if v.dataEpoca == 0 {
		return 1950
	}
	return v.dataEpoca
}

// l6acAmbiente: o que o framework do Protheus deixa depois do RpcSetEnv
// (medido): "dd/mm/yy", século desligado, época 1950, SET DELETED ligado.
func (v *VM) l6acAmbiente() {
	v.dataFmt = "dd/mm/yy"
	v.dataSecDesl = true
	v.dataEpoca = 1950
	v.opsProtheus = true
	_, _ = v.l6stSet([]advplrt.Value{advplrt.NewNumber(11), advplrt.True})
}

// l6acDToC formata a data no formato do Set(4): sequência de "y" com 4 ou
// mais letras dá o ano com 4 dígitos, menos que isso 2; "d"/"m" 2 dígitos;
// o resto é literal. Data vazia: brancos no lugar dos dígitos.
func l6acDToC(t time.Time, f string) string {
	var b strings.Builder
	for i := 0; i < len(f); {
		c := f[i] | 0x20
		if c != 'd' && c != 'm' && c != 'y' {
			b.WriteByte(f[i])
			i++
			continue
		}
		j := i
		for j < len(f) && f[j]|0x20 == c {
			j++
		}
		var s string
		switch {
		case c == 'd':
			s = fmt.Sprintf("%02d", t.Day())
		case c == 'm':
			s = fmt.Sprintf("%02d", int(t.Month()))
		case j-i >= 4:
			s = fmt.Sprintf("%04d", t.Year())
		default:
			s = fmt.Sprintf("%02d", t.Year()%100)
		}
		if t.IsZero() {
			s = strings.Repeat(" ", len(s))
		}
		b.WriteString(s)
		i = j
	}
	return b.String()
}

// l6acCToD lê a data na ordem de dia/mês/ano do formato. Qualquer
// não-dígito depois de um número passa para a parte seguinte; os dígitos
// não são limitados pelo formato; o que vem depois do ano é ignorado. Ano
// menor que 100 (ou ausente) usa a época. Inválida: data vazia.
func l6acCToD(s, f string, epoca int) time.Time {
	ordem := make([]byte, 0, 3)
	for i := 0; i < len(f); i++ {
		c := f[i] | 0x20
		if (c == 'd' || c == 'm' || c == 'y') && strings.IndexByte(string(ordem), c) < 0 {
			ordem = append(ordem, c)
		}
	}
	for _, c := range []byte("dmy") {
		if strings.IndexByte(string(ordem), c) < 0 {
			ordem = append(ordem, c)
		}
	}
	var vals [3]int
	parte, num, algum := 0, false, false
	for i := 0; i < len(s) && parte < 3; i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			if vals[parte] < 1_000_000 {
				vals[parte] = vals[parte]*10 + int(c-'0')
			}
			num, algum = true, true
		} else if num {
			parte++
			num = false
		}
	}
	if !algum {
		return time.Time{}
	}
	var d, m, y int
	for i, c := range ordem {
		switch c {
		case 'd':
			d = vals[i]
		case 'm':
			m = vals[i]
		default:
			y = vals[i]
		}
	}
	if y < 100 {
		y += epoca / 100 * 100
		if y < epoca {
			y += 100
		}
	}
	if m < 1 || m > 12 || d < 1 || y > 9999 {
		return time.Time{}
	}
	t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.Local)
	if t.Day() != d {
		return time.Time{}
	}
	return t
}

// l6acSeculo troca as sequências de "y" do formato por 4 (liga) ou 2
// (desliga) letras, na caixa da primeira.
func l6acSeculo(f string, liga bool) string {
	var b strings.Builder
	for i := 0; i < len(f); {
		if f[i]|0x20 != 'y' {
			b.WriteByte(f[i])
			i++
			continue
		}
		j := i
		for j < len(f) && f[j]|0x20 == 'y' {
			j++
		}
		n := 2
		if liga {
			n = 4
		}
		b.WriteString(strings.Repeat(string(f[i]), n))
		i = j
	}
	return b.String()
}

// l6acSetCentury: __SetCentury([cOnOff]) devolve o estado anterior; "ON"
// (qualquer caixa, sem espaços) liga, outro texto desliga, Nil só consulta,
// outro tipo é erro (medido).
func (v *VM) l6acSetCentury(args []advplrt.Value) (advplrt.Value, error) {
	ant := advplrt.NewBool(!v.dataSecDesl)
	x := getArg(args, 0)
	if advplrt.IsNil(x) {
		return ant, nil
	}
	c, ok := x.(*advplrt.StringValue)
	if !ok {
		return advplrt.Nil, advplrt.NewError("argument #0 error, expected C->" + x.Type() + ",  function __SetCentury")
	}
	liga := strings.EqualFold(c.Val, "ON")
	v.dataSecDesl = !liga
	v.dataFmt = l6acSeculo(v.l6acFmt(), liga)
	return ant, nil
}

// l6acSetData: Set(4) (formato) e Set(5) (época) — devolvem o valor
// corrente e gravam o novo se for do tipo certo. Set(4) não mexe no estado
// do século (medido).
func (v *VM) l6acSetData(n int, args []advplrt.Value) advplrt.Value {
	novo := getArg(args, 1)
	if n == 4 {
		atual := advplrt.NewString(v.l6acFmt())
		if c, ok := novo.(*advplrt.StringValue); ok {
			v.dataFmt = c.Val
		}
		return atual
	}
	atual := advplrt.NewNumber(float64(v.l6acEpoca()))
	if x, ok := novo.(*advplrt.NumberValue); ok && int(x.Val) > 0 {
		v.dataEpoca = int(x.Val)
	}
	return atual
}

// l6acPaises: SET DATE <país> do stdwin.ch — formato com e sem século.
var l6acPaises = map[string][2]string{
	"AMERICAN": {"mm/dd/yyyy", "mm/dd/yy"},
	"ANSI":     {"yyyy.mm.dd", "yy.mm.dd"},
	"BRITISH":  {"dd/mm/yyyy", "dd/mm/yy"},
	"FRENCH":   {"dd/mm/yyyy", "dd/mm/yy"},
	"GERMAN":   {"dd.mm.yyyy", "dd.mm.yy"},
	"ITALIAN":  {"dd-mm-yyyy", "dd-mm-yy"},
	"JAPANESE": {"yyyy/mm/dd", "yy/mm/dd"},
	"USA":      {"mm-dd-yyyy", "mm-dd-yy"},
}

// l6acSetCmd: SET <opção> ON/OFF/TO do stdwin.ch que viram Set(n, x).
var l6acSetCmd = map[string]int{
	"SET_EXACT": 1, "SET_FIXED": 2, "SET_DECIMALS": 3, "SET_EPOCH": 5,
	"SET_SOFTSEEK": 9, "SET_DELETED": 11,
}

func (v *VM) registerLeva6Acab(n map[string]nativeFn) {
	n["__SETCENTURY"] = v.l6acSetCentury
	n["SET_CENTURY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := getArg(args, 0)
		if b, ok := x.(*advplrt.BoolValue); ok {
			x = advplrt.NewString(map[bool]string{true: "ON", false: "OFF"}[b.Val])
		}
		return v.l6acSetCentury([]advplrt.Value{x})
	}
	// SET DATE <país> / SET DATE FORMAT [TO] <c> (o parser manda o nome do
	// país ou o formato).
	n["SET_DATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c := advplrt.ToString(getArg(args, 0))
		if p, ok := l6acPaises[strings.ToUpper(c)]; ok {
			c = p[0]
			if v.dataSecDesl {
				c = p[1]
			}
		}
		v.dataFmt = c
		return advplrt.Nil, nil
	}
	for nome, num := range l6acSetCmd {
		if _, existe := n[nome]; existe {
			continue
		}
		num := num
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) {
			x := getArg(args, 0)
			if num == 3 && advplrt.IsNil(x) {
				x = advplrt.NewNumber(0)
			}
			_, err := v.l6stSet([]advplrt.Value{advplrt.NewNumber(float64(num)), x})
			return advplrt.Nil, err
		}
	}

	n["DTOC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if d, ok := getArg(args, 0).(*advplrt.DateValue); ok {
			return advplrt.NewString(l6acDToC(d.Val, v.l6acFmt())), nil
		}
		return advplrt.NewString(""), nil
	}
	n["CTOD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewDate(l6acCToD(advplrt.ToString(getArg(args, 0)), v.l6acFmt(), v.l6acEpoca())), nil
	}
	// SToD: texto inválido ou vazio dá data vazia (medido: ValType "D",
	// DToC em brancos); ano menor que 100 usa a época, como no CToD
	// (medido: SToD("00010101") com época 1900 é 01/01/1901).
	n["STOD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, err := time.Parse("20060102", advplrt.ToString(getArg(args, 0)))
		if err != nil {
			return advplrt.NewDate(time.Time{}), nil
		}
		if t.Year() < 100 {
			return advplrt.NewDate(l6acCToD(t.Format("02/01/")+fmt.Sprint(t.Year()), "dd/mm/yy", v.l6acEpoca())), nil
		}
		return advplrt.NewDate(t), nil
	}
	// Transform, cValToChar e AllToChar de data seguem o formato (medido:
	// qualquer máscara de Transform dá o mesmo que DToC).
	for _, nome := range []string{"TRANSFORM", "CVALTOCHAR", "ALLTOCHAR"} {
		orig := n[nome]
		if orig == nil {
			continue
		}
		n[nome] = func(args []advplrt.Value) (advplrt.Value, error) {
			if d, ok := getArg(args, 0).(*advplrt.DateValue); ok {
				return advplrt.NewString(l6acDToC(d.Val, v.l6acFmt())), nil
			}
			return orig(args)
		}
	}
	// RpcSetEnv(cEmp, cFil, ...) — a forma do Protheus (e PREPARE
	// ENVIRONMENT) — deixa as datas como o framework deixa. A forma própria
	// do X-Polio, RpcSetEnv(cFilial), não mexe nelas.
	if rpc := n["RPCSETENV"]; rpc != nil {
		n["RPCSETENV"] = func(args []advplrt.Value) (advplrt.Value, error) {
			if len(args) >= 2 {
				// Forma do Protheus: abre o ambiente da empresa/filial e
				// preenche as Public do framework.
				emp := strings.TrimSpace(advplrt.ToString(args[0]))
				fil := advplrt.ToString(args[1])
				if emp == "" {
					return advplrt.False, nil
				}
				v.l6acAmbiente()
				v.dynEnv["CEMPANT"] = advplrt.NewString(emp)
				v.dynEnv["CFILANT"] = advplrt.NewString(fil)
				v.dynEnv["CNUMEMP"] = advplrt.NewString(emp + fil)
				v.l6CacheLimpa()
				return advplrt.True, nil
			}
			return rpc(args)
		}
	}

	// __L6ACLIBERA(cNome, xVar): o compilador troca FreeObj(x),
	// FWFreeArray(x) e FWFreeVar(x) sem @ por x := __L6ACLIBERA(...)
	// (medido: no Protheus FreeObj deixa a variável Nil; FWFreeArray e
	// FWFreeVar só quando ela é array; FWFreeVar de objeto e FWFreeArray de
	// outro tipo não mudam nada). Devolve o novo valor da variável.
	n["__L6ACLIBERA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := getArg(args, 1)
		a, arr := x.(*advplrt.ArrayValue)
		if arr {
			a.Elements = nil
		}
		if arr || strings.EqualFold(getArgString(args, 0, ""), "FREEOBJ") {
			return advplrt.Nil, nil
		}
		return x, nil
	}
}
