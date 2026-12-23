package vm

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// Funções de framework medidas no AppServer 20.3.2.14 (leva 10, frente E2).

// l10e2Capital: CapitalAce. Quebra em espaço e "/" (os demais separadores não
// valem); a 1ª palavra sempre sai capitalizada; as seguintes que começam por
// DE ou DO, ou são só "D", saem em minúsculas; o resto capitalizado. Espaços
// repetidos ficam; as pontas são aparadas.
func l10e2Capital(s string) string {
	s = strings.Trim(s, " ")
	var b, w strings.Builder
	primeira := true
	fecha := func() {
		t := w.String()
		w.Reset()
		if t == "" {
			return
		}
		up := strings.ToUpper(t)
		baixa := !primeira && (strings.HasPrefix(up, "DE") || strings.HasPrefix(up, "DO") || up == "D")
		r := []rune(strings.ToLower(t))
		if !baixa {
			r[0] = unicode.ToUpper(r[0])
		}
		b.WriteString(string(r))
		primeira = false
	}
	for _, c := range s {
		if c == ' ' || c == '/' {
			fecha()
			b.WriteRune(c)
			continue
		}
		w.WriteRune(c)
	}
	fecha()
	return b.String()
}

func (v *VM) registerLeva10e2FW(n map[string]nativeFn) {
	n["CAPITALACE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10eDeref(args, 0).(*advplrt.StringValue)
		if !ok {
			return advplrt.NewString(""), nil
		}
		return advplrt.NewString(l10e2Capital(s.Val)), nil
	}
	// StrDelChr(cTexto, aTrechos): StrTran sequencial de cada trecho por "".
	n["STRDELCHR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := l10eDeref(args, 1).(*advplrt.ArrayValue)
		if !ok {
			if advplrt.IsNil(l10eDeref(args, 1)) {
				return advplrt.Nil, l10eErr("argument error in function Len()", 1)
			}
			return advplrt.Nil, l10eErr("variable is not array - Type ["+l10eType(l10eDeref(args, 1))+"]", 1)
		}
		s, ok := l10eDeref(args, 0).(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "C", l10eDeref(args, 0), "strtran")
		}
		r := s.Val
		for _, e := range a.Elements {
			if t, ok := advplrt.Deref(e).(*advplrt.StringValue); ok && t.Val != "" {
				r = strings.ReplaceAll(r, t.Val, "")
			}
		}
		return advplrt.NewString(r), nil
	}
	// ExtractTime(cHora, @nH, @nM, @nS): devolve o valor final do 1º parâmetro.
	n["EXTRACTTIME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10eDeref(args, 0).(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(1, "C", l10eDeref(args, 0), "at")
		}
		p := strings.Split(s.Val, ":")
		var h, m, sg float64
		vals := []*float64{&h, &m, &sg}
		for i := 0; i < 3 && i < len(p); i++ {
			f, _ := strconv.ParseFloat(strings.TrimSpace(p[i]), 64)
			*vals[i] = f
		}
		for i, f := range vals {
			v.gravaRefArg(i+1, advplrt.NewNumber(*f))
		}
		return advplrt.NewNumber(h), nil
	}
	// DwElapTime(dIni, cHIni, dFim, cHFim): "DDDD HH:MM:SS"; dias por piso,
	// resto sempre positivo (a diferença negativa sai como -061 23:00:00).
	n["DWELAPTIME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		var t [2]time.Time
		for k := 0; k < 2; k++ {
			d, ok := l10eDeref(args, 2*k).(*advplrt.DateValue)
			if !ok {
				return advplrt.Nil, l10eArgErr(2*k, "D", l10eDeref(args, 2*k), "dwelaptime")
			}
			h, ok := l10eDeref(args, 2*k+1).(*advplrt.StringValue)
			if !ok {
				return advplrt.Nil, l10eErr("array out of bounds [1] of [0] ", 1)
			}
			p := strings.Split(h.Val, ":")
			if len(p) < 3 {
				return advplrt.Nil, l10eErr(fmt.Sprintf("array out of bounds [3] of [%d] ", len(p)), 1)
			}
			hh, _ := strconv.Atoi(p[0])
			mm, _ := strconv.Atoi(p[1])
			ss, _ := strconv.Atoi(p[2])
			y, mo, dd := d.Val.Date()
			t[k] = time.Date(y, mo, dd, hh, mm, ss, 0, time.UTC)
		}
		tot := int64(t[1].Sub(t[0]) / time.Second)
		dias := tot / 86400
		if tot%86400 < 0 {
			dias--
		}
		r := tot - dias*86400
		return advplrt.NewString(fmt.Sprintf("%04d %02d:%02d:%02d", dias, r/3600, r%3600/60, r%60)), nil
	}
	n["MSASCII"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s, ok := l10eDeref(args, 0).(*advplrt.StringValue)
		if !ok {
			return advplrt.Nil, l10eArgErr(0, "C", l10eDeref(args, 0), "substr")
		}
		if s.Val == "" {
			return advplrt.NewNumber(0), nil
		}
		return n["ASC"](args[:1])
	}
	n["__NOROUND"] = n["NOROUND"]
	n["CONOUTR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if _, err := n["CONOUT"](args); err != nil {
			return advplrt.Nil, err
		}
		return advplrt.Nil, nil
	}
	// ToXlsFormat: o valor entre aspas, com vírgula decimal.
	n["TOXLSFORMAT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r, err := n["CVALTOCHAR"](args[:min(len(args), 1)])
		if err != nil {
			return advplrt.Nil, err
		}
		s := r.String()
		if _, ok := l10eDeref(args, 0).(*advplrt.NumberValue); ok {
			s = strings.Replace(s, ".", ",", 1)
		}
		return advplrt.NewString(`"` + s + `"`), nil
	}
	// __SetPicture([cModo]): sem argumento devolve o modo corrente; com
	// argumento devolve o anterior e grava (medido: DEFAULT ao iniciar).
	n["__SETPICTURE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		ant := v.l10e2Pic
		if ant == "" {
			ant = "DEFAULT"
		}
		if s, ok := l10eDeref(args, 0).(*advplrt.StringValue); ok {
			v.l10e2Pic = s.Val
		} else if len(args) > 0 && !advplrt.IsNil(l10eDeref(args, 0)) {
			return advplrt.Nil, l10eArgErr(0, "C", l10eDeref(args, 0), "__setpicture")
		}
		return advplrt.NewString(ant), nil
	}
	n["ISYEAR4"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(!v.dataSecDesl), nil
	}
	n["THREADCOUNT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewNumber(1), nil
	}
}
