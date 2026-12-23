package vm

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Leva 10, frente E3: funções de texto medidas no AppServer 7.00.210324P
// (Docker P12, 23/12/2026). Cada regra abaixo saiu das medições; o que não
// foi medido está dito no comentário.

// l10e3Bytes: os bytes Latin-1 de s. Chr(n>127) no X-Polio gera UTF-8;
// texto binário (FRead, Encript) já vem em bytes crus.
func l10e3Bytes(s string) []byte {
	if !utf8.ValidString(s) {
		return []byte(s)
	}
	out := make([]byte, 0, len(s))
	for _, r := range s {
		if r > 255 {
			return []byte(s)
		}
		out = append(out, byte(r))
	}
	return out
}

func l10e3Str(args []advplrt.Value, i int) (string, bool) {
	s, ok := l10eDeref(args, i).(*advplrt.StringValue)
	if !ok {
		return "", false
	}
	return s.Val, true
}

var l10e3ErrLen = func() error { return l10eErr("argument error in function Len()", 1) }

func l10e3Mismatch(op string) error { return l10eErr("type mismatch on "+op+" ", 33) }

// Tabela do Encript: alfabeto dos bytes 32..251 permutado (medido byte a byte).
var l10e3EncTab = func() []byte {
	h := "3d63882a6f208d31c97e414b69784edc952ff54050708a27a94762d0bfe4a049658335aad38b24587bf8b4905e8238b766813b77a14354c44fd68f2325f29834b6dd33e9a4f7614ce848f9642be39f3f5551cf86ee2c37c27556bb6c849732af59adb8687c45b59630e526e29d9353c621739c67f6b25f99ab8c6ecb5b7f74b0a74de13ac3a8d18928872e76c579e644b15d9e3e36ca8029bd5ace85da2dcdd2f45c22f13957b97a4af0ac6b723c6d46d9aeb360df7d94e7a29a8ea552d8ba6ad7c1d5eaeba392edd4befbf371e09b91bcccc042c7efc8ecfadba6de"
	b := make([]byte, len(h)/2)
	for i := range b {
		x, _ := strconv.ParseUint(h[2*i:2*i+2], 16, 8)
		b[i] = byte(x)
	}
	return b
}()

func l10e3Encript(in []byte, cifra bool) []byte {
	out := make([]byte, len(in))
	for i, c := range in {
		if cifra {
			t := int(c) - 32 + i%220
			if t < 0 {
				t += 221
			}
			for t > 219 {
				t -= 220
			}
			out[i] = l10e3EncTab[t]
			continue
		}
		idx := -1
		for k, x := range l10e3EncTab {
			if x == c {
				idx = k
				break
			}
		}
		d := idx - i%220 + 32
		if d < 1 {
			d += 220
		}
		out[i] = byte(d)
	}
	return out
}

// l10e3HexDig: dígito do HexEncript/UrlDecode (asc-48 até '9', senão asc-55).
func l10e3HexDig(c byte) int {
	if c <= '9' {
		return int(c) - 48
	}
	return int(c) - 55
}

func l10e3HexDecode(s string) []byte {
	var out []byte
	for i := 0; i < len(s); {
		n := 0
		if s[i] >= '0' && s[i] <= '9' {
			n = int(s[i] - '0')
		}
		v := 0
		for k := 1; k <= n; k++ {
			d := 0
			if i+k < len(s) {
				d = l10e3HexDig(s[i+k])
			}
			v = v*16 + d
		}
		switch {
		case v < 0: // medido: dígito abaixo de '0' dá Chr(1)
			out = append(out, 1)
		case v <= 255:
			out = append(out, byte(v))
		}
		i += n + 1
	}
	return out
}

// l10e3Soma1Old: o Soma1 antigo (medido; ver o relatório da frente E3).
func l10e3Soma1Old(s string, minus bool) string {
	if s == "" {
		return "0000000001"
	}
	k := len(s)
	t := strings.TrimRight(s, " ")
	if t == "" {
		t = strings.Repeat("0", k)
	}
	return padR(l10e3Soma1Inc(t, minus, k > len(t), true), k)
}

func l10e3SoDigitos(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}

func l10e3TemLetra(s string) bool {
	for i := 0; i < len(s); i++ {
		if c := s[i] | 0x20; c >= 'a' && c <= 'z' {
			return true
		}
	}
	return false
}

func l10e3Soma1Inc(t string, minus, cresce, topo bool) string {
	if l10e3SoDigitos(t) {
		b := []byte(t)
		i := len(b) - 1
		for ; i >= 0 && b[i] == '9'; i-- {
			b[i] = '0'
		}
		if i >= 0 {
			b[i]++
			return string(b)
		}
		if cresce {
			return "1" + string(b)
		}
		return "A" + string(b[1:])
	}
	pre, c := t[:len(t)-1], t[len(t)-1]
	vai := false
	switch {
	case c == '9' && (l10e3TemLetra(pre) || pre == ""):
		c = 'A'
	case c == '9':
		c, vai = '0', true
	case c == 'Z' && minus:
		c = 'a'
	case c == 'Z':
		c, vai = '0', true
	case c == 'z' && pre == "" && topo:
		return "*"
	case c == 'z':
		c, vai = '0', true
	case pre == "" && topo && !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'):
		return "*"
	default:
		c++
	}
	if vai && pre != "" {
		pre = l10e3Soma1Inc(pre, minus, false, false)
	}
	return pre + string(c)
}

const l10e3Dig36 = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// l10e3DecodSoma1: posição de s na sequência do Soma1 novo (só dígitos;
// depois 9..9[A-Z]...; até [A-Z][0-Z]...). Fora do padrão vale Val().
func l10e3DecodSoma1(s string) float64 {
	if l10e3SoDigitos(s) {
		return valPrefixo(s)
	}
	L := len(s)
	j := 0
	for j < L && s[j] == '9' {
		j++
	}
	if j >= L || s[j] < 'A' || s[j] > 'Z' {
		return valPrefixo(s)
	}
	off := math.Pow(10, float64(L))
	for jj := L - 1; jj > j; jj-- {
		off += 26 * math.Pow(36, float64(L-1-jj))
	}
	resto := L - j - 1
	val := float64(s[j]-'A') * math.Pow(36, float64(resto))
	for _, c := range []byte(s[j+1:]) {
		resto--
		val += float64(strings.IndexByte(l10e3Dig36, c)) * math.Pow(36, float64(resto))
	}
	return off + val
}

// l10e3FormatStr: FormatStr(cFmt, x). Cada valor troca o primeiro %c/%n/%l
// do seu tipo. Se antes do marcador houver outro "%", o Protheus estraga a
// saída: some o 1º "%", some o último caractere e x/n logo após "%" viram
// espaço (todos os casos medidos seguem essa regra).
func (v *VM) l10e3FormatStr(f string, x advplrt.Value) (string, error) {
	vals := []advplrt.Value{x}
	if a, ok := x.(*advplrt.ArrayValue); ok {
		vals = a.Elements
	}
	for _, val := range vals {
		val = advplrt.Deref(val)
		var marc, txt string
		switch y := val.(type) {
		case *advplrt.StringValue:
			marc, txt = "%c", y.Val
		case *advplrt.NumberValue:
			s, err := v.callNat("STR", y)
			if err != nil {
				return "", err
			}
			marc, txt = "%n", advplrt.ToString(s)
		case *advplrt.BoolValue:
			if strings.Contains(f, "%l") {
				return advplrt.ToString(y), nil
			}
			continue
		default:
			continue
		}
		p := strings.Index(f, marc)
		if p < 0 {
			continue
		}
		if q := strings.Index(f, "%"); q < p {
			b := []byte(f[:q] + f[q+1:len(f)-1])
			for i := q; i < len(b); i++ {
				if (b[i] == 'x' || b[i] == 'n') && (i == q || b[i-1] == '%') {
					b[i] = ' '
				}
			}
			return string(b), nil
		}
		f = f[:p] + txt + f[p+2:]
	}
	return f, nil
}

// l10e3IwLenNum: dígitos da parte inteira (se > 0) + tamanho da parte
// fracionária com 8 casas (".45"). Negativo inteiro 0; negativo com fração 13.
func l10e3IwLenNum(n float64) float64 {
	i := math.Trunc(n)
	fr := math.Round((n-i)*1e8) / 1e8
	if n < 0 {
		if fr != 0 {
			return 13
		}
		return 0
	}
	t := 0
	if i > 0 {
		t = len(strconv.FormatFloat(i, 'f', 0, 64))
	}
	if fr != 0 {
		t += len(strconv.FormatFloat(fr, 'f', -1, 64)) - 1
	}
	return float64(t)
}

// l10e3NToC: NToC(n, nBase, nTam). Dígitos 0-9A-Z; índice negativo conta do fim.
func l10e3NToC(n, base float64) string {
	dig := func(x float64) string {
		// SubStr(cDig, x+1, 1): início negativo conta do fim; 0 vale 1.
		i := int(x) // 0-based de SubStr(cDig, x+1, 1)
		if i == -1 {
			i = 0
		} else if i < -1 {
			i += 37
		}
		if i < 0 || i > 35 {
			return ""
		}
		return l10e3Dig36[i : i+1]
	}
	s := ""
	for n >= base {
		s = dig(math.Mod(n, base)) + s
		n = math.Trunc(n / base)
	}
	return dig(n) + s
}

// l10e3UrlDecode: %XX com os dígitos do HexEncript; valor fora de 0..255
// some; "+" fica.
func l10e3UrlDecode(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		if s[i] != '%' {
			out = append(out, s[i])
			continue
		}
		h := strings.ToUpper(s[i+1 : min(i+3, len(s))])
		v := 0
		for k := 0; k < len(h); k++ {
			v = v*16 + l10e3HexDig(h[k])
		}
		if len(h) > 0 && v >= 0 && v <= 255 {
			out = append(out, byte(v))
		}
		i += len(h)
	}
	return string(out)
}

// __PV2Str/__GV2Str: serialização binária. int32 com a quantidade, cada
// valor com tipo + conteúdo, e um 0 no fim (medido).
func l10e3PV(b []byte, x advplrt.Value) []byte {
	f64 := func(f float64) []byte {
		var t [8]byte
		binary.LittleEndian.PutUint64(t[:], math.Float64bits(f))
		return t[:]
	}
	i32 := func(n int) []byte {
		var t [4]byte
		binary.LittleEndian.PutUint32(t[:], uint32(n))
		return t[:]
	}
	switch y := advplrt.Deref(x).(type) {
	case *advplrt.StringValue:
		b = append(append(append(b, 'C'), y.Val...), 0)
	case *advplrt.NumberValue:
		b = append(append(b, 'N'), f64(y.Val)...)
	case *advplrt.BoolValue:
		l := byte(0)
		if y.Val {
			l = 1
		}
		b = append(b, 'L', l)
	case *advplrt.DateValue:
		d := 0.0
		if !y.Val.IsZero() {
			d = math.Round(y.Val.Sub(time.Date(1899, 12, 30, 0, 0, 0, 0, y.Val.Location())).Hours() / 24)
		}
		b = append(append(b, 'D'), f64(d)...)
	case *advplrt.ArrayValue:
		b = append(append(b, 'A'), i32(len(y.Elements))...)
		for _, e := range y.Elements {
			b = l10e3PV(b, e)
		}
	case *advplrt.CodeBlockValue:
		b = append(b, 'B')
	case *advplrt.ObjectValue:
		// ponytail: só o JsonObject vazio foi medido; o conteúdo não vai.
		js := "{}"
		_ = y
		b = append(append(append(b, 'J'), i32(len(js))...), js...)
	default:
		b = append(b, 'U')
	}
	return b
}

type l10e3Leitor struct {
	b   []byte
	p   int
	err bool
}

func (r *l10e3Leitor) n(k int) []byte {
	if r.p+k > len(r.b) {
		r.err = true
		r.p = len(r.b)
		return make([]byte, k)
	}
	x := r.b[r.p : r.p+k]
	r.p += k
	return x
}

func (r *l10e3Leitor) valor() advplrt.Value {
	t := r.n(1)[0]
	switch t {
	case 'C':
		i := r.p
		for i < len(r.b) && r.b[i] != 0 {
			i++
		}
		s := string(r.b[r.p:i])
		r.p = min(i+1, len(r.b))
		return advplrt.NewString(s)
	case 'N':
		return advplrt.NewNumber(math.Float64frombits(binary.LittleEndian.Uint64(r.n(8))))
	case 'L':
		return advplrt.NewBool(r.n(1)[0] != 0)
	case 'D':
		d := math.Float64frombits(binary.LittleEndian.Uint64(r.n(8)))
		if d == 0 {
			return advplrt.NewDate(time.Time{})
		}
		return advplrt.NewDate(time.Date(1899, 12, 30, 0, 0, 0, 0, time.Local).AddDate(0, 0, int(d)))
	case 'A':
		k := int(binary.LittleEndian.Uint32(r.n(4)))
		el := []advplrt.Value{}
		for i := 0; i < k && !r.err; i++ {
			el = append(el, r.valor())
		}
		return advplrt.NewArray(el)
	case 'J':
		k := int(binary.LittleEndian.Uint32(r.n(4)))
		return advplrt.NewString(string(r.n(k)))
	case 'U', 'B':
		return advplrt.Nil
	}
	r.err = true
	return advplrt.Nil
}

func (v *VM) registerLeva10e3Texto(n map[string]nativeFn) {
	str := func(s string) (advplrt.Value, error) { return advplrt.NewString(s), nil }
	num := func(f float64) (advplrt.Value, error) { return advplrt.NewNumber(f), nil }

	// Encript(c, nModo): 0 cifra; qualquer outro número ou Nil decifra.
	n["ENCRIPT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		m := l10eDeref(args, 1)
		if _, isN := m.(*advplrt.NumberValue); !isN && !advplrt.IsNil(m) {
			return advplrt.Nil, l10e3Mismatch("compare")
		}
		return str(string(l10e3Encript(l10e3Bytes(s), !advplrt.IsNil(m) && advplrt.ToFloat(m) == 0)))
	}
	// HexEncript(c, n): 0 cifra (Len do hex + hex), 1 decifra, outro "".
	n["HEXENCRIPT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		m := l10eDeref(args, 1)
		if _, isN := m.(*advplrt.NumberValue); !isN && !advplrt.IsNil(m) {
			return advplrt.Nil, l10e3Mismatch("compare")
		}
		switch {
		case advplrt.IsNil(m):
			return str("")
		case advplrt.ToFloat(m) == 0:
			var b strings.Builder
			for _, c := range l10e3Bytes(s) {
				h := ""
				if c > 0 {
					h = strings.ToUpper(strconv.FormatInt(int64(c), 16))
				}
				b.WriteString(strconv.Itoa(len(h)) + h)
			}
			return str(b.String())
		case advplrt.ToFloat(m) == 1:
			return str(string(l10e3HexDecode(s)))
		}
		return str("")
	}
	// PoliEncript(c, cChave, n): 0 soma a chave (-1, volta em 255); outro subtrai.
	n["POLIENCRIPT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		k, ok := l10e3Str(args, 1)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		m := l10eDeref(args, 2)
		if _, isN := m.(*advplrt.NumberValue); !isN && !advplrt.IsNil(m) {
			return advplrt.Nil, l10e3Mismatch("compare")
		}
		if s == "" {
			return str("")
		}
		kb := l10e3Bytes(k)
		if len(kb) == 0 {
			return advplrt.Nil, l10eErr("array out of bounds [1] of [0] ", 2)
		}
		cifra := !advplrt.IsNil(m) && advplrt.ToFloat(m) == 0
		in := l10e3Bytes(s)
		out := make([]byte, len(in))
		for i, c := range in {
			kk := int(kb[i%len(kb)])
			e := int(c) - kk + 1
			if cifra {
				e = int(c) + kk - 1
			}
			if cifra && e > 255 {
				e -= 255
			} else if !cifra && e < 1 {
				e += 255
			}
			out[i] = byte(e)
		}
		return str(string(out))
	}
	// Aleatorio(nMax, nSemente): Int(r*(nMax+1)); r muda com a semente e o
	// horário (medido: não dá para reproduzir a série do Protheus).
	n["ALEATORIO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		mx, ok1 := l10eDeref(args, 0).(*advplrt.NumberValue)
		_, ok2 := l10eDeref(args, 1).(*advplrt.NumberValue)
		if !ok1 || !ok2 {
			return advplrt.Nil, l10e3Mismatch("+")
		}
		if mx.Val <= 0 {
			return num(0)
		}
		return num(math.Trunc(rand.Float64() * (math.Trunc(mx.Val) + 1)))
	}
	// ArrayToStr(a): os elementos caractere separados por ";".
	n["ARRAYTOSTR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l10eDeref(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return str("")
		}
		var b strings.Builder
		for i, e := range a.Elements {
			if s, ok := advplrt.Deref(e).(*advplrt.StringValue); ok {
				b.WriteString(s.Val)
				if i < len(a.Elements)-1 {
					b.WriteString(";")
				}
			}
		}
		return str(b.String())
	}
	// ArrToJson({{k, v}...}): {"k": "v","n": Str(n)}; aspas não escapadas.
	n["ARRTOJSON"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l10eDeref(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		parts := []string{}
		for _, e := range a.Elements {
			p, ok := advplrt.Deref(e).(*advplrt.ArrayValue)
			if !ok {
				return advplrt.Nil, l10eErr("variable is not array - Type ["+l10eType(e)+"]", 33)
			}
			if len(p.Elements) < 2 {
				return advplrt.Nil, l10eErr(fmt.Sprintf("array out of bounds ( 2 of %d ) ", len(p.Elements)), 2)
			}
			k, ok := advplrt.Deref(p.Elements[0]).(*advplrt.StringValue)
			if !ok {
				return advplrt.Nil, l10eArgErr(0, "C", p.Elements[0], "lower")
			}
			var val string
			switch y := advplrt.Deref(p.Elements[1]).(type) {
			case *advplrt.StringValue:
				val = `"` + y.Val + `"`
			case *advplrt.NumberValue:
				s, err := v.callNat("STR", y)
				if err != nil {
					return advplrt.Nil, err
				}
				val = advplrt.ToString(s)
			default:
				return advplrt.Nil, l10eArgErr(0, "N", y, "str")
			}
			parts = append(parts, `"`+strings.ToLower(k.Val)+`": `+val)
		}
		return str("{" + strings.Join(parts, ",") + "}")
	}
	// AsString(x): texto de qualquer valor; bloco é avaliado.
	var asString func(x advplrt.Value) (string, error)
	asString = func(x advplrt.Value) (string, error) {
		switch y := advplrt.Deref(x).(type) {
		case *advplrt.ArrayValue:
			p := make([]string, len(y.Elements))
			for i, e := range y.Elements {
				s, err := asString(e)
				if err != nil {
					return "", err
				}
				p[i] = s
			}
			return "{" + strings.Join(p, ",") + "}", nil
		case *advplrt.NumberValue:
			return strconv.FormatFloat(l10eRound(y.Val, 8), 'f', -1, 64), nil
		case *advplrt.DateValue:
			r, err := v.callNat("DTOC", y)
			return advplrt.ToString(r), err
		case *advplrt.BoolValue:
			return advplrt.ToString(y), nil
		case *advplrt.StringValue:
			return y.Val, nil
		case *advplrt.CodeBlockValue:
			r, err := v.callBlockSync(y)
			if err != nil {
				return "", err
			}
			return asString(r)
		}
		return "", nil
	}
	n["ASSTRING"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, err := asString(getArg(args, 0))
		if err != nil {
			return advplrt.Nil, err
		}
		return str(s)
	}
	// DecodSoma1(c): posição na sequência do Soma1; exige cFilAnt.
	n["DECODSOMA1"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := v.dynEnv["CFILANT"]; !ok {
			return advplrt.Nil, l10eErr("variable does not exist CFILANT", 14)
		}
		s, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		return num(l10e3DecodSoma1(s))
	}
	n["SOMA1OLD"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		return str(l10e3Soma1Old(s, advplrt.ToBool(l10eDeref(args, 2))))
	}
	n["SOMAVAL1"] = func(args []advplrt.Value) (advplrt.Value, error) { return num(0) }
	macro := func(args []advplrt.Value, fn string) (advplrt.Value, error) {
		s, ok := l10e3Str(args, 0)
		if !ok {
			if fn != "" {
				return advplrt.Nil, l10eArgErr(0, "C", getArg(args, 0), fn)
			}
			return advplrt.Nil, l10eErr("invalid expression type on macro", 33)
		}
		if strings.TrimSpace(s) == "" {
			return advplrt.Nil, nil
		}
		r, err := v.evalMacroString(s)
		if _, isErr := err.(*advplrt.ErrorValue); err != nil && !isErr {
			return advplrt.Nil, l10eErr("invalid macro source (SSYacc0105e: Error token failed, no valid token):("+s+")", 55)
		}
		return r, err
	}
	n["EVALMACRO"] = func(args []advplrt.Value) (advplrt.Value, error) { return macro(args, "") }
	n["__EXECMACRO"] = func(args []advplrt.Value) (advplrt.Value, error) { return macro(args, "__ExecMacro") }
	n["FORMATSTR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		f, ok := l10e3Str(args, 0)
		if !ok {
			if advplrt.IsNil(l10eDeref(args, 0)) {
				return advplrt.Nil, nil
			}
			return advplrt.Nil, l10eArgErr(1, "C", getArg(args, 0), "at")
		}
		s, err := v.l10e3FormatStr(f, l10eDeref(args, 1))
		if err != nil {
			return advplrt.Nil, err
		}
		return str(s)
	}
	// GetValType(cTipo[, nTam]): valor vazio do tipo.
	n["GETVALTYPE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := l10e3Str(args, 0)
		if !ok {
			return l10e3Vazio(l10eType(l10eDeref(args, 0)), 0), nil
		}
		return l10e3Vazio(strings.ToUpper(t), int(optNum(args, 1, 0))), nil
	}
	n["INCREMENTAL"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x, ok := v.dynEnv["NSEQ"]
		if !ok {
			return advplrt.Nil, l10eErr("variable does not exist NSEQ", 14)
		}
		// medido: {Incremental(), nSeq} = {2, 1}; não grava nSeq
		return advplrt.NewNumber(advplrt.ToFloat(x) + 1), nil
	}
	n["ISNUMDOT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		return advplrt.NewBool(s != "" && strings.Trim(s, "0123456789.") == ""), nil
	}
	n["IWLENNUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x, ok := l10eDeref(args, 0).(*advplrt.NumberValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "N", getArg(args, 0), "int")
		}
		return num(l10e3IwLenNum(x.Val))
	}
	// NToC(n, nBase, nTam[, cPad]): cPad é ignorado (medido); tam corta à direita.
	n["NTOC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		b := l10eDeref(args, 1)
		switch b.(type) {
		case *advplrt.NumberValue:
		case *advplrt.StringValue:
			return advplrt.Nil, l10e3Mismatch("compare")
		default:
			return advplrt.Nil, l10eArgErr(0, "N", b, "str")
		}
		base := advplrt.ToFloat(b)
		if base < 2 || base > 36 {
			return advplrt.Nil, l10eErr(fmt.Sprintf("[APWEXERR_0027] INVALID NTOC BASE [%3s]", strconv.FormatFloat(math.Round(base), 'f', 0, 64)), 56)
		}
		s := l10e3NToC(advplrt.ToFloat(l10eDeref(args, 0)), base)
		if t, ok := l10eDeref(args, 2).(*advplrt.NumberValue); ok && t.Val > 0 {
			k := int(t.Val)
			if len(s) < k {
				s = strings.Repeat("0", k-len(s)) + s
			} else {
				s = s[len(s)-k:]
			}
		}
		return str(s)
	}
	n["RECC"] = func(args []advplrt.Value) (advplrt.Value, error) { return v.callNat("RECCOUNT") }
	// RetExecBlock(cPE, aParms, cTipo, xPadrao): resultado do U_ se o tipo
	// bate; senão xPadrao. Sem cTipo: Nil.
	n["RETEXECBLOCK"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, ok, err := v.execBlock(getArgString(args, 0, ""), getArg(args, 1))
		if err != nil {
			return advplrt.Nil, err
		}
		if !ok {
			return l10eDeref(args, 3), nil
		}
		t, isC := l10e3Str(args, 2)
		if !isC {
			return advplrt.Nil, nil
		}
		if l10eType(r) == strings.ToUpper(t) {
			return r, nil
		}
		return l10eDeref(args, 3), nil
	}
	n["UNIQUEKEY"] = func(args []advplrt.Value) (advplrt.Value, error) { return advplrt.True, nil }
	n["UPCASE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, ok := l10e3Str(args, 0); !ok {
			return advplrt.Nil, l10eArgErr(0, "C", getArg(args, 0), "upper")
		}
		return v.callNat("UPPER", l10eDeref(args, 0))
	}
	n["URLDECODE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "C", getArg(args, 0), "left")
		}
		return str(l10e3UrlDecode(s))
	}
	n["__PV2STR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], uint32(len(args)))
		out := b[:]
		for _, a := range args {
			out = l10e3PV(out, a)
		}
		return str(string(append(out, 0)))
	}
	// __GV2Str(cBuf, @x1, @x2...): devolve .T. e grava os valores por
	// referência; buffer inválido derruba o Protheus (aqui: erro).
	n["__GV2STR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "C", getArg(args, 0), "__GV2STR")
		}
		r := &l10e3Leitor{b: []byte(s)}
		k := int(binary.LittleEndian.Uint32(r.n(4)))
		vals := []advplrt.Value{}
		for i := 0; i < k && !r.err; i++ {
			vals = append(vals, r.valor())
		}
		if r.err {
			return advplrt.Nil, l10eErr("Invalid ReadMSInt", 1)
		}
		for i, x := range vals {
			v.gravaRefArg(i+1, x)
		}
		return advplrt.True, nil
	}
	n["QRYARRAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		q, ok := l10e3Str(args, 0)
		if !ok {
			return advplrt.Nil, l10e3ErrLen()
		}
		return v.l10e3QryArray(strings.ToUpper(q)) // medido: 'a' volta 'A'
	}
	// MsWrite(nHandle, cTexto): só em handle de MSOpenPort.
	n["MSWRITE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		h, ok := l10eDeref(args, 0).(*advplrt.NumberValue)
		if !ok && !advplrt.IsNil(l10eDeref(args, 0)) {
			return advplrt.Nil, l10eArgErr(0, "N", l10eDeref(args, 0), "str")
		}
		if !ok {
			return advplrt.Nil, l10eErr("array out of bounds [1] of [0] ", 2)
		}
		if _, ok := v.fileHandles[int(h.Val)]; !ok {
			return advplrt.Nil, l10eErr("array out of bounds [1] of [0] ", 2)
		}
		r, err := v.callNat("FWRITE", h, advplrt.NewString(getArgString(args, 1, "")))
		if err != nil {
			return advplrt.Nil, err
		}
		return advplrt.NewBool(advplrt.ToFloat(r) >= 0), nil
	}
	v.registerLeva10e3Sql(n)
}

// l10e3Vazio: valor vazio do tipo (GetValType).
func l10e3Vazio(t string, tam int) advplrt.Value {
	switch t {
	case "C":
		return advplrt.NewString(strings.Repeat(" ", max(tam, 0)))
	case "M":
		return advplrt.NewString("")
	case "N":
		return advplrt.NewNumber(0)
	case "D":
		return advplrt.NewDate(time.Time{})
	case "L":
		return advplrt.False
	case "A":
		return advplrt.NewArray([]advplrt.Value{})
	}
	return advplrt.Nil
}

// l10e3QryArray: {{campos da linha}...}, na ordem das colunas.
func (v *VM) l10e3QryArray(q string) (advplrt.Value, error) {
	alias := fmt.Sprintf("XQA%d", time.Now().UnixNano()%1000000)
	ant, _ := v.callNat("SELECT")
	if _, err := v.callNat("MPSYSOPENQUERY", advplrt.NewString(q), advplrt.NewString(alias)); err != nil {
		return advplrt.Nil, err
	}
	defer func() {
		_, _ = v.callNat("DBCLOSEAREA")
		_, _ = v.callNat("DBSELECTAREA", ant)
	}()
	rows := []advplrt.Value{}
	nf, _ := v.callNat("FCOUNT")
	for i := 0; i < 1<<24; i++ {
		e, err := v.callNat("EOF")
		if err != nil || advplrt.ToBool(e) {
			break
		}
		lin := make([]advplrt.Value, int(advplrt.ToFloat(nf)))
		for k := range lin {
			lin[k], _ = v.callNat("FIELDGET", advplrt.NewNumber(float64(k+1)))
		}
		rows = append(rows, advplrt.NewArray(lin))
		if _, err := v.callNat("DBSKIP"); err != nil {
			return advplrt.Nil, err
		}
	}
	return advplrt.NewArray(rows), nil
}
