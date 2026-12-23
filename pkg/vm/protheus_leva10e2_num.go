package vm

import (
	"math"
	"math/big"
	"strconv"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Formatação numérica e conversões medidas no AppServer 20.3.2.14 (leva 10,
// frente E2). Resumo do que o Protheus faz e o X-Polio não fazia:
//   - todo resultado aritmético não inteiro vale 15 dígitos significativos
//     (0.1+0.2 vale 0.3; Int(100/3*3) vale 99);
//   - == e as relações comparam com tolerância absoluta (1.00000005 == 1);
//   - Str/StrZero alinham à direita no tamanho pedido, enchem de "*" no
//     estouro, limitam a 8 decimais e arredondam como o printf (meio para o
//     par sobre o valor binário);
//   - cValToChar/Str sem tamanho mostram até 8 decimais, sem zeros no fim;
//   - Round/NoRound/Int operam sobre o decimal de 15 dígitos.

// l10e2Tol é a tolerância de ==, <, > etc. entre números: 1.00000005 == 1 é
// .T. e 1.00000006 == 1 é .F. (medido).
const l10e2Tol = 5.5e-8

var l10e2Pot10 = [...]float64{1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9,
	1e10, 1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22}

// l10e2Num15 arredonda x para 15 dígitos significativos (inteiros ficam como
// estão).
func l10e2Num15(x float64) float64 {
	if x == math.Trunc(x) || math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	ax := math.Abs(x)
	if ax >= 1e-5 && ax < 1e15 {
		// k = 14 - floor(log10(ax)): escala que deixa 15 dígitos inteiros.
		_, e2 := math.Frexp(ax)
		k := 14 - int(math.Floor(float64(e2-1)*0.30102999566398114))
		if k < 0 || k > 22 {
			k = 14
		}
		sc := ax * l10e2Pot10[k]
		if sc >= 1e15 && k > 0 {
			k--
		} else if sc < 1e14 && k < 22 {
			k++
		}
		if k >= 0 && k <= 22 {
			return math.Round(x*l10e2Pot10[k]) / l10e2Pot10[k]
		}
	}
	f, err := strconv.ParseFloat(strconv.FormatFloat(x, 'g', 15, 64), 64)
	if err != nil {
		return x
	}
	return f
}

// l10e2Igual: igualdade numérica do Protheus.
func l10e2Igual(a, b float64) bool {
	return a == b || math.Abs(a-b) < l10e2Tol
}

// l10e2Digitos conta os dígitos da parte inteira de uma representação sem
// sinal ("0.5" tem 0, como no cálculo da largura padrão do Str).
func l10e2Digitos(s string) int {
	if i := strings.IndexByte(s, '.'); i >= 0 {
		s = s[:i]
	}
	if s == "0" {
		return 0
	}
	return len(s)
}

func l10e2Zero(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= '1' && s[i] <= '9' {
			return false
		}
	}
	return true
}

// l10e2TiraMenos remove o "-" de um zero negativo (o Protheus apaga o
// caractere sem recompor o alinhamento).
func l10e2TiraMenos(s string) string {
	if i := strings.IndexByte(s, '-'); i >= 0 && l10e2Zero(s[i+1:]) {
		return s[:i] + s[i+1:]
	}
	return s
}

// l10e2StrPadrao: Str(n) sem tamanho. Largura 14 + dígitos inteiros
// + (decimais+1), no máximo 30; decimais até 8, limitados a 15 dígitos
// significativos no total, sem zeros à direita.
func l10e2StrPadrao(x float64) string {
	if math.IsNaN(x) {
		return "1.#IND"
	}
	if math.IsInf(x, 0) {
		return "0"
	}
	ax := math.Abs(x)
	id := l10e2Digitos(strconv.FormatFloat(math.Floor(ax), 'f', 0, 64))
	d := 8
	if id > 7 {
		d = 15 - id
	}
	var s string
	if d <= 0 {
		s = strconv.FormatFloat(math.Trunc(ax), 'f', 0, 64)
	} else {
		s = strconv.FormatFloat(ax, 'f', d, 64)
		if strings.IndexByte(s, '.') >= 0 {
			s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		}
	}
	// largura: os dígitos inteiros contam com folga de 7.5e-9 relativa
	// (medido: 9999999.99 ocupa 8 dígitos, 9999999.5 ocupa 7)
	larg := 14 + l10e2Digitos(strconv.FormatFloat(math.Floor(ax*(1+7.5e-9)), 'f', 0, 64))
	if i := strings.IndexByte(s, '.'); i >= 0 {
		larg += len(s) - i
	}
	if d <= 0 && ax != math.Trunc(ax) {
		larg++ // medido: 123456789012345.6 ocupa 30 colunas
	}
	if larg > 30 {
		larg = 30
	}
	if x < 0 {
		s = "-" + s
	}
	if len(s) < larg {
		s = strings.Repeat(" ", larg-len(s)) + s
	}
	return l10e2TiraMenos(s)
}

// l10e2StrN: Str(n, tam, dec) com tamanho. dec é o pedido (já truncado e
// com negativo = 0); acima de 8 imprime 8 e encolhe a largura em
// min(dec,15)-8.
func l10e2StrN(x float64, tam, dec int) string {
	if math.IsNaN(x) {
		return "1.#IND"
	}
	if math.IsInf(x, 0) {
		return strings.Repeat("*", tam)
	}
	x = l10e2Num15(x)
	imp, enc := dec, 0
	if dec > 8 {
		imp = 8
		enc = dec
		if enc > 15 {
			enc = 15
		}
		enc -= 8
	}
	larg := tam - enc
	s := strconv.FormatFloat(x, 'f', imp, 64)
	if larg < 1 || len(s) > larg {
		return strings.Repeat("*", tam)
	}
	if len(s) < larg {
		s = strings.Repeat(" ", larg-len(s)) + s
	}
	return l10e2TiraMenos(s)
}

// l10e2ArgStr interpreta (n, [tam], [dec]) de Str/StrZero. defTam é o tamanho
// quando ausente; padrao diz se vale o formato sem tamanho (só Str).
func l10e2ArgsStr(args []advplrt.Value, fn string, strZero bool) (string, error) {
	a0 := l10eDeref(args, 0)
	nv, ok := a0.(*advplrt.NumberValue)
	if !ok {
		if strZero {
			return "", l10eErr("argument #0 error, expected N or F->"+l10eType(a0)+",  function "+fn, 1)
		}
		return "", l10eArgErr(0, "N", a0, fn)
	}
	x := nv.Val
	if len(args) < 2 && !strZero {
		return l10e2StrPadrao(x), nil
	}
	tam := 30
	if len(args) >= 2 {
		a1 := l10eDeref(args, 1)
		switch t := a1.(type) {
		case *advplrt.NumberValue:
			tam = int(math.Trunc(t.Val))
			if tam <= 0 {
				tam = 10
			}
		case *advplrt.NilValue:
			if strZero {
				return "", l10eArgErr(1, "N", a1, fn)
			}
		default:
			return "", l10eArgErr(1, "N", a1, fn)
		}
	}
	dec := 0
	if len(args) >= 3 {
		a2 := l10eDeref(args, 2)
		switch t := a2.(type) {
		case *advplrt.NumberValue:
			dec = int(math.Trunc(t.Val))
			if dec < 0 {
				dec = 0
			}
		case *advplrt.NilValue:
			if strZero {
				return "", l10eArgErr(2, "N", a2, fn)
			}
			dec = 14
		default:
			return "", l10eArgErr(2, "N", a2, fn)
		}
	}
	s := l10e2StrN(x, tam, dec)
	if strZero {
		s = l10e2PreencheZeros(s)
	}
	return s, nil
}

// l10e2PreencheZeros troca os espaços à esquerda por zeros, com o "-" na
// frente.
func l10e2PreencheZeros(s string) string {
	if strings.HasPrefix(s, "*") {
		return s
	}
	t := strings.TrimLeft(s, " ")
	n := len(s) - len(t)
	if strings.HasPrefix(t, "-") {
		return "-" + strings.Repeat("0", n) + t[1:]
	}
	return strings.Repeat("0", n) + t
}

// l10e2CValToChar: texto de um número como o cValToChar.
func l10e2CValToChar(x float64) string {
	return strings.TrimSpace(l10e2StrPadrao(x))
}

// l10e2ArredondaDec arredonda (ou trunca) x em n casas sobre o decimal de 15
// dígitos: Round(1.005,2) = 1.01, NoRound(0.29,2) = 0.29. Com n negativo só
// atua em número não inteiro (medido: Round(1250,-2) = 1250).
func l10e2ArredondaDec(x float64, n int, trunca bool) float64 {
	x = l10e2Num15(x)
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	neg := x < 0
	ax := math.Abs(x)
	if n < 0 && ax == math.Trunc(ax) {
		return x
	}
	s := strconv.FormatFloat(ax, 'f', -1, 64)
	ip, fp := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		ip, fp = s[:i], s[i+1:]
	}
	var manter string
	var prox byte = '0'
	exp := 0
	if n >= 0 {
		if len(fp) <= n {
			return x
		}
		manter = ip + fp[:n]
		prox = fp[n]
		exp = -n
	} else {
		pos := len(ip) + n
		if pos < 0 {
			return 0
		}
		manter = ip[:pos]
		prox = ip[pos]
		exp = -n
	}
	k := new(big.Int)
	if manter != "" {
		k.SetString(manter, 10)
	}
	if !trunca && prox >= '5' {
		k.Add(k, big.NewInt(1))
	}
	r, _ := strconv.ParseFloat(k.String()+"e"+strconv.Itoa(exp), 64)
	if r == 0 {
		return 0
	}
	if neg {
		return -r
	}
	return r
}

// l10e2Val: Val do Protheus. Lê espaços, sinal, dígitos, ponto, expoente
// (1e+2, 12e3x = 12000) e hexadecimal (0x1F). Sem número, 0.
func l10e2Val(s string) float64 {
	s = strings.TrimLeft(s, " \t\r\n")
	if len(s) > 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		f := 0.0
		for _, c := range []byte(s[2:]) {
			var d int
			switch {
			case c >= '0' && c <= '9':
				d = int(c - '0')
			case c >= 'a' && c <= 'f':
				d = int(c-'a') + 10
			case c >= 'A' && c <= 'F':
				d = int(c-'A') + 10
			default:
				return f
			}
			f = f*16 + float64(d)
		}
		return f
	}
	i, dig, ponto := 0, false, false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	for ; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			dig = true
		} else if c == '.' && !ponto {
			ponto = true
		} else {
			break
		}
	}
	if !dig {
		return 0
	}
	fim := i
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		k := j
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k > j {
			fim = k
		}
	}
	f, err := strconv.ParseFloat(strings.Replace(s[:fim], ".e", ".0e", 1), 64)
	if err != nil && !math.IsInf(f, 0) {
		f, _ = strconv.ParseFloat(strings.TrimSuffix(s[:fim], "."), 64)
	}
	if math.IsInf(f, 0) {
		return 0
	}
	return l10e2Num15(f)
}

func l10e2Pad(args []advplrt.Value, fn string, modo byte) (advplrt.Value, error) {
	a0 := l10eDeref(args, 0)
	var s string
	if nv, ok := a0.(*advplrt.NumberValue); ok {
		s = l10e2CValToChar(nv.Val)
	} else {
		s = advplrt.ToString(a0)
	}
	a1 := l10eDeref(args, 1)
	nv, ok := a1.(*advplrt.NumberValue)
	if !ok {
		return advplrt.Nil, l10eArgErr(1, "N", a1, fn)
	}
	tam := int(math.Trunc(nv.Val))
	pad := byte(' ')
	if len(args) >= 3 {
		a2 := l10eDeref(args, 2)
		switch t := a2.(type) {
		case *advplrt.StringValue:
			if t.Val != "" {
				pad = t.Val[0]
			}
		case *advplrt.NilValue:
		default:
			return advplrt.Nil, l10eArgErr(2, "C", a2, fn)
		}
	}
	if tam <= 0 {
		return advplrt.NewString(""), nil
	}
	if len(s) >= tam {
		return advplrt.NewString(s[:tam]), nil
	}
	falta := tam - len(s)
	switch modo {
	case 'L':
		s = strings.Repeat(string(pad), falta) + s
	case 'R':
		s += strings.Repeat(string(pad), falta)
	default:
		e := falta / 2
		s = strings.Repeat(string(pad), e) + s + strings.Repeat(string(pad), falta-e)
	}
	return advplrt.NewString(s), nil
}

func (v *VM) registerLeva10e2Format(n map[string]nativeFn) {
	n["STR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, err := l10e2ArgsStr(args, "str", false)
		return advplrt.NewString(s), err
	}
	n["STRZERO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, err := l10e2ArgsStr(args, "strzero", true)
		return advplrt.NewString(s), err
	}
	if orig := n["CVALTOCHAR"]; orig != nil {
		n["CVALTOCHAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
			switch t := l10eDeref(args, 0).(type) {
			case *advplrt.NumberValue:
				return advplrt.NewString(l10e2CValToChar(t.Val)), nil
			case *advplrt.ArrayValue, *advplrt.CodeBlockValue:
				return advplrt.NewString(""), nil
			}
			return orig(args)
		}
	}
	n["VAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a := l10eDeref(args, 0)
		sv, ok := a.(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "C", a, "val")
		}
		return advplrt.NewNumber(l10e2Val(sv.Val)), nil
	}
	num := func(chave, fn string, f func(float64, []advplrt.Value) (advplrt.Value, error)) {
		n[chave] = func(args []advplrt.Value) (advplrt.Value, error) {
			a := l10eDeref(args, 0)
			nv, ok := a.(*advplrt.NumberValue)
			if !ok {
				return advplrt.Nil, l10eArgErr(0, "N", a, fn)
			}
			return f(nv.Val, args)
		}
	}
	num("INT", "int", func(x float64, _ []advplrt.Value) (advplrt.Value, error) {
		r := math.Trunc(l10e2Num15(x))
		if r == 0 {
			r = 0
		}
		return advplrt.NewNumber(r), nil
	})
	dec := func(chave, fn string, trunca bool) {
		num(chave, fn, func(x float64, args []advplrt.Value) (advplrt.Value, error) {
			d := 0
			if len(args) >= 2 {
				a := l10eDeref(args, 1)
				nv, ok := a.(*advplrt.NumberValue)
				if !ok {
					return advplrt.Nil, l10eArgErr(1, "N", a, fn)
				}
				d = int(math.Trunc(nv.Val))
			}
			return advplrt.NewNumber(l10e2ArredondaDec(x, d, trunca)), nil
		})
	}
	dec("ROUND", "round", false)
	dec("NOROUND", "__noround", true)
	n["PADL"] = func(args []advplrt.Value) (advplrt.Value, error) { return l10e2Pad(args, "padl", 'L') }
	n["PADR"] = func(args []advplrt.Value) (advplrt.Value, error) { return l10e2Pad(args, "padr", 'R') }
	n["PADC"] = func(args []advplrt.Value) (advplrt.Value, error) { return l10e2Pad(args, "padc", 'C') }
	n["MOD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, b := advplrt.ToFloat(getArg(args, 0)), advplrt.ToFloat(getArg(args, 1))
		if b == 0 {
			return advplrt.Nil, l10eErr("Division by zero", 0)
		}
		return advplrt.NewNumber(l10e2Resto(a, b)), nil
	}
	n["SQRT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x := advplrt.ToFloat(getArg(args, 0))
		if x < 0 {
			return advplrt.NewNumber(0), nil
		}
		return advplrt.NewNumber(math.Sqrt(x)), nil
	}
	if orig := n["TRANSFORM"]; orig != nil {
		n["TRANSFORM"] = func(args []advplrt.Value) (advplrt.Value, error) {
			a1 := l10eDeref(args, 1)
			mv, ok := a1.(*advplrt.StringValue)
			if !ok {
				return advplrt.Nil, l10eArgErr(1, "C", a1, "transform")
			}
			switch t := l10eDeref(args, 0).(type) {
			case *advplrt.NumberValue:
				return advplrt.NewString(l10e2TransNum(t.Val, mv.Val)), nil
			case *advplrt.StringValue:
				return advplrt.NewString(l10e2TransTxt(t.Val, mv.Val)), nil
			case *advplrt.BoolValue:
				if t.Val {
					return advplrt.NewString(".T."), nil
				}
				return advplrt.NewString(".F."), nil
			}
			return orig(args)
		}
	}
}

// l10e2Resto: a % b do Protheus (fmod sobre os 15 dígitos; resto igual ao
// divisor vale 0).
func l10e2Resto(a, b float64) float64 {
	r := l10e2Num15(math.Mod(a, b))
	if math.Abs(math.Abs(r)-math.Abs(b)) < 1e-12*math.Abs(b) {
		return 0
	}
	return r
}
