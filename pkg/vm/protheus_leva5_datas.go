package vm

// Leva 5 — grupo datas: MesExtenso, MesAno, FirstDay, LastDate, DaySum/Sub,
// MonthSum/Sub, YearSum/Sub, DateDiffDay/Month/Year, Extenso, Modulo11 e
// utilitários (MsDate, AlwaysTrue/False, Transf, Replic).
// LASTDAY e FIRSTDATE já existem em protheus_leva3c_native.go e não são tocados.

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	advplrt "github.com/advpl/compiler/pkg/runtime"
)

var l5Meses = []string{"Janeiro", "Fevereiro", "Marco", "Abril", "Maio", "Junho",
	"Julho", "Agosto", "Setembro", "Outubro", "Novembro", "Dezembro"} // grafia medida no Protheus ("Marco", sem cedilha)

// l5AddMonths soma meses ajustando o dia ao último do mês de destino.
func l5AddMonths(t time.Time, n int) time.Time {
	total := t.Year()*12 + int(t.Month()) - 1 + n
	y, m := total/12, time.Month(total%12+1)
	last := lastOfMonth(time.Date(y, m, 1, 0, 0, 0, 0, t.Location())).Day()
	day := t.Day()
	if day > last {
		day = last
	}
	return time.Date(y, m, day, 0, 0, 0, 0, t.Location())
}

// l5DayNum é o número de dias desde a época, ignorando horário e fuso.
func l5DayNum(t time.Time) int64 {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
}

// l5Ordena devolve as duas datas em ordem crescente.
func l5Ordena(a, b time.Time) (time.Time, time.Time) {
	if l5DayNum(b) < l5DayNum(a) {
		return b, a
	}
	return a, b
}

// l5Extenso converte inteiro não negativo em palavras (sem moeda).
func l5Extenso(n int64) string {
	if n == 0 {
		return "ZERO"
	}
	unid := []string{"", "UM", "DOIS", "TRES", "QUATRO", "CINCO", "SEIS", "SETE", "OITO", "NOVE"}
	dez := []string{"DEZ", "ONZE", "DOZE", "TREZE", "QUATORZE", "QUINZE", "DEZESSEIS", "DEZESSETE", "DEZOITO", "DEZENOVE"}
	dezenas := []string{"", "", "VINTE", "TRINTA", "QUARENTA", "CINQUENTA", "SESSENTA", "SETENTA", "OITENTA", "NOVENTA"}
	cent := []string{"", "CENTO", "DUZENTOS", "TREZENTOS", "QUATROCENTOS", "QUINHENTOS", "SEISCENTOS", "SETECENTOS", "OITOCENTOS", "NOVECENTOS"}

	// centena converte 1..999 em partes separadas por " E ".
	centena := func(g int64) string {
		if g == 100 {
			return "CEM"
		}
		var p []string
		if c := g / 100; c > 0 {
			p = append(p, cent[c])
		}
		switch r := g % 100; {
		case r >= 10 && r < 20:
			p = append(p, dez[r-10])
		case r >= 20:
			p = append(p, dezenas[r/10])
			if r%10 > 0 {
				p = append(p, unid[r%10])
			}
		case r > 0:
			p = append(p, unid[r])
		}
		return strings.Join(p, " E ")
	}

	// grupos de 3 dígitos: 1=MIL, 2=MILHAO, 3=BILHAO, 4=TRILHAO.
	sing := []string{"", "MIL", "MILHAO", "BILHAO", "TRILHAO"}
	plur := []string{"", "MIL", "MILHOES", "BILHOES", "TRILHOES"}
	if n >= 1000000000000000 {
		return "" // o Protheus não escreve além de trilhões (medido: "  REAIS")
	}
	// " E " antes do último grupo quando ele é menor que 100 ou centena
	// redonda; ", " nos demais (medido: 1234, 1200, 1001000, 2500000, 2000001)
	ultimo := int64(0)
	for i := 0; i <= 4; i++ {
		if g := (n / int64(math.Pow(1000, float64(i)))) % 1000; g != 0 {
			ultimo = g
			break
		}
	}
	var b strings.Builder
	first := true
	for i := 4; i >= 0; i-- {
		div := int64(math.Pow(1000, float64(i)))
		g := (n / div) % 1000
		if g == 0 {
			continue
		}
		if !first {
			if n%div == 0 && (g < 100 || g%100 == 0) && g == ultimo {
				b.WriteString(" E ")
			} else {
				b.WriteString(", ")
			}
		}
		first = false
		b.WriteString(centena(g))
		if i > 0 {
			b.WriteString(" ")
			if g == 1 && i >= 2 {
				b.WriteString(sing[i])
			} else {
				b.WriteString(plur[i])
			}
		}
	}
	return b.String()
}

func (v *VM) registerLeva5Datas(n map[string]nativeFn) {
	str := advplrt.NewString

	n["MESEXTENSO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		m := 0
		if t, ok := dateArg(args, 0); ok {
			m = int(t.Month())
		} else if x, ok := getArg(args, 0).(*advplrt.NumberValue); ok {
			m = int(x.Val)
		} else if c, ok := getArg(args, 0).(*advplrt.StringValue); ok { // MesExtenso("03")
			m, _ = strconv.Atoi(strings.TrimSpace(c.Val))
		}
		if m < 1 || m > 12 {
			return str(" "), nil
		}
		return str(l5Meses[m-1]), nil
	}
	n["MESANO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return str(" "), nil
		}
		return str(t.Format("200601")), nil
	}
	n["FIRSTDAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())), nil
	}
	n["LASTDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(lastOfMonth(t)), nil
	}
	n["DAYSUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(t.AddDate(0, 0, int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	n["DAYSUB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(t.AddDate(0, 0, -int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	n["MONTHSUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(l5AddMonths(t, int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	n["MONTHSUB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(l5AddMonths(t, -int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	n["YEARSUM"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(l5AddMonths(t, 12*int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	n["YEARSUB"] = func(args []advplrt.Value) (advplrt.Value, error) {
		t, ok := dateArg(args, 0)
		if !ok {
			return advplrt.NewDate(time.Time{}), nil
		}
		return advplrt.NewDate(l5AddMonths(t, -12*int(advplrt.ToFloat(getArg(args, 1))))), nil
	}
	// DateDiff*: valor absoluto, independente da ordem das datas.
	n["DATEDIFFDAY"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok1 := dateArg(args, 0)
		b, ok2 := dateArg(args, 1)
		if !ok1 || !ok2 {
			return advplrt.NewNumber(0), nil
		}
		d := l5DayNum(b) - l5DayNum(a)
		if d < 0 {
			d = -d
		}
		return advplrt.NewNumber(float64(d)), nil
	}
	// DateDiffMonth conta meses de calendário, sem olhar o dia (medido:
	// 31/01 a 28/02 = 1); DateDiffYear conta anos completos (29/02/2024 a
	// 28/02/2025 = 0).
	n["DATEDIFFMONTH"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok1 := dateArg(args, 0)
		b, ok2 := dateArg(args, 1)
		if !ok1 || !ok2 {
			return advplrt.NewNumber(0), nil
		}
		a, b = l5Ordena(a, b)
		m := (b.Year()-a.Year())*12 + int(b.Month()) - int(a.Month())
		return advplrt.NewNumber(float64(m)), nil
	}
	n["DATEDIFFYEAR"] = func(args []advplrt.Value) (advplrt.Value, error) {
		a, ok1 := dateArg(args, 0)
		b, ok2 := dateArg(args, 1)
		if !ok1 || !ok2 {
			return advplrt.NewNumber(0), nil
		}
		a, b = l5Ordena(a, b)
		y := b.Year() - a.Year()
		if b.Month() < a.Month() || (b.Month() == a.Month() && b.Day() < a.Day()) {
			y--
		}
		return advplrt.NewNumber(float64(y)), nil
	}
	n["EXTENSO"] = func(args []advplrt.Value) (advplrt.Value, error) {
		// medido: zero e negativo devolvem ""; lQuantidade trunca a fração
		x := advplrt.ToFloat(getArg(args, 0))
		total := int64(math.Round(x * 100))
		if total <= 0 {
			return str(""), nil
		}
		inteiro, cents := total/100, total%100
		soQtd := advplrt.ToBool(getArg(args, 1))
		moeda := 1
		if len(args) > 2 {
			moeda = int(advplrt.ToFloat(args[2]))
		}
		var s string
		if soQtd {
			s = l5Extenso(inteiro)
		} else {
			// medido: moeda 3 também sai em REAIS
			nomeInt, nomeIntPl, nomeCent := "REAL", "REAIS", "CENTAVO"
			if moeda == 2 {
				nomeInt, nomeIntPl = "DOLAR", "DOLARES"
			}
			plural := func(q int64, sing, pl string) string {
				if q == 1 {
					return sing
				}
				return pl
			}
			var parts []string
			if inteiro > 0 || cents == 0 {
				p := l5Extenso(inteiro) + " " + plural(inteiro, nomeInt, nomeIntPl)
				if moeda != 2 && inteiro == 1 {
					p = "UM REAL"
				}
				if inteiro > 0 && inteiro%1000000 == 0 && inteiro < 1000000000000000 {
					p = l5Extenso(inteiro) + " DE " + plural(inteiro, nomeInt, nomeIntPl)
				}
				parts = append(parts, p)
			}
			if cents > 0 {
				parts = append(parts, l5Extenso(cents)+" "+plural(cents, nomeCent, nomeCent+"S"))
			}
			s = strings.Join(parts, " E ")
		}
		return str(" " + s), nil
	}
	// Modulo11(cNum, [nPesoIni=2], [nPesoFim=9]): pesos da direita para a
	// esquerda; resto 0 ou 1 dá "0"; letra no número devolve .F. (medido).
	n["MODULO11"] = func(args []advplrt.Value) (advplrt.Value, error) {
		num := advplrt.ToString(getArg(args, 0))
		ini, fim := 2, 9
		if x := getArg(args, 1); !advplrt.IsNil(x) {
			ini = int(advplrt.ToFloat(x))
		}
		if x := getArg(args, 2); !advplrt.IsNil(x) {
			fim = int(advplrt.ToFloat(x))
		}
		if fim < ini {
			fim = ini
		}
		soma, peso := 0, ini
		for i := len(num) - 1; i >= 0; i-- {
			c := num[i]
			if c < '0' || c > '9' {
				return advplrt.False, nil
			}
			soma += int(c-'0') * peso
			peso++
			if peso > fim {
				peso = ini
			}
		}
		resto := soma % 11
		if resto <= 1 {
			return str("0"), nil
		}
		return str(fmt.Sprintf("%d", 11-resto)), nil
	}
	n["MSDATE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("DATE")
	}
	n["ALWAYSTRUE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(true), nil
	}
	n["ALWAYSFALSE"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return advplrt.NewBool(false), nil
	}
	n["TRANSF"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("TRANSFORM", args...)
	}
	n["REPLIC"] = func(args []advplrt.Value) (advplrt.Value, error) {
		return v.callNat("REPLICATE", args...)
	}
}
