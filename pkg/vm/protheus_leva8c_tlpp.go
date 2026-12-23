package vm

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// registerLeva8cNatives: núcleo tlpp.* que faltava (tlpp.ffunc, tlpp.call,
// classe tlpp.regex.Regex e asserts do ProBat), pela documentação oficial
// (TDN tlpp.ffunc()/tlpp.call(), Classe Regex, PROBAT "d - Asserts").
func (v *VM) registerLeva8cNatives(n map[string]nativeFn) {
	// tlpp.ffunc(cFunction, [lAdvPLCompat]) -> lFound. Sem lAdvPLCompat o
	// nome vale inteiro (TLPP); com .T., também pelos 10 primeiros
	// caracteres, como num fonte AdvPL.
	n["TLPP.FFUNC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		nome := strings.TrimSpace(getArgString(args, 0, ""))
		if nome == "" {
			return advplrt.False, nil
		}
		if _, ok := v.nomeNativo(nome); ok {
			return advplrt.True, nil
		}
		if _, ok := v.bc.ResolveFuncExato(nome); ok {
			return advplrt.True, nil
		}
		if advplrt.ToBool(getArg(args, 1)) {
			if _, ok := v.bc.ResolveFunc(nome); ok {
				return advplrt.True, nil
			}
			if _, ok := v.nomeNativo10(nome); ok {
				return advplrt.True, nil
			}
		}
		return advplrt.False, nil
	}
	n["TLPP.CALL"] = v.l8cTlppCall

	n["TLPP.REGEX.REGEX"] = func([]advplrt.Value) (advplrt.Value, error) { return newL8cRegex(), nil }
	// Com `using namespace tlpp.regex` o fonte chama Regex() sem qualificar.
	n["REGEX"] = n["TLPP.REGEX.REGEX"]

	v.registerL8cProbat(n)
}

// l8cTlppCall: tlpp.call(cFunction, [xParms...]). cFunction é o nome ou a
// chamada inteira em texto ("f(7, 'ABC')"); com parâmetros extras, eles
// vencem os do texto. Parâmetros @ chegam por referência.
func (v *VM) l8cTlppCall(args []advplrt.Value) (advplrt.Value, error) {
	texto := strings.TrimSpace(getArgString(args, 0, ""))
	nome := texto
	if i := strings.Index(texto, "("); i >= 0 {
		nome = strings.TrimSpace(texto[:i])
		if len(args) < 2 {
			return v.evalMacroString(texto)
		}
	}
	extras := make([]advplrt.Value, 0, len(args))
	for i := 1; i < len(args); i++ {
		if i < len(v.refArgs) && v.refArgs[i] != nil {
			extras = append(extras, v.refArgs[i])
		} else {
			extras = append(extras, args[i])
		}
	}
	if _, ok := v.bc.ResolveFunc(nome); ok {
		return v.callFuncSync(nome, extras...)
	}
	if up, ok := v.nomeNativo(nome); ok {
		for i, a := range extras {
			extras[i] = advplrt.Deref(a)
		}
		return v.natives[up].Fn(extras)
	}
	return advplrt.Nil, advplrt.NewError("InterFunctionCall: cannot find function " + strings.ToUpper(nome) + " in AppMap")
}

// ---------------------------------------------------------------- Regex

// l8cRegex é o estado da classe tlpp.regex.Regex. O motor é o regexp do
// Go (RE2): sem retrovisores (\1) nem lookaround.
type l8cRegex struct {
	pattern   string
	re        *regexp.Regexp
	sensitive bool
	multiline bool
	lastErr   string
	lastText  string
}

func newL8cRegex() *advplrt.ObjectValue {
	obj := advplrt.NewObject("Regex", nil)
	obj.Native = &l8cRegex{sensitive: true}
	return obj
}

func (r *l8cRegex) compila() bool {
	flags := ""
	if !r.sensitive {
		flags += "i"
	}
	if r.multiline {
		flags += "m"
	}
	src := r.pattern
	if flags != "" {
		src = "(?" + flags + ")" + src
	}
	re, err := regexp.Compile(src)
	if err != nil {
		r.re, r.lastErr = nil, err.Error()
		return false
	}
	r.re, r.lastErr = re, ""
	return true
}

// texto valida o argumento de texto: não-string registra erro (TDN
// getError: fullMatch(123) devolve .F.).
func (r *l8cRegex) texto(args []advplrt.Value, i int) (string, bool) {
	if r.re == nil {
		if r.lastErr == "" {
			r.lastErr = "invalid regular expression"
		}
		return "", false
	}
	s, ok := getArg(args, i).(*advplrt.StringValue)
	if !ok {
		r.lastErr = "invalid parameter: expected character"
		return "", false
	}
	r.lastText = s.Val
	return s.Val, true
}

// trocas devolve os índices dos casamentos a alterar: os n primeiros (ou
// os n últimos com reverso).
func trocas(todos [][]int, n int, reverso bool) [][]int {
	if n < 1 {
		n = 1
	}
	if n > len(todos) {
		n = len(todos)
	}
	if reverso {
		return todos[len(todos)-n:]
	}
	return todos[:n]
}

// aplica monta o texto trocando cada casamento escolhido por f(casamento).
func aplica(s string, locs [][]int, f func(m string) string) string {
	var sb strings.Builder
	ini := 0
	for _, l := range locs {
		sb.WriteString(s[ini:l[0]])
		sb.WriteString(f(s[l[0]:l[1]]))
		ini = l[1]
	}
	sb.WriteString(s[ini:])
	return sb.String()
}

var (
	l8cReCPF   = regexp.MustCompile(`^\d{3}\.?\d{3}\.?\d{3}-?\d{2}$`)
	l8cReCNPJ  = regexp.MustCompile(`^\d{2}\.?\d{3}\.?\d{3}/?\d{4}-?\d{2}$`)
	l8cReEmail = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
	// Padrão do TDN (Regex:isPhone), com o DDD entre parênteses
	// balanceados: o exemplo do TDN dá .F. para "11) 99999-9999".
	l8cRePhone = regexp.MustCompile(`^(?:(?:\+|00)?(55)\s?)?(?:(?:\(([1-9][0-9])\)|([1-9][0-9]))\s?)?(?:((?:9\d|[2-9])\d{3})-?(\d{4}))$`)
)

func (r *l8cRegex) NativeCallMethod(v *VM, obj *advplrt.ObjectValue, method string, args []advplrt.Value) (advplrt.Value, error) {
	b := advplrt.NewBool
	estatico := func(re *regexp.Regexp) (advplrt.Value, error) {
		s, ok := getArg(args, 0).(*advplrt.StringValue)
		return b(ok && re.MatchString(s.Val)), nil
	}
	// altera reescreve o texto do 1º parâmetro (por referência).
	altera := func(n int, reverso bool, f func(string) string) (advplrt.Value, error) {
		s, ok := r.texto(args, 0)
		if !ok {
			return advplrt.False, nil
		}
		todos := r.re.FindAllStringIndex(s, -1)
		if len(todos) == 0 {
			return advplrt.True, nil
		}
		if n >= 0 {
			todos = trocas(todos, n, reverso)
		}
		v.gravaRefArg(0, advplrt.NewString(aplica(s, todos, f)))
		return advplrt.True, nil
	}
	nArg := func(i, padrao int) int {
		if x, ok := getArg(args, i).(*advplrt.NumberValue); ok {
			return int(x.Val)
		}
		return padrao
	}
	switch strings.ToUpper(method) {
	case "NEW":
		r.pattern = getArgString(args, 0, "")
		r.compila()
		return obj, nil
	case "SETPATTERN":
		r.pattern = getArgString(args, 0, "")
		return b(r.compila()), nil
	case "GETPATTERN":
		if r.re == nil {
			return advplrt.Nil, nil
		}
		return advplrt.NewString(r.pattern), nil
	case "SETCASESENSITIVE":
		r.sensitive = advplrt.ToBool(getArg(args, 0))
		return b(r.compila()), nil
	case "GETCASESENSITIVE":
		return b(r.sensitive), nil
	case "SETMULTILINE":
		r.multiline = advplrt.ToBool(getArg(args, 0))
		return b(r.compila()), nil
	case "GETMULTILINE":
		return b(r.multiline), nil
	case "GETERROR":
		return advplrt.NewString(r.lastErr), nil
	case "FULLMATCH":
		s, ok := r.texto(args, 0)
		if !ok {
			return advplrt.False, nil
		}
		re2, err := regexp.Compile(`^(?:` + r.re.String() + `)$`)
		return b(err == nil && re2.MatchString(s)), nil
	case "PARTIALMATCH":
		s, ok := r.texto(args, 0)
		return b(ok && r.re.MatchString(s)), nil
	case "BEGINSWITH":
		s, ok := r.texto(args, 0)
		if !ok {
			return advplrt.False, nil
		}
		re2, err := regexp.Compile(`^(?:` + r.re.String() + `)`)
		return b(err == nil && re2.MatchString(s)), nil
	case "ENDSWITH":
		s, ok := r.texto(args, 0)
		if !ok {
			return advplrt.False, nil
		}
		re2, err := regexp.Compile(`(?:` + r.re.String() + `)$`)
		return b(err == nil && re2.MatchString(s)), nil
	case "COUNT":
		s := r.lastText
		if len(args) > 0 {
			var ok bool
			if s, ok = r.texto(args, 0); !ok {
				return advplrt.NewNumber(0), nil
			}
		} else if r.re == nil {
			return advplrt.NewNumber(0), nil
		}
		return advplrt.NewNumber(float64(len(r.re.FindAllStringIndex(s, -1)))), nil
	case "INDEXOF":
		s, ok := r.texto(args, 0)
		if !ok {
			return advplrt.NewNumber(0), nil
		}
		todos := r.re.FindAllStringIndex(s, -1)
		k := nArg(1, 1)
		if k < 1 {
			k = 1
		}
		if k > len(todos) {
			return advplrt.NewNumber(0), nil
		}
		return advplrt.NewNumber(float64(todos[k-1][0] + 1)), nil
	case "REPLACE":
		novo := getArgString(args, 1, "")
		return altera(nArg(2, 1), advplrt.ToBool(getArg(args, 3)), func(string) string { return novo })
	case "REPLACEALL":
		novo := getArgString(args, 1, "")
		return altera(-1, false, func(string) string { return novo })
	case "REMOVE":
		return altera(nArg(1, 1), advplrt.ToBool(getArg(args, 2)), func(string) string { return "" })
	case "REMOVEALL":
		return altera(-1, false, func(string) string { return "" })
	case "INSERTBEFORE":
		val := getArgString(args, 1, "")
		return altera(nArg(2, 1), advplrt.ToBool(getArg(args, 3)), func(m string) string { return val + m })
	case "INSERTAFTER":
		val := getArgString(args, 1, "")
		return altera(nArg(2, 1), advplrt.ToBool(getArg(args, 3)), func(m string) string { return m + val })
	case "SPLIT":
		s, ok := r.texto(args, 0)
		if !ok {
			return advplrt.False, nil
		}
		n := nArg(2, -1)
		if n < 1 {
			n = -1
		}
		partes := r.re.Split(s, n)
		out := make([]advplrt.Value, len(partes))
		for i, p := range partes {
			out[i] = advplrt.NewString(p)
		}
		v.gravaRefArg(1, advplrt.NewArray(out))
		return advplrt.True, nil
	case "MATCHES":
		p, ok1 := getArg(args, 0).(*advplrt.StringValue)
		s, ok2 := getArg(args, 1).(*advplrt.StringValue)
		if !ok1 || !ok2 {
			return advplrt.False, nil
		}
		re2, err := regexp.Compile(`^(?:` + p.Val + `)$`)
		return b(err == nil && re2.MatchString(s.Val)), nil
	case "ISCPF":
		return estatico(l8cReCPF)
	case "ISCNPJ":
		return estatico(l8cReCNPJ)
	case "ISEMAIL":
		return estatico(l8cReEmail)
	case "ISPHONE":
		return estatico(l8cRePhone)
	}
	return nil, advplrt.NewError("Cannot find method REGEX:" + strings.ToUpper(method))
}

// ---------------------------------------------------------------- ProBat

// registerL8cProbat: asserts de tlpp.probat. Fora do PROBAT (sempre, no
// X-Polio) o resultado só vai para o console; cada assert devolve .T.
// quando passa. Registrados também pelo nome curto, que o fonte usa com
// `using namespace tlpp.probat`.
func (v *VM) registerL8cProbat(n map[string]nativeFn) {
	reg := func(nome string, f func(args []advplrt.Value) (bool, string)) {
		fn := func(args []advplrt.Value) (advplrt.Value, error) {
			ok, desc := f(args)
			v.l8cProbatLog(nome, ok, desc)
			return advplrt.NewBool(ok), nil
		}
		n["TLPP.PROBAT."+strings.ToUpper(nome)] = fn
		n[strings.ToUpper(nome)] = fn
	}
	desc := func(args []advplrt.Value, i int) string { return getArgString(args, i, "") }
	cmp := func(teste func(c int) bool) func(args []advplrt.Value) (bool, string) {
		return func(args []advplrt.Value) (bool, string) {
			c, ok := l8cCompara(getArg(args, 0), getArg(args, 1))
			return ok && teste(c), desc(args, 2)
		}
	}
	reg("assertEquals", func(a []advplrt.Value) (bool, string) {
		return l8cIgual(getArg(a, 0), getArg(a, 1)), desc(a, 2)
	})
	reg("assertNotEquals", func(a []advplrt.Value) (bool, string) {
		return !l8cIgual(getArg(a, 0), getArg(a, 1)), desc(a, 2)
	})
	reg("assertGreater", cmp(func(c int) bool { return c > 0 }))
	reg("assertGreaterOrEqual", cmp(func(c int) bool { return c >= 0 }))
	reg("assertLess", cmp(func(c int) bool { return c < 0 }))
	reg("assertLessOrEqual", cmp(func(c int) bool { return c <= 0 }))
	reg("assertTrue", func(a []advplrt.Value) (bool, string) {
		x, ok := getArg(a, 0).(*advplrt.BoolValue)
		return ok && x.Val, desc(a, 1)
	})
	reg("assertFalse", func(a []advplrt.Value) (bool, string) {
		x, ok := getArg(a, 0).(*advplrt.BoolValue)
		return ok && !x.Val, desc(a, 1)
	})
	reg("assertNil", func(a []advplrt.Value) (bool, string) {
		return getArg(a, 0).Type() == "U", desc(a, 1)
	})
	reg("assertEmpty", func(a []advplrt.Value) (bool, string) {
		x := getArg(a, 0)
		s, isStr := x.(*advplrt.StringValue)
		return x.Type() == "U" || (isStr && s.Val == ""), desc(a, 1)
	})
	regexTeste := func(total bool) func(a []advplrt.Value) (bool, string) {
		return func(a []advplrt.Value) (bool, string) {
			s, ok1 := getArg(a, 0).(*advplrt.StringValue)
			p, ok2 := getArg(a, 1).(*advplrt.StringValue)
			if !ok1 || !ok2 {
				return false, desc(a, 2)
			}
			src := p.Val
			if total {
				src = `^(?:` + src + `)$`
			}
			re, err := regexp.Compile(src)
			return err == nil && re.MatchString(s.Val), desc(a, 2)
		}
	}
	reg("assertIsRegExFull", regexTeste(true))
	reg("assertIsRegExPartial", regexTeste(false))
	reg("assertIsContained", func(a []advplrt.Value) (bool, string) {
		s, ok1 := getArg(a, 0).(*advplrt.StringValue)
		e, ok2 := getArg(a, 1).(*advplrt.StringValue)
		return ok1 && ok2 && strings.Contains(s.Val, e.Val), desc(a, 2)
	})
	reg("assertVector", func(a []advplrt.Value) (bool, string) {
		x, ok1 := getArg(a, 0).(*advplrt.ArrayValue)
		y, ok2 := getArg(a, 1).(*advplrt.ArrayValue)
		if !ok1 || !ok2 || len(x.Elements) != len(y.Elements) {
			return false, desc(a, 2)
		}
		for i := range x.Elements {
			// TDN: não compara arrays multidimensionais.
			if x.Elements[i].Type() == "A" || !l8cIgual(x.Elements[i], y.Elements[i]) {
				return false, desc(a, 2)
			}
		}
		return true, desc(a, 2)
	})
	reg("assertJson", func(a []advplrt.Value) (bool, string) {
		x, ok1 := l8cJSONCanon(getArg(a, 0))
		y, ok2 := l8cJSONCanon(getArg(a, 1))
		return ok1 && ok2 && reflect.DeepEqual(x, y), desc(a, 2)
	})
	reg("assertOK", func(a []advplrt.Value) (bool, string) { return true, desc(a, 0) })
	reg("assertError", func(a []advplrt.Value) (bool, string) {
		return false, strings.TrimSpace(desc(a, 0) + " " + desc(a, 1))
	})
	reg("assertHasErrorLog", func(a []advplrt.Value) (bool, string) {
		_, err := v.l8cMacroProtegida(desc(a, 0))
		return err != nil && strings.Contains(err.Error(), desc(a, 1)), desc(a, 2)
	})
	reg("assertNoHasErrorLog", func(a []advplrt.Value) (bool, string) {
		_, err := v.l8cMacroProtegida(desc(a, 0))
		return err == nil, desc(a, 2)
	})
	// assertWarning: aviso, sem resultado positivo nem negativo.
	n["TLPP.PROBAT.ASSERTWARNING"] = func(args []advplrt.Value) (advplrt.Value, error) {
		v.l8cConsole("[PROBAT] assertWarning: " + desc(args, 0))
		return advplrt.True, nil
	}
	n["ASSERTWARNING"] = n["TLPP.PROBAT.ASSERTWARNING"]
}

func (v *VM) l8cConsole(msg string) {
	if c, ok := v.natives["CONOUT"]; ok {
		_, _ = c.Fn([]advplrt.Value{advplrt.NewString(msg)})
	}
}

// l8cProbatLog: formato próprio do X-Polio (o do console do Protheus fora
// do PROBAT não foi medido).
func (v *VM) l8cProbatLog(nome string, ok bool, desc string) {
	res := "OK"
	if !ok {
		res = "FALHA"
	}
	v.l8cConsole("[PROBAT] " + nome + " " + res + ": " + desc)
}

// l8cMacroProtegida macroexecuta a instrução capturando o erro (o Try do
// assertHasErrorLog).
func (v *VM) l8cMacroProtegida(src string) (val advplrt.Value, err error) {
	defer func() {
		if p := recover(); p != nil {
			val, err = advplrt.Nil, advplrt.NewError("panic na macro")
		}
	}()
	return v.evalMacroString(src)
}

// l8cIgual: mesmo tipo e mesmo valor (igualdade exata, ==).
func l8cIgual(a, b advplrt.Value) bool {
	if a.Type() != b.Type() {
		return false
	}
	if a.Type() == "U" {
		return true
	}
	return a.Equals(b)
}

// l8cCompara compara números, textos e datas do mesmo tipo.
func l8cCompara(a, b advplrt.Value) (int, bool) {
	if a.Type() != b.Type() {
		return 0, false
	}
	switch a.Type() {
	case "N", "D":
		x, y := advplrt.ToFloat(a), advplrt.ToFloat(b)
		switch {
		case x < y:
			return -1, true
		case x > y:
			return 1, true
		}
		return 0, true
	case "C":
		return strings.Compare(advplrt.ToString(a), advplrt.ToString(b)), true
	}
	return 0, false
}

// l8cJSONCanon: JsonObject ou texto JSON como valor Go comparável.
func l8cJSONCanon(x advplrt.Value) (any, bool) {
	var txt string
	switch t := x.(type) {
	case *advplrt.StringValue:
		txt = t.Val
	case *advplrt.ObjectValue:
		var sb strings.Builder
		jsonTexto(&sb, t)
		txt = sb.String()
	default:
		return nil, false
	}
	var out any
	if err := json.Unmarshal([]byte(txt), &out); err != nil {
		return nil, false
	}
	return out, true
}
