package vm

// Leva 6b — grupo texto: Str2Array, FmtLin, Last_Day, Ano, Hrs2Min, Min2Hrs,
// DecTime, DifPeriodo, DiaExtenso, GravaData e os demais itens do grupo.
// Fontes de framework sem código disponível: comportamento medido por sonda
// no Protheus do Docker (ver relatório da leva).

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

// ---- serialização de arrays (Array2Str / Str2Array) ----

// l6bTextoNumStr é o texto do número na serialização: alinhado à direita em
// 14 posições mais os caracteres do valor (zero: 14).
func l6bTextoNumStr(f float64) string {
	s := advplrt.ToString(advplrt.NewNumber(f))
	s = strings.TrimSpace(s)
	if f == 0 {
		return strings.Repeat(" ", 13) + "0"
	}
	dig := strings.TrimPrefix(s, "-")
	return strings.Repeat(" ", 14+len(dig)-len(s)) + s
}

func l6bTextoInt32(n int) string {
	return string([]rune{rune(n & 0xff), rune(n >> 8 & 0xff), rune(n >> 16 & 0xff), rune(n >> 24 & 0xff)})
}

func l6bTextoDataStr(d *advplrt.DateValue) string {
	if d.Val.IsZero() {
		return "  /  /  "
	}
	return d.Val.Format("02/01/06")
}

func l6bTextoArray2Str(a *advplrt.ArrayValue) string {
	var b strings.Builder
	b.WriteString("A" + l6bTextoInt32(len(a.Elements)))
	campo := func(t, s string) {
		b.WriteString(t + l6bTextoInt32(len([]rune(s))) + s)
	}
	for _, e := range a.Elements {
		switch x := advplrt.Deref(e).(type) {
		case *advplrt.StringValue:
			campo("C", x.Val)
		case *advplrt.NumberValue:
			campo("N", l6bTextoNumStr(x.Val))
		case *advplrt.DateValue:
			campo("D", l6bTextoDataStr(x))
		case *advplrt.BoolValue:
			if x.Val {
				campo("L", "T")
			} else {
				campo("L", "F")
			}
		case *advplrt.ArrayValue:
			b.WriteString(l6bTextoArray2Str(x))
		case *advplrt.NilValue:
			b.WriteString("U")
		default:
			b.WriteString("B")
		}
	}
	return b.String()
}

// l6bTextoParseDataStr lê dd/mm/aa (ou dd/mm/aaaa); aa < 80 vira 20aa.
func l6bTextoParseDataStr(s string) *advplrt.DateValue {
	s = strings.TrimSpace(s)
	for _, f := range []string{"02/01/2006", "02/01/06"} {
		if t, err := time.Parse(f, s); err == nil {
			if f == "02/01/06" && t.Year() >= 2080 {
				t = t.AddDate(-100, 0, 0)
			}
			return advplrt.NewDate(t)
		}
	}
	return advplrt.NewDate(time.Time{})
}

// l6bTextoStr2Array lê a serialização a partir de r[pos]; tolera dados
// truncados (para no fim ou em tipo desconhecido, como o Protheus).
func l6bTextoStr2Array(r []rune, pos int) (*advplrt.ArrayValue, int) {
	out := advplrt.NewArray(nil)
	if pos+5 > len(r) {
		return out, len(r)
	}
	cnt := int(r[pos+1]) | int(r[pos+2])<<8 | int(r[pos+3])<<16 | int(r[pos+4])<<24
	pos += 5
	for i := 0; i < cnt && pos < len(r); i++ {
		t := r[pos]
		pos++
		switch t {
		case 'U':
			out.Elements = append(out.Elements, advplrt.Nil)
			continue
		case 'B':
			out.Elements = append(out.Elements, advplrt.Nil)
			continue
		case 'A':
			sub, np := l6bTextoStr2Array(r, pos-1)
			out.Elements = append(out.Elements, sub)
			pos = np
			continue
		case 'C', 'N', 'D', 'L':
		default:
			return out, len(r)
		}
		if pos+4 > len(r) {
			return out, len(r)
		}
		n := int(r[pos]) | int(r[pos+1])<<8 | int(r[pos+2])<<16 | int(r[pos+3])<<24
		pos += 4
		if n < 0 || pos+n > len(r) {
			n = len(r) - pos
		}
		d := string(r[pos : pos+n])
		pos += n
		switch t {
		case 'C':
			out.Elements = append(out.Elements, advplrt.NewString(d))
		case 'N':
			out.Elements = append(out.Elements, advplrt.NewNumber(valPrefixo(d)))
		case 'D':
			out.Elements = append(out.Elements, l6bTextoParseDataStr(d))
		case 'L':
			out.Elements = append(out.Elements, advplrt.NewBool(strings.HasPrefix(d, "T")))
		}
	}
	return out, pos
}

// ---- horas ----

// l6bHoraSeg converte "hh:mm:ss" (partes opcionais, Val em cada uma) em segundos.
func l6bHoraSeg(s string) float64 {
	p := strings.Split(s, ":")
	var tot float64
	mult := []float64{3600, 60, 1}
	for i := 0; i < len(p) && i < 3; i++ {
		tot += valPrefixo(p[i]) * mult[i]
	}
	return tot
}

// l6bCampo2 formata minutos/segundos: 2 dígitos; negativo só cabe se for -1..-9.
func l6bCampo2(n int64) string {
	switch {
	case n >= 0:
		return fmt.Sprintf("%02d", n)
	case n > -10:
		return fmt.Sprintf("%d", n)
	}
	return "**"
}

// l6bHMS formata total de segundos como h:mm:ss (hora com 2 dígitos se padH).
func l6bHMS(total int64, padH bool) string {
	h, rem := total/3600, total%3600
	m, s := rem/60, rem%60
	hs := fmt.Sprintf("%d", h)
	if padH && h >= 0 {
		hs = fmt.Sprintf("%02d", h)
	}
	return hs + ":" + l6bCampo2(m) + ":" + l6bCampo2(s)
}

func l6bSerial(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return l5DayNum(t) + 25569
}

// l6bFmtLinValor formata um valor para a linha de FmtLin.
func (v *VM) l6bFmtLinValor(x advplrt.Value, pic string, run int) string {
	pad := func(s string, left bool) string {
		r := []rune(s)
		if len(r) >= run {
			return s
		}
		if left {
			return strings.Repeat(" ", run-len(r)) + s
		}
		return s + strings.Repeat(" ", run-len(r))
	}
	switch y := advplrt.Deref(x).(type) {
	case *advplrt.StringValue:
		return pad(strings.ToUpper(y.Val), false)
	case *advplrt.NumberValue:
		if pic == "" {
			pic = "@E 999,999,999.99"
		}
		r, err := v.callNat("TRANSFORM", y, advplrt.NewString(pic))
		if err != nil {
			return pad(advplrt.ToString(y), true)
		}
		return pad(advplrt.ToString(r), true)
	case *advplrt.DateValue:
		return pad(l6bTextoDataStr(y), false)
	case *advplrt.BoolValue:
		if y.Val {
			return pad(".T.", false)
		}
		return pad(".F.", false)
	}
	return pad("", false)
}

// l6bTira1 decrementa o texto como contador alfanumérico (inverso de Soma1):
// só dígitos usa aritmética (zeros à esquerda mantidos; zero fica como está);
// com letras, percorre da direita com ordem 0-9,A-Z, espaço valendo 0.
func l6bTira1(s string) string {
	if s == "" {
		return "0000000000"
	}
	somenteDig := true
	for _, c := range s {
		if c < '0' || c > '9' {
			somenteDig = false
			break
		}
	}
	if somenteDig {
		f, _ := strconv.ParseFloat(s, 64)
		if f <= 0 {
			return s
		}
		return fmt.Sprintf("%0*.0f", len(s), f-1)
	}
	r := []rune(strings.ToUpper(s))
	for i := len(r) - 1; i >= 0; i-- {
		c := r[i]
		switch {
		case c == ' ' || c == '0':
			r[i] = '9'
			continue
		case c > '0' && c <= '9':
			r[i] = c - 1
		case c == 'A':
			r[i] = '9'
		case c > 'A' && c <= 'Z':
			r[i] = c - 1
		default:
			continue
		}
		break
	}
	return string(r)
}

// l6bSepExt parte o texto em duas linhas de largura n1 e n2. Cabendo em n1,
// vai inteiro para a primeira; senão corta após o último espaço dentro de n1
// (a linha 1 é completada à esquerda com "*"; a 2 é cortada em n2). Se o
// espaço cai exatamente na posição n1, a linha 2 repete esse espaço.
func l6bSepExt(txt string, n1, n2 int) (string, string) {
	r := []rune(txt)
	if n1 < 0 {
		n1 = 0
	}
	if n2 < 0 {
		n2 = 0
	}
	if n1 == 0 {
		return "", ""
	}
	if len(r) <= n1 {
		return txt, ""
	}
	p := -1
	for i := n1 - 1; i >= 0; i-- {
		if r[i] == ' ' {
			p = i + 1
			break
		}
	}
	if p < 0 {
		p = n1
	}
	c1 := string(r[:p])
	if p < n1 {
		c1 = strings.Repeat("*", n1-p) + c1
	}
	ini := p
	if p == n1 && r[p-1] == ' ' {
		ini = p - 1
	}
	c2 := r[ini:]
	if len(c2) > n2 {
		c2 = c2[:n2]
	}
	return c1, string(c2)
}

// l6bUFOffset: deslocamento (horas) em relação a UTC para a UF; ok falso se
// a sigla não é de UF.
func l6bUFOffset(uf string) (int, bool) {
	switch strings.ToUpper(strings.TrimSpace(uf)) {
	case "AC":
		return -5, true
	case "AM", "MT", "MS", "RO", "RR":
		return -4, true
	case "AL", "AP", "BA", "CE", "DF", "ES", "GO", "MA", "MG", "PA", "PB", "PE", "PI", "PR", "RJ", "RN", "RS", "SC", "SE", "SP", "TO":
		return -3, true
	}
	return 0, false
}

// l6bFeriados lê a tabela 63 do SX5 (feriados): "dd/mm" vale todo ano e
// "dd/mm/aa" só naquele ano. Sem banco ou sem a tabela: nenhum feriado.
func (v *VM) l6bFeriados() (fixos map[string]bool, anuais map[string]bool) {
	fixos, anuais = map[string]bool{}, map[string]bool{}
	fis := "SX5"
	if f, err := v.mvcPhys("SX5"); err == nil && len(v.l4Cols(f)) > 0 {
		fis = f
	}
	rows, err := v.l4Rows("SELECT X5_DESCRI FROM "+fis+" WHERE RTRIM(X5_TABELA) = ?"+notDel(v.l4Cols(fis)), "63")
	if err != nil {
		return
	}
	for _, r := range rows {
		campos := strings.Fields(rowGet(r, "X5_DESCRI"))
		if len(campos) == 0 {
			continue
		}
		p := strings.Split(campos[0], "/")
		if len(p) < 2 || len(p[0]) != 2 || len(p[1]) != 2 {
			continue
		}
		if len(p) == 2 {
			fixos[p[1]+p[0]] = true
		} else if len(p[2]) == 2 {
			ano := 2000 + int(valPrefixo(p[2]))
			if ano >= 2080 {
				ano -= 100
			}
			anuais[fmt.Sprintf("%04d%s%s", ano, p[1], p[0])] = true
		}
	}
	return
}

// l6bContaDias conta os dias de ini a fim (inclusive) que são úteis
// (útil=true: seg-sex fora de feriado) ou não úteis.
func (v *VM) l6bContaDias(args []advplrt.Value, util bool) (advplrt.Value, error) {
	d1, ok1 := dateArg(args, 0)
	d2, ok2 := dateArg(args, 1)
	if !ok1 || !ok2 {
		return advplrt.NewNumber(0), nil
	}
	fixos, anuais := v.l6bFeriados()
	n := 0
	for d := l5Ordena0(d1); !d.After(d2); d = d.AddDate(0, 0, 1) {
		nao := d.Weekday() == time.Saturday || d.Weekday() == time.Sunday ||
			fixos[d.Format("0102")] || anuais[d.Format("20060102")]
		if nao != util {
			n++
		}
	}
	return advplrt.NewNumber(float64(n)), nil
}

func l5Ordena0(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func (v *VM) registerLeva6bTexto(n map[string]nativeFn) {
	str := advplrt.NewString
	num := advplrt.NewNumber

	// ARRAY2STR(aArray, lEncripta): formato binário medido (A + int32 + itens).
	// A encriptação (2º argumento .T.) não foi decifrada e é ignorada.
	n["ARRAY2STR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok := advplrt.Deref(getArg(args, 0)).(*advplrt.ArrayValue)
		if !ok {
			return str("U"), nil
		}
		return str(l6bTextoArray2Str(a)), nil
	}

	// STR2ARRAY(cTexto, lEncripta): inverso de Array2Str; texto que não começa
	// com "A" devolve Nil.
	n["STR2ARRAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		r := []rune(advplrt.ToString(advplrt.Deref(getArg(args, 0))))
		if len(r) == 0 || r[0] != 'A' {
			return advplrt.Nil, nil
		}
		a, _ := l6bTextoStr2Array(r, 0)
		return a, nil
	}

	// FMTLIN(aValores, cModelo|aLinhas, cPicture, bCond, @nLin): cada corrida
	// de "#" recebe o próximo valor (texto em maiúsculas à esquerda, número à
	// direita, data dd/mm/aa); valor maior que a corrida sobrescreve o modelo.
	n["FMTLIN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		vals, _ := advplrt.Deref(getArg(args, 0)).(*advplrt.ArrayValue)
		pic := getArgString(args, 2, "")
		inc := 1
		var ret advplrt.Value
		switch m := advplrt.Deref(getArg(args, 1)).(type) {
		case *advplrt.ArrayValue:
			linhas := make([]advplrt.Value, len(m.Elements))
			for i, e := range m.Elements {
				linhas[i] = str(strings.ReplaceAll(advplrt.ToString(e), "#", "\u00b1"))
			}
			ret = advplrt.NewArray(linhas)
			inc = len(linhas)
		default:
			tpl := []rune(advplrt.ToString(m))
			var b strings.Builder
			k := 0
			for i := 0; i < len(tpl); {
				if tpl[i] != '#' {
					b.WriteRune(tpl[i])
					i++
					continue
				}
				run := 0
				for i+run < len(tpl) && tpl[i+run] == '#' {
					run++
				}
				var f string
				if vals != nil && k < len(vals.Elements) {
					f = v.l6bFmtLinValor(vals.Elements[k], pic, run)
				} else {
					f = strings.Repeat("\u00b1", run)
				}
				k++
				b.WriteString(f)
				i += len([]rune(f))
			}
			ret = str(b.String())
		}
		if len(args) > 4 {
			lin := advplrt.ToFloat(args[4])
			if _, isArr := ret.(*advplrt.ArrayValue); !isArr {
				_, _ = v.callNat("AT_PSAY", num(lin), num(0), ret)
			}
			v.gravaRefArg(4, num(lin+float64(inc)))
		}
		return ret, nil
	}

	// LAST_DAY(dData): número do último dia do mês. Data em branco ou que não
	// é data: 31 (medido em dezembro; ver relatório).
	n["LAST_DAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return num(float64(lastOfMonth(time.Now()).Day())), nil
		}
		return num(float64(lastOfMonth(t).Day())), nil
	}

	// ANO(dData): ano numérico; data em branco, 0.
	n["ANO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return num(0), nil
		}
		return num(float64(t.Year())), nil
	}

	// HRS2MIN("hh:mm"): minutos. O separador é qualquer caractere não numérico;
	// os minutos usam só 2 dígitos (completados à direita com zero); sinal
	// vale para o total; sem separador o número todo são horas.
	n["HRS2MIN"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := strings.TrimSpace(advplrt.ToString(advplrt.Deref(getArg(args, 0))))
		neg := strings.HasPrefix(s, "-")
		s = strings.TrimLeft(s, "+-")
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		h := valPrefixo(s[:i])
		var m float64
		if i < len(s) {
			md := ""
			for j := i + 1; j < len(s) && s[j] >= '0' && s[j] <= '9' && len(md) < 2; j++ {
				md += string(s[j])
			}
			if md != "" {
				m = valPrefixo(md + strings.Repeat("0", 2-len(md)))
			}
		}
		r := h*60 + m
		if neg {
			r = -r
		}
		return num(r), nil
	}

	// MIN2HRS(nMinutos): hh.mm numérico (90 -> 1.30; 90.5 -> 1.305).
	n["MIN2HRS"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m := advplrt.ToFloat(advplrt.Deref(getArg(args, 0)))
		h := math.Trunc(m / 60)
		r := (m - h*60) / 100
		return num(math.Round((h+r)*1e9) / 1e9), nil
	}

	// DECTIME(cHora, nHoras, nMin, nSeg): subtrai; não dá a volta no dia.
	n["DECTIME"] = func(args []advplrt.Value) (advplrt.Value, error) {
		tot := l6bHoraSeg(advplrt.ToString(advplrt.Deref(getArg(args, 0))))
		tot -= advplrt.ToFloat(getArg(args, 1))*3600 + advplrt.ToFloat(getArg(args, 2))*60 + advplrt.ToFloat(getArg(args, 3))
		return str(l6bHMS(int64(tot), true)), nil
	}

	// DIFPERIODO(dIni, cHoraIni, dFim, cHoraFim): "h:mm:ss" (horas acumuladas).
	n["DIFPERIODO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d1, ok1 := advplrt.Deref(getArg(args, 0)).(*advplrt.DateValue)
		d2, ok2 := advplrt.Deref(getArg(args, 2)).(*advplrt.DateValue)
		if !ok1 || !ok2 {
			return str("00:00:00"), nil
		}
		tot := float64(l6bSerial(d2.Val)-l6bSerial(d1.Val))*86400 +
			l6bHoraSeg(getArgString(args, 3, "")) - l6bHoraSeg(getArgString(args, 1, ""))
		return str(l6bHMS(int64(tot), false)), nil
	}

	// DIAEXTENSO(dData): dia da semana por extenso; data em branco, "".
	n["DIAEXTENSO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return str(""), nil
		}
		return str(l6TextoDiasSemana[int(t.Weekday())]), nil
	}

	// GRAVADATA(dData, lData, nFormato): com lData .F. devolve texto no
	// formato nFormato (padrão 1); senão devolve a própria data.
	n["GRAVADATA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		d := getArg(args, 0)
		if x := getArg(args, 1); len(args) < 2 || advplrt.ToBool(x) {
			return d, nil
		}
		layouts := []string{"20060102", "020106", "010206", "060201", "060102", "02012006", "01022006", "20060201", "20060102"}
		f := 1
		if len(args) > 2 {
			if k := int(advplrt.ToFloat(args[2])); k >= 0 && k < len(layouts) {
				f = k
			}
		}
		t, ok := dateArg(args, 0)
		if !ok {
			return str(strings.Repeat("0", len(layouts[f]))), nil
		}
		return str(t.Format(layouts[f])), nil
	}

	// TIRA1(cTexto): subtrai 1 do contador alfanumérico (2º argumento ignorado).
	n["TIRA1"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return str(l6bTira1(advplrt.ToString(advplrt.Deref(getArg(args, 0))))), nil
	}

	// SEPEXT(cExtenso, nTam1, nTam2, @cLinha1, @cLinha2): divide o extenso em
	// duas linhas (ver l6bSepExt). Devolve Nil.
	n["SEPEXT"] = func(args []advplrt.Value) (advplrt.Value, error) {
		c1, c2 := l6bSepExt(advplrt.ToString(advplrt.Deref(getArg(args, 0))),
			int(advplrt.ToFloat(getArg(args, 1))), int(advplrt.ToFloat(getArg(args, 2))))
		v.gravaRefArg(3, str(c1))
		v.gravaRefArg(4, str(c2))
		return advplrt.Nil, nil
	}

	// FWTIMEUF(cUF): {"aaaammdd", "hh:mm:ss"} no fuso da UF (partindo de UTC);
	// sigla desconhecida ou vazia: hora do servidor sem conversão.
	n["FWTIMEUF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		agora := time.Now()
		if off, ok := l6bUFOffset(advplrt.ToString(advplrt.Deref(getArg(args, 0)))); ok {
			agora = agora.UTC().Add(time.Duration(off) * time.Hour)
		}
		return advplrt.NewArray([]advplrt.Value{str(agora.Format("20060102")), str(agora.Format("15:04:05"))}), nil
	}

	// DATEWORKDAY(dIni, dFim): dias úteis entre as datas, inclusive (seg-sex,
	// sem feriados da tabela 63 do SX5); fim antes do início: 0.
	n["DATEWORKDAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.l6bContaDias(args, true)
	}

	// DATENOWORKDAY(dIni, dFim): dias não úteis entre as datas, inclusive.
	n["DATENOWORKDAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.l6bContaDias(args, false)
	}

	// PICPES(cTipo): máscara de CPF para "F" (exato), de CNPJ para qualquer outro valor.
	n["PICPES"] = func(args []advplrt.Value) (advplrt.Value, error) {
		if advplrt.ToString(advplrt.Deref(getArg(args, 0))) == "F" {
			return str("@R 999.999.999-99%C"), nil
		}
		return str("@R 99.999.999/9999-99%C"), nil
	}

	// RETPESSOA(cCGC): "J" a partir de 14 caracteres (sem os brancos à direita),
	// senão "F"; texto começando em branco devolve " ".
	n["RETPESSOA"] = func(args []advplrt.Value) (advplrt.Value, error) {
		s := strings.TrimRight(advplrt.ToString(advplrt.Deref(getArg(args, 0))), " ")
		switch {
		case strings.HasPrefix(s, " "):
			return str(" "), nil
		case len([]rune(s)) >= 14:
			return str("J"), nil
		}
		return str("F"), nil
	}
}
