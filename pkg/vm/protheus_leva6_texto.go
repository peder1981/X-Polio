package vm

// Leva 6 — grupo texto: funções de texto, número e data cujo comportamento
// foi medido no Protheus real (sondas XP6TXA..XP6TXD, build 7.00.210324P).
// Não implementadas (ver relatório): STRIPTAGS, STR2ARRAY, FMTLIN, SEPEXT,
// FSQLIN, EXPLESTR, RETSEM, NOACENTOCTE, FWCUTOFF, FWTIMEUF, DIFPERIODO,
// DATEWORKDAY, CHANGDATE, SUBTHORAS, ISMONEY, __SETCENTURY (o X-Polio não
// tem estado de SET CENTURY), e os nomes que não são função do Protheus.

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// l6TextoHM lê "HH:MM" (ou "HH:MM:SS") em minutos. Vazio ou inválido: 0.
func l6TextoHM(s string) int {
	partes := strings.Split(strings.TrimSpace(s), ":")
	h, _ := strconv.Atoi(strings.TrimSpace(partes[0]))
	m := 0
	if len(partes) > 1 {
		m, _ = strconv.Atoi(strings.TrimSpace(partes[1]))
	}
	return h*60 + m
}

// l6TextoArgMin aceita a hora como texto "HH:MM" ou como número em horas
// decimais; ausente ou Nil: 0.
func l6TextoArgMin(args []advplrt.Value, i int) int {
	switch x := getArg(args, i).(type) {
	case *advplrt.StringValue:
		return l6TextoHM(x.Val)
	case *advplrt.NumberValue:
		return int(math.Round(x.Val * 60))
	}
	return 0
}

// l6TextoNumHM devolve minutos como número hh.mm (450 -> 7.3).
func l6TextoNumHM(min int) float64 {
	sinal := 1.0
	if min < 0 {
		sinal, min = -1, -min
	}
	return sinal * (float64(min/60) + float64(min%60)/100)
}

// l6TextoRetAsc: nTam em branco é o caso medido; com lConverte .F. cada letra
// vira o próprio índice de dois dígitos (A=10, B=11...). Com mais caracteres
// que nTam (truncamento com .T.) o resultado não foi medido e fica como veio.
func l6TextoRetAsc(s string, n int, converte bool) string {
	if converte {
		var b strings.Builder
		for _, c := range s {
			if c >= 'A' && c <= 'Z' {
				b.WriteString(strconv.Itoa(10 + int(c-'A')))
			} else {
				b.WriteRune(c)
			}
		}
		s = b.String()
		if len(s) > n && n > 0 {
			return s[:n]
		}
	}
	if n > len(s) {
		return strings.Repeat("0", n-len(s)) + s
	}
	return s
}

// l6TextoArray2Str reproduz a serialização medida de ARRAY2STR: "A" + 3
// espaços, e cada item como tipo + 3 espaços + valor (N: 17 espaços antes do
// valor). Arrays aninhados repetem o cabeçalho. Vazio: "A" + 4 espaços.
func l6TextoArray2Str(a *advplrt.ArrayValue) string {
	if len(a.Elements) == 0 {
		return "A    "
	}
	var b strings.Builder
	b.WriteString("A   ")
	for _, e := range a.Elements {
		switch x := e.(type) {
		case *advplrt.StringValue:
			b.WriteString("C   " + x.Val)
		case *advplrt.NumberValue:
			b.WriteString("N                 " + advplrt.ToString(x))
		case *advplrt.DateValue:
			b.WriteString("D   " + advplrt.ToString(x))
		case *advplrt.BoolValue:
			b.WriteString("L   ")
			if x.Val {
				b.WriteString("T")
			} else {
				b.WriteString("F")
			}
		case *advplrt.ArrayValue:
			b.WriteString(l6TextoArray2Str(x))
		default:
			b.WriteString(advplrt.ToString(e))
		}
	}
	return b.String()
}

// l6TextoCleanSpec remove controles (exceto TAB e LF) e apóstrofo. Medido:
// Chr(1), Chr(13), "'" saem; TAB, "|", ";", "-", "_", ".", "@" ficam.
func l6TextoCleanSpec(s string) string {
	var b strings.Builder
	for _, c := range s {
		if (c < 32 && c != '\t' && c != '\n') || c == '\'' {
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}

var l6TextoDiasSemana = []string{"Domingo", "Segunda", "Terca", "Quarta", "Quinta", "Sexta", "Sabado"}

func (v *VM) registerLeva6Texto(n map[string]nativeFn) {
	str := advplrt.NewString
	num := advplrt.NewNumber

	// RETASC(xValor, nTam, lConverte)
	n["RETASC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := advplrt.ToString(getArg(args, 0))
		tam := int(advplrt.ToFloat(getArg(args, 1)))
		// medido: lConverte .F. converte letras (ABC -> 101112); .T. mantém o texto
		return str(l6TextoRetAsc(s, tam, !advplrt.ToBool(getArg(args, 2)))), nil
	}

	// ARRTOKSTR(aItens, cSeparador="|"): junta os itens com o separador.
	n["ARRTOKSTR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, advplrt.NewError("ARRTOKSTR: primeiro argumento deve ser array")
		}
		sep := "|"
		if len(args) > 1 {
			sep = getArgString(args, 1, "|")
		}
		partes := make([]string, len(a.Elements))
		for i, e := range a.Elements {
			partes[i] = advplrt.ToString(e)
		}
		return str(strings.Join(partes, sep)), nil
	}

	// STRTOARRAY(cTexto, cSeparador): partes não vazias; "" vira {""}.
	n["STRTOARRAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := getArgString(args, 0, "")
		sep := getArgString(args, 1, ",")
		if s == "" {
			return advplrt.NewArray([]advplrt.Value{str("")}), nil
		}
		var el []advplrt.Value
		for _, p := range strings.Split(s, sep) {
			if p != "" {
				el = append(el, str(p))
			}
		}
		return advplrt.NewArray(el), nil
	}

	// ISNUMERIC(cTexto): só dígitos após aparar espaços; vazio é verdadeiro.
	n["ISNUMERIC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		switch x := getArg(args, 0).(type) {
		case *advplrt.NumberValue:
			return advplrt.NewBool(true), nil
		case *advplrt.StringValue:
			t := strings.Trim(x.Val, " ")
			ok := true
			for _, c := range t {
				if c < '0' || c > '9' {
					ok = false
					break
				}
			}
			return advplrt.NewBool(ok), nil
		}
		return advplrt.NewBool(false), nil
	}

	// INCSPACE(cTexto, nTam): corta à direita ou completa com espaços à esquerda.
	n["INCSPACE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := getArgString(args, 0, "")
		tam := int(advplrt.ToFloat(getArg(args, 1)))
		if len(s) > tam {
			return str(s[:tam]), nil
		}
		return str(strings.Repeat(" ", tam-len(s)) + s), nil
	}

	// HTOM(cHora): "HH:MM" em minutos.
	n["HTOM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return num(float64(l6TextoHM(getArgString(args, 0, "")))), nil
	}

	// FWUUIDV4(): UUID v4 sem hífens, em maiúsculas (32 caracteres).
	n["FWUUIDV4"] = func(args []advplrt.Value) (advplrt.Value, error) {
		b := make([]byte, 16)
		if _, err := rand.Read(b); err != nil {
			return advplrt.Nil, advplrt.NewError("FWUUIDV4: " + err.Error())
		}
		b[6] = (b[6] & 0x0f) | 0x40
		b[8] = (b[8] & 0x3f) | 0x80
		return str(strings.ToUpper(hex.EncodeToString(b))), nil
	}

	// YEAR2STR / MONTH2STR / DAY2STR: data em branco vira zeros.
	n["YEAR2STR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if t, ok := dateArg(args, 0); ok {
			return str(fmt.Sprintf("%04d", t.Year())), nil
		}
		return str("0000"), nil
	}
	n["MONTH2STR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if t, ok := dateArg(args, 0); ok {
			return str(fmt.Sprintf("%02d", int(t.Month()))), nil
		}
		return str("00"), nil
	}
	n["DAY2STR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if t, ok := dateArg(args, 0); ok {
			return str(fmt.Sprintf("%02d", t.Day())), nil
		}
		return str("00"), nil
	}

	// ANOMES(dData): AAAAMM; data em branco vira seis espaços.
	n["ANOMES"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if t, ok := dateArg(args, 0); ok {
			return str(fmt.Sprintf("%04d%02d", t.Year(), int(t.Month()))), nil
		}
		return str("      "), nil
	}

	// SUBHORAS(cHora1, cHora2): diferença em hh.mm (10:00 - 02:30 = 7.3).
	n["SUBHORAS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a := l6TextoArgMin(args, 0)
		b := l6TextoArgMin(args, 1)
		return num(l6TextoNumHM(a - b)), nil
	}

	// HORATOINT(cHora): horas decimais (10:30 -> 10.5).
	n["HORATOINT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		min := l6TextoHM(getArgString(args, 0, ""))
		return num(float64(min) / 60), nil
	}

	// __TIMESUM(cHora1, cHora2): soma em "HH:MM", sem voltar às 24h.
	n["__TIMESUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		min := l6TextoArgMin(args, 0) + l6TextoArgMin(args, 1)
		return str(fmt.Sprintf("%02d:%02d", min/60, min%60)), nil
	}

	// INCTIME(cHora, nHorasDecimais): "HH:MM:SS" (10:30 + 1.75 = 12:15:00).
	n["INCTIME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		seg := l6TextoHM(getArgString(args, 0, "")) * 60
		if x, ok := getArg(args, 1).(*advplrt.NumberValue); ok {
			seg += int(math.Round(x.Val * 3600))
		}
		return str(fmt.Sprintf("%02d:%02d:%02d", seg/3600, seg/60%60, seg%60)), nil
	}

	// FCONVHR(nHoras): horas decimais -> hh.mm (10.25 -> 10.15). Negativo: 0.
	n["FCONVHR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x, ok := getArg(args, 0).(*advplrt.NumberValue)
		if !ok {
			return advplrt.Nil, advplrt.NewError("FCONVHR: argumento deve ser numérico")
		}
		if x.Val <= 0 {
			return num(0), nil
		}
		h := math.Floor(x.Val)
		m := math.Round((x.Val - h) * 60)
		return num(h + m/100), nil
	}

	// ULTIMODIA(dData): último dia do mês; em branco devolve data em branco.
	n["ULTIMODIA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if t, ok := dateArg(args, 0); ok {
			return advplrt.NewDate(lastOfMonth(t)), nil
		}
		return advplrt.NewDate(time.Time{}), nil
	}

	// FIRSTYDATE(dData): 1º de janeiro do ano; em branco vale 01/01/2000 (medido).
	n["FIRSTYDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if t, ok := dateArg(args, 0); ok {
			return advplrt.NewDate(time.Date(t.Year(), time.January, 1, 0, 0, 0, 0, t.Location())), nil
		}
		return advplrt.NewDate(time.Date(2000, time.January, 1, 0, 0, 0, 0, time.Local)), nil
	}

	// NOME_MES(nMes): nome do mês por número (só numérico medido).
	n["NOME_MES"] = func(args []advplrt.Value) (advplrt.Value, error) {
		x, ok := getArg(args, 0).(*advplrt.NumberValue)
		if !ok {
			return advplrt.Nil, advplrt.NewError("NOME_MES: argumento deve ser numérico")
		}
		m := int(x.Val)
		if m < 1 || m > 12 {
			return str(" "), nil
		}
		return str(l5Meses[m-1]), nil
	}

	// DIASEMANA(dData): nome do dia; "Segunda" e "Domingo" medidos (sem
	// "-feira"); demais nomes seguem a mesma grafia sem acento. Em branco: 7 espaços.
	n["DIASEMANA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if t, ok := dateArg(args, 0); ok {
			return str(l6TextoDiasSemana[int(t.Weekday())]), nil
		}
		return str("       "), nil
	}

	// STRTRANSF(cTexto, cPicture): medido devolvendo o próprio texto em todos os casos.
	n["STRTRANSF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return getArg(args, 0), nil
	}

	// CLEANSPECCHAR(cTexto): ver l6TextoCleanSpec.
	n["CLEANSPECCHAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return str(l6TextoCleanSpec(getArgString(args, 0, ""))), nil
	}

	// ARRAY2STR(aArray): serialização medida; não-array devolve Nil.
	n["ARRAY2STR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := getArg(args, 0).(*advplrt.ArrayValue)
		if !ok {
			return advplrt.Nil, nil
		}
		return str(l6TextoArray2Str(a)), nil
	}
}
